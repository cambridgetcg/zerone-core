package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	_ "cosmossdk.io/api/cosmos/bank/v1beta1"
	multisigv1beta1 "cosmossdk.io/api/cosmos/crypto/multisig/v1beta1"
	txv1beta1 "cosmossdk.io/api/cosmos/tx/v1beta1"
	xtxsigning "cosmossdk.io/x/tx/signing"
	"cosmossdk.io/x/tx/signing/aminojson"
	abci "github.com/cometbft/cometbft/abci/types"
	rpctypes "github.com/cometbft/cometbft/rpc/core/types"
	cmttypes "github.com/cometbft/cometbft/types"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	kmultisig "github.com/cosmos/cosmos-sdk/crypto/keys/multisig"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	txtypes "github.com/cosmos/cosmos-sdk/types/tx"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	proto "github.com/cosmos/gogoproto/proto"
	curve "github.com/decred/dcrd/dcrec/secp256k1/v4"
	protoV2 "google.golang.org/protobuf/proto"
)

const (
	transferSchema       = "zerone.ledger-proof/transfer/v1"
	msgSendURL           = "/cosmos.bank.v1beta1.MsgSend"
	secp256k1URL         = "/cosmos.crypto.secp256k1.PubKey"
	legacyMultisigURL    = "/cosmos.crypto.multisig.LegacyAminoPubKey"
	nativeDenom          = "uzrn"
	maxBlockTxs          = 100000
	maxMultisigMembers   = 64
	notCommitted         = "CometBFT 0.38 does not commit events or logs to any hash a header carries"
	signingModeSingle    = "single_signer"
	signingModeMultisig  = "multisig"
	signingModeBilateral = "bilateral_two_signer"
)

var (
	hashPattern   = regexp.MustCompile(`\A[0-9a-fA-F]{64}\z`)
	digestPattern = regexp.MustCompile(`\A[0-9a-f]{64}\z`)
	streamPattern = regexp.MustCompile(`\A[0-9a-f]{32}\z`)
	amountPattern = regexp.MustCompile(`\A[1-9][0-9]{0,77}\z`)
	payMemo       = regexp.MustCompile(`\Azr1:pay:([0-9a-f]{64})\z`)
	ancMemo       = regexp.MustCompile(`\Azr1:anc:([0-9a-f]{32}):([1-9][0-9]*):([0-9a-f]{64})\z`)
)

type transferWant struct {
	TxHash                    string
	Height                    int64
	Sender, Recipient         string
	Amount                    string
	AccountNumber             uint64
	Counterparty              string // "": single-party transfer; nonempty: bilateral two-signer transfer
	CounterpartyAccountNumber uint64
	Memo                      *string // nil: no memo expected
	PayDigest                 string  // "": no payment digest expected
	RequireExecution          bool
}

type transferEvidence struct {
	Tx, Commit, Validators, BlockResults, NextCommit, NextValidators []byte
}

type transferClaims struct {
	Inclusion      claim `json:"inclusion"`
	Authorisation  claim `json:"authorisation"`
	Execution      claim `json:"execution"`
	TransferEffect claim `json:"transfer_effect"`
	Events         claim `json:"events"`
	Logs           claim `json:"logs"`
}

type transferReport struct {
	Schema      string            `json:"schema"`
	ChainID     string            `json:"chain_id"`
	Height      string            `json:"height"`
	AttestedBy  attestation       `json:"attested_by"`
	Claims      transferClaims    `json:"claims"`
	Expected    map[string]any    `json:"expected"`
	Transaction map[string]any    `json:"transaction,omitempty"`
	Block       map[string]any    `json:"block,omitempty"`
	Execution   map[string]any    `json:"execution,omitempty"`
	Endpoint    map[string]any    `json:"endpoint_result,omitempty"`
	InputSHA256 map[string]string `json:"input_sha256"`
}

func runTransfer(args []string, policies map[string]policy) (any, bool, error) {
	var requireExecution, allowOverride boolFlag
	files := []string{"tx", "commit", "validators", "block-results", "next-commit", "next-validators"}
	names := append([]string{"chain", "policy", "txhash", "height", "sender", "recipient", "amount", "account-number", "counterparty", "counterparty-account-number", "memo", "pay-digest"}, files...)
	v, err := parseFlags("transfer", args, names, map[string]*boolFlag{
		"require-execution":     &requireExecution,
		"allow-policy-override": &allowOverride,
	})
	if err != nil {
		return nil, false, err
	}
	if err := requireFlags(v, "chain", "tx", "commit", "validators", "txhash", "height", "sender", "recipient", "amount", "account-number"); err != nil {
		return nil, false, err
	}
	if v["policy"].given && v["policy"].value == "" {
		return nil, false, usageError("--policy needs a file path")
	}
	p, policyRaw, err := resolvePolicy(policies, v["chain"].value, v["policy"].value, allowOverride.value)
	if err != nil {
		return nil, false, err
	}
	w := transferWant{TxHash: v["txhash"].value, Sender: v["sender"].value, Recipient: v["recipient"].value, Amount: v["amount"].value, RequireExecution: requireExecution.value}
	if w.Height, err = parseHeight(v["height"].value); err != nil {
		return nil, false, err
	}
	if !hashPattern.MatchString(w.TxHash) {
		return nil, false, usageError("--txhash requires 64 hex characters")
	}
	if _, err := parseAddress(w.Sender, 20); err != nil {
		return nil, false, usagef("--sender: %v", err)
	}
	if _, err := parseAddress(w.Recipient, 20, 32); err != nil {
		return nil, false, usagef("--recipient: %v", err)
	}
	if !amountPattern.MatchString(w.Amount) {
		return nil, false, usageError("--amount requires a positive integer of uzrn without leading zeros")
	}
	if w.AccountNumber, err = canonicalUint(v["account-number"].value, "account-number"); err != nil {
		return nil, false, err
	}
	if v["counterparty"].given != v["counterparty-account-number"].given {
		return nil, false, usageError("--counterparty and --counterparty-account-number go together")
	}
	if v["counterparty"].given {
		if _, err := parseAddress(v["counterparty"].value, 20); err != nil {
			return nil, false, usagef("--counterparty: %v", err)
		}
		if v["counterparty"].value == w.Sender {
			return nil, false, usageError("--counterparty must differ from --sender")
		}
		if w.CounterpartyAccountNumber, err = canonicalUint(v["counterparty-account-number"].value, "counterparty-account-number"); err != nil {
			return nil, false, err
		}
		w.Counterparty = v["counterparty"].value
	}
	if v["memo"].given && v["pay-digest"].given {
		return nil, false, usageError("give at most one of --memo and --pay-digest")
	}
	if v["memo"].given {
		m := v["memo"].value
		w.Memo = &m
	}
	if v["pay-digest"].given {
		if !digestPattern.MatchString(v["pay-digest"].value) {
			return nil, false, usageError("--pay-digest requires 64 lowercase hex characters")
		}
		w.PayDigest = v["pay-digest"].value
	}
	group := 0
	for _, n := range files[3:] {
		if v[n].given {
			group++
		}
	}
	if group != 0 && group != 3 {
		return nil, false, usageError("--block-results, --next-commit and --next-validators go together")
	}
	if w.RequireExecution && group == 0 {
		return nil, false, usageError("--require-execution needs --block-results, --next-commit and --next-validators")
	}
	in, err := readFiles(v, files...)
	if err != nil {
		return nil, false, err
	}
	r, ok := verifyTransfer(p, transferEvidence{Tx: in["tx"], Commit: in["commit"], Validators: in["validators"], BlockResults: in["block-results"], NextCommit: in["next-commit"], NextValidators: in["next-validators"]}, w)
	if len(policyRaw) != 0 {
		r.InputSHA256["policy"] = digest(policyRaw)
	}
	return r, ok, nil
}

func (w transferWant) expected() map[string]any {
	m := map[string]any{"txhash": strings.ToUpper(w.TxHash), "height": strconv.FormatInt(w.Height, 10), "sender": w.Sender, "recipient": w.Recipient, "amount_uzrn": w.Amount, "account_number": strconv.FormatUint(w.AccountNumber, 10), "require_execution": w.RequireExecution}
	if w.Counterparty != "" {
		m["counterparty"] = w.Counterparty
		m["counterparty_account_number"] = strconv.FormatUint(w.CounterpartyAccountNumber, 10)
	}
	if w.Memo != nil {
		m["memo"] = *w.Memo
	}
	if w.PayDigest != "" {
		m["pay_digest"] = w.PayDigest
	}
	return m
}

// verifyTransfer forms a report whenever it can. ok is true only when every
// proof the caller asked for holds: inclusion and authorisation always, and
// execution with its effect when the H+1 evidence is supplied or required.
// Without that evidence, a /tx response that itself reports failure is not ok.
func verifyTransfer(p policy, e transferEvidence, w transferWant) (transferReport, bool) {
	r := transferReport{Schema: transferSchema, ChainID: p.ChainID, Height: strconv.FormatInt(w.Height, 10), AttestedBy: p.attestation(), Expected: w.expected(),
		InputSHA256: inputHashes(map[string][]byte{"tx": e.Tx, "commit": e.Commit, "validators": e.Validators, "block_results": e.BlockResults, "next_commit": e.NextCommit, "next_validators": e.NextValidators})}
	r.Claims.Events, r.Claims.Logs = notProven(notCommitted), notProven(notCommitted)
	r.Claims.Execution = notProven("block results and the signed header at H+1 were not supplied")
	r.Claims.TransferEffect = notProven("execution is not proven")
	askedExecution := w.RequireExecution || len(e.BlockResults) != 0 || len(e.NextCommit) != 0 || len(e.NextValidators) != 0

	var tx rpctypes.ResultTx
	if err := rpcResult(e.Tx, &tx); err != nil {
		reason := "transaction response: " + err.Error()
		r.Claims.Inclusion, r.Claims.Authorisation = notProven(reason), notProven(reason)
		if askedExecution {
			r.Claims.Execution = notProven("inclusion is not proven, so no committed result can be bound to this transaction")
		}
		r.Claims.TransferEffect = notProven("needs inclusion, authorisation and execution all proven")
		return r, false
	}
	header, err := proveInclusion(p, e, w, &tx)
	if err != nil {
		r.Claims.Inclusion = notProven(err.Error())
	} else {
		r.Claims.Inclusion = proven()
		// The Merkle proof does not commit to its index or total, so the
		// transaction's position is reported only with execution.
		r.Block = map[string]any{"header_hash": upperHex(header.Hash()), "data_hash": upperHex(header.DataHash), "time": header.Time.UTC().Format(time.RFC3339Nano)}
	}
	// Authorisation speaks of the --txhash transaction, so other bytes are not judged.
	r.Transaction = map[string]any{"txhash": upperHex(tx.Tx.Hash()), "byte_length": len(tx.Tx)}
	if !strings.EqualFold(digest(tx.Tx), w.TxHash) {
		r.Claims.Authorisation = notProven("the --tx bytes are not the --txhash transaction")
	} else if facts, err := verifyTransaction(tx.Tx, p.ChainID, w); err != nil {
		r.Claims.Authorisation = notProven(err.Error())
	} else {
		r.Claims.Authorisation, r.Transaction = proven(), facts
	}

	var code uint32
	if askedExecution {
		switch {
		case len(e.BlockResults) == 0 || len(e.NextCommit) == 0 || len(e.NextValidators) == 0:
			r.Claims.Execution = notProven("block results, the commit at H+1 and the validators at H+1 must all be supplied")
		case header == nil:
			r.Claims.Execution = notProven("inclusion is not proven, so no committed result can be bound to this transaction")
		default:
			r.Execution, code, err = proveExecution(p, e, w, header, &tx)
			if err != nil {
				r.Claims.Execution = notProven(err.Error())
			} else {
				r.Claims.Execution = proven()
			}
		}
	}
	switch {
	case r.Claims.Inclusion.Status != statusProven || r.Claims.Authorisation.Status != statusProven || r.Claims.Execution.Status != statusProven:
		r.Claims.TransferEffect = notProven("needs inclusion, authorisation and execution all proven")
	case code != 0:
		r.Claims.TransferEffect = notProven(fmt.Sprintf("committed result code is %d, so the chain did not apply the transfer", code))
	default:
		r.Claims.TransferEffect = proven()
	}
	if !askedExecution {
		r.Endpoint = map[string]any{"code": tx.TxResult.Code, "status": "endpoint_observation_only"}
		if tx.TxResult.Code != 0 {
			r.Claims.TransferEffect = notProven(fmt.Sprintf("the /tx response reports code %d, an endpoint observation; supply the H+1 inputs to prove execution", tx.TxResult.Code))
		}
	}
	ok := r.Claims.Inclusion.Status == statusProven && r.Claims.Authorisation.Status == statusProven &&
		(!askedExecution || r.Claims.TransferEffect.Status == statusProven) && (askedExecution || tx.TxResult.Code == 0)
	return r, ok
}

func proveInclusion(p policy, e transferEvidence, w transferWant, tx *rpctypes.ResultTx) (*cmttypes.SignedHeader, error) {
	if !strings.EqualFold(digest(tx.Tx), w.TxHash) || !bytes.Equal(tx.Hash, tx.Tx.Hash()) {
		return nil, errors.New("transaction bytes do not hash to --txhash")
	}
	if tx.Height != w.Height {
		return nil, fmt.Errorf("transaction response is for height %d, not %d", tx.Height, w.Height)
	}
	pr := tx.Proof.Proof
	if !bytes.Equal(tx.Proof.Data, tx.Tx) || pr.Index != int64(tx.Index) || pr.Total <= 0 || pr.Total > maxBlockTxs || pr.Index < 0 || pr.Index >= pr.Total {
		return nil, errors.New("transaction proof data, index or total does not match the transaction; fetch it with prove=true")
	}
	header, err := trustedHeader(p, e.Commit, e.Validators, w.Height)
	if err != nil {
		return nil, fmt.Errorf("header at H: %w", err)
	}
	if err := tx.Proof.Validate(header.DataHash); err != nil {
		return nil, fmt.Errorf("transaction Merkle proof: %w", err)
	}
	return header, nil
}

// verifyTransaction checks the signed intent. It supports single-signer
// secp256k1 transfers, K-of-N LegacyAminoPubKey multisig transfers, and
// bilateral two-signer transfers (where message 1 is the counterparty's 1 uzrn
// co-signature self-send), in SIGN_MODE_DIRECT or SIGN_MODE_LEGACY_AMINO_JSON.
func verifyTransaction(raw []byte, chainID string, w transferWant) (map[string]any, error) {
	var tx txtypes.TxRaw
	var body txtypes.TxBody
	var auth txtypes.AuthInfo
	if err := canonicalProto(raw, &tx); err != nil {
		return nil, fmt.Errorf("TxRaw: %w", err)
	}
	if err := canonicalProto(tx.BodyBytes, &body); err != nil {
		return nil, fmt.Errorf("TxBody: %w", err)
	}
	if err := canonicalProto(tx.AuthInfoBytes, &auth); err != nil {
		return nil, fmt.Errorf("AuthInfo: %w", err)
	}
	if len(body.ExtensionOptions) != 0 || len(body.NonCriticalExtensionOptions) != 0 {
		return nil, errors.New("extension options are not supported")
	}
	if body.Unordered || body.TimeoutTimestamp != nil {
		return nil, errors.New("unordered transactions and timeout timestamps are not supported")
	}
	bilateral := w.Counterparty != ""
	if bilateral && w.Counterparty == w.Sender {
		return nil, errors.New("counterparty must differ from sender")
	}
	wantMsgs := 1
	if bilateral {
		wantMsgs = 2
	}
	if len(body.Messages) != wantMsgs {
		if bilateral {
			return nil, fmt.Errorf("bilateral transaction carries %d messages; exactly 2 are required (payment MsgSend + counterparty 1uzrn co-sign MsgSend)", len(body.Messages))
		}
		return nil, fmt.Errorf("transaction carries %d messages; exactly one is supported", len(body.Messages))
	}
	send, err := decodeMsgSend(body.Messages[0])
	if err != nil {
		return nil, err
	}
	if send.FromAddress != w.Sender {
		return nil, fmt.Errorf("message sender is %q, not --sender", send.FromAddress)
	}
	if send.ToAddress != w.Recipient {
		return nil, fmt.Errorf("message recipient is %q, not --recipient", send.ToAddress)
	}
	if len(send.Amount) != 1 {
		return nil, fmt.Errorf("message moves %d coins; exactly one is supported", len(send.Amount))
	}
	coin := send.Amount[0]
	if coin.Denom != nativeDenom {
		return nil, fmt.Errorf("message moves denom %q, not %s", coin.Denom, nativeDenom)
	}
	if coin.Amount.IsNil() || coin.Amount.String() != w.Amount {
		return nil, errors.New("message amount differs from --amount")
	}
	if bilateral {
		coSend, err := decodeMsgSend(body.Messages[1])
		if err != nil {
			return nil, fmt.Errorf("counterparty co-sign message: %w", err)
		}
		if coSend.FromAddress != w.Counterparty || coSend.ToAddress != w.Counterparty || len(coSend.Amount) != 1 || coSend.Amount[0].Denom != nativeDenom || coSend.Amount[0].Amount.IsNil() || coSend.Amount[0].Amount.String() != "1" {
			return nil, errors.New("second message in bilateral transaction must be a 1uzrn self-send from --counterparty")
		}
	}
	if !utf8.ValidString(body.Memo) {
		return nil, errors.New("memo is not valid UTF-8")
	}
	if w.Memo != nil && body.Memo != *w.Memo {
		return nil, errors.New("memo differs from --memo")
	}
	if w.PayDigest != "" && body.Memo != "zr1:pay:"+w.PayDigest {
		return nil, errors.New("memo is not zr1:pay:<--pay-digest>")
	}
	if auth.Tip != nil {
		return nil, errors.New("tips are not supported")
	}
	wantSigners := 1
	if bilateral {
		wantSigners = 2
	}
	if len(auth.SignerInfos) != wantSigners || len(tx.Signatures) != wantSigners {
		return nil, fmt.Errorf("transaction has %d signers and %d signatures; exactly %d of each required", len(auth.SignerInfos), len(tx.Signatures), wantSigners)
	}
	signer0, err := verifySigner(auth.SignerInfos[0], tx.Signatures[0], &tx, chainID, w.Sender, w.AccountNumber, "--sender")
	if err != nil {
		return nil, err
	}
	var signer1 map[string]any
	if bilateral {
		signer1, err = verifySigner(auth.SignerInfos[1], tx.Signatures[1], &tx, chainID, w.Counterparty, w.CounterpartyAccountNumber, "--counterparty")
		if err != nil {
			return nil, fmt.Errorf("counterparty signer: %w", err)
		}
	}

	fee := auth.Fee
	if fee == nil {
		fee = &txtypes.Fee{}
	}
	feeCoins := []string{}
	for _, c := range fee.Amount {
		feeCoins = append(feeCoins, coinText(c))
	}
	class, fields := classifyMemo(body.Memo, send.FromAddress, send.ToAddress, coin.Amount.String())
	signingMode := signingModeSingle
	if bilateral {
		signingMode = signingModeBilateral
	} else if signer0["signer_kind"] == signingModeMultisig {
		signingMode = signingModeMultisig
	}
	facts := map[string]any{
		"txhash": upperHex(cmttypes.Tx(raw).Hash()), "byte_length": len(raw),
		"sender": send.FromAddress, "recipient": send.ToAddress, "amount": coinText(coin),
		"memo": body.Memo, "memo_class": class, "timeout_height": strconv.FormatUint(body.TimeoutHeight, 10),
		"fee": feeCoins, "gas_limit": strconv.FormatUint(fee.GasLimit, 10), "fee_payer": fee.Payer, "fee_granter": fee.Granter,
		"account_number": strconv.FormatUint(w.AccountNumber, 10), "sequence": signer0["sequence"],
		"signing_mode": signingMode,
	}
	if pk, ok := signer0["public_key_base64"]; ok {
		facts["signer_public_key_base64"] = pk
	}
	if sd, ok := signer0["sign_doc_sha256"]; ok {
		facts["sign_doc_sha256"] = sd
	}
	if sm, ok := signer0["sign_mode"]; ok {
		facts["sign_mode"] = sm
	}
	if signer0["signer_kind"] == signingModeMultisig {
		facts["multisig"] = signer0
	}
	if bilateral {
		facts["counterparty"] = w.Counterparty
		facts["counterparty_account_number"] = strconv.FormatUint(w.CounterpartyAccountNumber, 10)
		facts["counterparty_sequence"] = signer1["sequence"]
		facts["signers"] = []map[string]any{signer0, signer1}
	}
	if fields != nil {
		facts["memo_fields"] = fields
	}
	return facts, nil
}

func decodeMsgSend(m *codectypes.Any) (*banktypes.MsgSend, error) {
	if m == nil || len(m.XXX_unrecognized) != 0 {
		return nil, errors.New("message wrapper is empty or has unknown fields")
	}
	if m.TypeUrl != msgSendURL {
		return nil, fmt.Errorf("message type %s is not supported; only %s", m.TypeUrl, msgSendURL)
	}
	var send banktypes.MsgSend
	if err := canonicalProto(m.Value, &send); err != nil {
		return nil, fmt.Errorf("MsgSend: %w", err)
	}
	return &send, nil
}

func canonicalProtoV2(raw []byte, msg protoV2.Message) error {
	if err := protoV2.Unmarshal(raw, msg); err != nil {
		return err
	}
	if len(msg.ProtoReflect().GetUnknown()) != 0 {
		return errors.New("unknown protobuf fields")
	}
	b, err := protoV2.MarshalOptions{Deterministic: true}.Marshal(msg)
	if err != nil {
		return err
	}
	if !bytes.Equal(raw, b) {
		return errors.New("noncanonical or unknown protobuf fields")
	}
	return nil
}

func verifySigner(si *txtypes.SignerInfo, sigBytes []byte, rawTx *txtypes.TxRaw, chainID, expectedAddr string, accountNumber uint64, addrFlag string) (map[string]any, error) {
	if si == nil {
		return nil, errors.New("signer info is empty")
	}
	if si.ModeInfo == nil {
		return nil, errors.New("signer has no sign mode")
	}
	if si.PublicKey == nil || len(si.PublicKey.XXX_unrecognized) != 0 {
		return nil, errors.New("signer public key is missing or has unknown fields")
	}
	expectedBytes, err := parseAddress(expectedAddr, 20)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", addrFlag, err)
	}
	switch si.PublicKey.TypeUrl {
	case secp256k1URL:
		return verifySingleSigner(si, sigBytes, rawTx, chainID, expectedAddr, expectedBytes, accountNumber, addrFlag)
	case legacyMultisigURL:
		return verifyMultisigSigner(si, sigBytes, rawTx, chainID, expectedAddr, expectedBytes, accountNumber, addrFlag)
	default:
		return nil, fmt.Errorf("signer key type %s is not supported; only %s or %s", si.PublicKey.TypeUrl, secp256k1URL, legacyMultisigURL)
	}
}

func decodeSecp256k1Key(raw []byte) (*secp256k1.PubKey, error) {
	var pk secp256k1.PubKey
	if err := canonicalProto(raw, &pk); err != nil {
		return nil, err
	}
	if len(pk.Key) != 33 {
		return nil, errors.New("signer public key is not a compressed secp256k1 key")
	}
	if _, err := curve.ParsePubKey(pk.Key); err != nil {
		return nil, errors.New("signer public key is not on the secp256k1 curve")
	}
	return &pk, nil
}

func verifySingleSigner(si *txtypes.SignerInfo, sigBytes []byte, rawTx *txtypes.TxRaw, chainID, expectedAddr string, expectedBytes []byte, accountNumber uint64, addrFlag string) (map[string]any, error) {
	if si.ModeInfo.GetMulti() != nil {
		return nil, errors.New("single secp256k1 key cannot use multisig sign mode")
	}
	single := si.ModeInfo.GetSingle()
	if single == nil {
		return nil, errors.New("signer has no sign mode")
	}
	mode := single.Mode
	if mode != signing.SignMode_SIGN_MODE_DIRECT && mode != signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON {
		return nil, fmt.Errorf("sign mode %s is not supported; only SIGN_MODE_DIRECT or SIGN_MODE_LEGACY_AMINO_JSON", mode)
	}
	pk, err := decodeSecp256k1Key(si.PublicKey.Value)
	if err != nil {
		return nil, fmt.Errorf("signer public key: %w", err)
	}
	if !bytes.Equal(pk.Address(), expectedBytes) {
		return nil, fmt.Errorf("signing key's address is not %s", addrFlag)
	}
	if len(sigBytes) != 64 {
		return nil, errors.New("signature is not 64 bytes")
	}
	doc, err := signDocBytes(mode, rawTx, chainID, expectedAddr, accountNumber, si.Sequence)
	if err != nil {
		return nil, err
	}
	if !pk.VerifySignature(doc, sigBytes) {
		return nil, fmt.Errorf("signature does not verify for this chain ID, sign mode %s and account number", mode)
	}
	return map[string]any{
		"address":           expectedAddr,
		"signer_kind":       "secp256k1",
		"sign_mode":         mode.String(),
		"account_number":    strconv.FormatUint(accountNumber, 10),
		"sequence":          strconv.FormatUint(si.Sequence, 10),
		"public_key_base64": base64.StdEncoding.EncodeToString(pk.Key),
		"sign_doc_sha256":   digest(doc),
	}, nil
}

func verifyMultisigSigner(si *txtypes.SignerInfo, sigBytes []byte, rawTx *txtypes.TxRaw, chainID, expectedAddr string, expectedBytes []byte, accountNumber uint64, addrFlag string) (map[string]any, error) {
	if si.ModeInfo.GetSingle() != nil {
		return nil, errors.New("multisig public key requires multisig mode info")
	}
	multi := si.ModeInfo.GetMulti()
	if multi == nil || multi.Bitarray == nil {
		return nil, errors.New("multisig signer has no mode info or bitarray")
	}
	var mpk kmultisig.LegacyAminoPubKey
	if err := canonicalProto(si.PublicKey.Value, &mpk); err != nil {
		return nil, fmt.Errorf("multisig public key: %w", err)
	}
	n := len(mpk.PubKeys)
	if mpk.Threshold == 0 || n == 0 || int(mpk.Threshold) > n || n > maxMultisigMembers {
		return nil, fmt.Errorf("multisig threshold %d and member count %d are invalid", mpk.Threshold, n)
	}
	members := make([]*secp256k1.PubKey, n)
	memberCrypto := make([]cryptotypes.PubKey, n)
	seenKeys := map[string]bool{}
	memberBase64 := make([]string, n)
	for i, anyKey := range mpk.PubKeys {
		if anyKey == nil || len(anyKey.XXX_unrecognized) != 0 {
			return nil, fmt.Errorf("multisig member %d key wrapper is empty or has unknown fields", i)
		}
		if anyKey.TypeUrl != secp256k1URL {
			return nil, fmt.Errorf("multisig member %d key type %s is not supported; only %s", i, anyKey.TypeUrl, secp256k1URL)
		}
		pk, err := decodeSecp256k1Key(anyKey.Value)
		if err != nil {
			return nil, fmt.Errorf("multisig member %d key: %w", i, err)
		}
		if seenKeys[string(pk.Key)] {
			return nil, errors.New("multisig contains duplicate member public keys")
		}
		seenKeys[string(pk.Key)] = true
		members[i] = pk
		memberCrypto[i] = pk
		memberBase64[i] = base64.StdEncoding.EncodeToString(pk.Key)
	}
	derived := kmultisig.NewLegacyAminoPubKey(int(mpk.Threshold), memberCrypto).Address()
	if !bytes.Equal(derived, expectedBytes) {
		return nil, fmt.Errorf("multisig key's address is not %s", addrFlag)
	}
	ba := multi.Bitarray
	if ba.Count() != n || len(ba.Elems) != (n+7)/8 || ba.ExtraBitsStored != uint32(n%8) {
		return nil, errors.New("multisig bitarray length does not match member count")
	}
	if rem := n % 8; rem != 0 {
		trailingMask := byte((1 << (8 - rem)) - 1)
		if ba.Elems[len(ba.Elems)-1]&trailingMask != 0 {
			return nil, errors.New("multisig bitarray has non-zero unused trailing bits")
		}
	}
	var signedIndices []int
	for i := 0; i < n; i++ {
		if ba.GetIndex(i) {
			signedIndices = append(signedIndices, i)
		}
	}
	if len(signedIndices) < int(mpk.Threshold) {
		return nil, fmt.Errorf("multisig has %d signatures, below threshold %d", len(signedIndices), mpk.Threshold)
	}
	if len(multi.ModeInfos) != len(signedIndices) {
		return nil, fmt.Errorf("multisig has %d mode infos for %d signed bits", len(multi.ModeInfos), len(signedIndices))
	}
	var msig multisigv1beta1.MultiSignature
	if err := canonicalProtoV2(sigBytes, &msig); err != nil {
		return nil, fmt.Errorf("multisig signature container: %w", err)
	}
	if len(msig.Signatures) != len(signedIndices) {
		return nil, fmt.Errorf("multisig carries %d signatures for %d signed bits", len(msig.Signatures), len(signedIndices))
	}
	docCache := map[signing.SignMode][]byte{}
	signModes := make([]string, len(signedIndices))
	signedKeys := make([]string, len(signedIndices))
	for j, idx := range signedIndices {
		mi := multi.ModeInfos[j]
		if mi == nil || mi.GetMulti() != nil || mi.GetSingle() == nil {
			return nil, fmt.Errorf("multisig member signature %d has unsupported nested or empty sign mode", j)
		}
		mode := mi.GetSingle().Mode
		if mode != signing.SignMode_SIGN_MODE_DIRECT && mode != signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON {
			return nil, fmt.Errorf("multisig member sign mode %s is not supported", mode)
		}
		subSig := msig.Signatures[j]
		if len(subSig) != 64 {
			return nil, fmt.Errorf("multisig member signature %d is not 64 bytes", j)
		}
		doc, ok := docCache[mode]
		if !ok {
			var err error
			doc, err = signDocBytes(mode, rawTx, chainID, expectedAddr, accountNumber, si.Sequence)
			if err != nil {
				return nil, err
			}
			docCache[mode] = doc
		}
		if !members[idx].VerifySignature(doc, subSig) {
			return nil, fmt.Errorf("multisig member %d signature does not verify for this chain ID, sign mode %s and account number", idx, mode)
		}
		signModes[j] = mode.String()
		signedKeys[j] = memberBase64[idx]
	}
	docHashes := map[string]string{}
	for mode, doc := range docCache {
		docHashes[mode.String()] = digest(doc)
	}
	out := map[string]any{
		"address":                   expectedAddr,
		"signer_kind":               signingModeMultisig,
		"threshold":                 int(mpk.Threshold),
		"total_keys":                n,
		"signed_indices":            signedIndices,
		"sign_modes":                signModes,
		"account_number":            strconv.FormatUint(accountNumber, 10),
		"sequence":                  strconv.FormatUint(si.Sequence, 10),
		"member_public_keys_base64": memberBase64,
		"signed_public_keys_base64": signedKeys,
		"sign_doc_sha256_by_mode":   docHashes,
	}
	if len(docCache) == 1 {
		for mode, doc := range docCache {
			out["sign_mode"] = mode.String()
			out["sign_doc_sha256"] = digest(doc)
		}
	}
	return out, nil
}

func signDocBytes(mode signing.SignMode, rawTx *txtypes.TxRaw, chainID, signerAddr string, accountNumber, sequence uint64) ([]byte, error) {
	switch mode {
	case signing.SignMode_SIGN_MODE_DIRECT:
		return proto.Marshal(&txtypes.SignDoc{BodyBytes: rawTx.BodyBytes, AuthInfoBytes: rawTx.AuthInfoBytes, ChainId: chainID, AccountNumber: accountNumber})
	case signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON:
		return aminoSignDocBytes(rawTx, chainID, signerAddr, accountNumber, sequence)
	default:
		return nil, fmt.Errorf("unsupported sign mode %s", mode)
	}
}

func aminoSignDocBytes(rawTx *txtypes.TxRaw, chainID, signerAddr string, accountNumber, sequence uint64) ([]byte, error) {
	var bodyV2 txv1beta1.TxBody
	if err := protoV2.Unmarshal(rawTx.BodyBytes, &bodyV2); err != nil {
		return nil, fmt.Errorf("amino body decode: %w", err)
	}
	var authV2 txv1beta1.AuthInfo
	if err := protoV2.Unmarshal(rawTx.AuthInfoBytes, &authV2); err != nil {
		return nil, fmt.Errorf("amino auth info decode: %w", err)
	}
	h := aminojson.NewSignModeHandler(aminojson.SignModeHandlerOptions{})
	return h.GetSignBytes(
		context.Background(),
		xtxsigning.SignerData{
			Address:       signerAddr,
			ChainID:       chainID,
			AccountNumber: accountNumber,
			Sequence:      sequence,
		},
		xtxsigning.TxData{
			Body:          &bodyV2,
			AuthInfo:      &authV2,
			BodyBytes:     rawTx.BodyBytes,
			AuthInfoBytes: rawTx.AuthInfoBytes,
		},
	)
}

func coinText(c sdk.Coin) string {
	if c.Amount.IsNil() {
		return "nil" + c.Denom
	}
	return c.Amount.String() + c.Denom
}

// classifyMemo applies the closed memo grammar. An anchor is a self-transfer
// of exactly 1 uzrn; the same text on any other transfer is "other".
func classifyMemo(memo, sender, recipient, amount string) (string, map[string]any) {
	if memo == "" {
		return "none", nil
	}
	if m := payMemo.FindStringSubmatch(memo); m != nil {
		return "pay", map[string]any{"digest": m[1]}
	}
	if m := ancMemo.FindStringSubmatch(memo); m != nil && sender == recipient && amount == "1" {
		if _, err := strconv.ParseUint(m[2], 10, 64); err == nil {
			return "anc", map[string]any{"stream": m[1], "counter": m[2], "head": m[3]}
		}
	}
	return "other", nil
}

// proveExecution binds the block's results to the trusted header at H+1 and
// reads the committed result at the transaction's index. The results root
// fixes the block's transaction count, and with it the proof's index.
// H+1's header time is reported as commit_time: the upper-bound commit
// timestamp of block H (whereas H's own header time is block H-1's commit time).
func proveExecution(p policy, e transferEvidence, w transferWant, header *cmttypes.SignedHeader, tx *rpctypes.ResultTx) (map[string]any, uint32, error) {
	next, err := trustedHeader(p, e.NextCommit, e.NextValidators, w.Height+1)
	if err != nil {
		return nil, 0, fmt.Errorf("header at H+1: %w", err)
	}
	if !next.LastBlockID.Equals(header.Commit.BlockID) {
		return nil, 0, errors.New("header at H+1 does not name the block at H as its last block")
	}
	if !bytes.Equal(header.NextValidatorsHash, next.ValidatorsHash) {
		return nil, 0, errors.New("next validators hash at H differs from the validators hash at H+1")
	}
	var results rpctypes.ResultBlockResults
	if err := rpcResult(e.BlockResults, &results); err != nil {
		return nil, 0, fmt.Errorf("block results response: %w", err)
	}
	if results.Height != w.Height {
		return nil, 0, fmt.Errorf("block results are for height %d, not %d", results.Height, w.Height)
	}
	if int64(len(results.TxsResults)) != tx.Proof.Proof.Total {
		return nil, 0, errors.New("block results count differs from the block's transaction count")
	}
	for _, x := range results.TxsResults {
		if x == nil {
			return nil, 0, errors.New("block results contain an empty result")
		}
	}
	committed := cmttypes.NewResults(results.TxsResults)
	if !bytes.Equal(committed.Hash(), next.LastResultsHash) {
		return nil, 0, errors.New("block results do not rebuild to the last results hash at H+1")
	}
	res := committed[tx.Index]
	if !proto.Equal(res, cmttypes.NewResults([]*abci.ExecTxResult{&tx.TxResult})[0]) {
		return nil, 0, errors.New("the transaction response's result differs from the committed result")
	}
	return map[string]any{
		"tx_index": tx.Index, "tx_count": tx.Proof.Proof.Total,
		"code": res.Code, "data_base64": base64.StdEncoding.EncodeToString(res.Data),
		"gas_wanted": strconv.FormatInt(res.GasWanted, 10), "gas_used": strconv.FormatInt(res.GasUsed, 10),
		"next_height": strconv.FormatInt(w.Height+1, 10), "next_header_hash": upperHex(next.Hash()), "last_results_hash": upperHex(next.LastResultsHash),
		"commit_time": next.Time.UTC().Format(time.RFC3339Nano),
	}, res.Code, nil
}
