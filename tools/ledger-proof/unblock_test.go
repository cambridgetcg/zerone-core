package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	multisigv1beta1 "cosmossdk.io/api/cosmos/crypto/multisig/v1beta1"
	abci "github.com/cometbft/cometbft/abci/types"
	rpctypes "github.com/cometbft/cometbft/rpc/core/types"
	cmttypes "github.com/cometbft/cometbft/types"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	kmultisig "github.com/cosmos/cosmos-sdk/crypto/keys/multisig"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	txtypes "github.com/cosmos/cosmos-sdk/types/tx"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"
	"github.com/cosmos/cosmos-sdk/x/auth/migrations/legacytx"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	proto "github.com/cosmos/gogoproto/proto"
	protoV2 "google.golang.org/protobuf/proto"
)

func wireV2(t *testing.T, msg protoV2.Message) []byte {
	t.Helper()
	b, err := protoV2.MarshalOptions{Deterministic: true}.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// buildBlockFixture wraps a raw transaction into a verified height-H + height-(H+1) fixture.
func buildBlockFixture(t *testing.T, chain testChain, height int64, raw []byte, w transferWant) *transferFixture {
	t.Helper()
	txs := cmttypes.Txs{cmttypes.Tx("pad-0"), cmttypes.Tx(raw), cmttypes.Tx("pad-2")}
	res := abci.ExecTxResult{Code: 0, GasWanted: 220000, GasUsed: 84123, Data: []byte("ok")}
	f := &transferFixture{
		chain:   chain,
		tx:      rpctypes.ResultTx{Hash: txs[1].Hash(), Height: height, Index: 1, Tx: raw, Proof: txs.Proof(1), TxResult: res},
		header:  chain.header(t, height),
		results: rpctypes.ResultBlockResults{Height: height, TxsResults: []*abci.ExecTxResult{{Code: 0, GasUsed: 1}, &res, {Code: 0, GasUsed: 2}}},
		w:       w,
	}
	f.header.DataHash = txs.Hash()
	f.w.TxHash = strings.ToLower(upperHex(txs[1].Hash()))
	f.w.Height = height
	f.seal(t)
	return f
}

func makeSignedSingleTx(t *testing.T, chainID string, signer *secp256k1.PrivKey, recipient string, amount int64, memo string, accNum, seq, timeout uint64, mode signing.SignMode) []byte {
	t.Helper()
	from := address(t, signer.PubKey().Address())
	msg := &banktypes.MsgSend{FromAddress: from, ToAddress: recipient, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, amount))}
	body := &txtypes.TxBody{Messages: []*codectypes.Any{{TypeUrl: msgSendURL, Value: wire(t, msg)}}, Memo: memo, TimeoutHeight: timeout}
	auth := &txtypes.AuthInfo{
		SignerInfos: []*txtypes.SignerInfo{{
			PublicKey: &codectypes.Any{TypeUrl: secp256k1URL, Value: wire(t, signer.PubKey())},
			ModeInfo:  &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: mode}}},
			Sequence:  seq,
		}},
		Fee: &txtypes.Fee{GasLimit: 180000, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 180000))},
	}
	raw := &txtypes.TxRaw{BodyBytes: wire(t, body), AuthInfoBytes: wire(t, auth)}
	doc, err := signDocBytes(mode, raw, chainID, from, accNum, seq)
	if err != nil {
		t.Fatal(err)
	}
	sig, err := signer.Sign(doc)
	if err != nil {
		t.Fatal(err)
	}
	raw.Signatures = [][]byte{sig}
	return wire(t, raw)
}

type multisigMemberSpec struct {
	index int
	mode  signing.SignMode
}

func makeMultisigPubKey(t *testing.T, threshold int, keys []*secp256k1.PrivKey) (*kmultisig.LegacyAminoPubKey, *codectypes.Any, string) {
	t.Helper()
	pks := make([]cryptotypes.PubKey, len(keys))
	for i, k := range keys {
		pks[i] = k.PubKey()
	}
	mpk := kmultisig.NewLegacyAminoPubKey(threshold, pks)
	anyPK, err := codectypes.NewAnyWithValue(mpk)
	if err != nil {
		t.Fatal(err)
	}
	return mpk, anyPK, address(t, mpk.Address())
}

func signMultisigFor(t *testing.T, chainID string, raw *txtypes.TxRaw, mpkAddr string, keys []*secp256k1.PrivKey, signers []multisigMemberSpec, accNum, seq uint64) (*txtypes.ModeInfo, []byte) {
	t.Helper()
	ba := cryptotypes.NewCompactBitArray(len(keys))
	modeInfos := make([]*txtypes.ModeInfo, 0, len(signers))
	sigs := make([][]byte, 0, len(signers))
	for _, s := range signers {
		ba.SetIndex(s.index, true)
		modeInfos = append(modeInfos, &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: s.mode}}})
	}
	// Note: AuthInfo must already carry the ModeInfo before signing in DIRECT mode.
	_ = modeInfos
	for _, s := range signers {
		doc, err := signDocBytes(s.mode, raw, chainID, mpkAddr, accNum, seq)
		if err != nil {
			t.Fatal(err)
		}
		sig, err := keys[s.index].Sign(doc)
		if err != nil {
			t.Fatal(err)
		}
		sigs = append(sigs, sig)
	}
	mi := &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Multi_{Multi: &txtypes.ModeInfo_Multi{Bitarray: ba, ModeInfos: modeInfos}}}
	return mi, wireV2(t, &multisigv1beta1.MultiSignature{Signatures: sigs})
}

func makeSignedMultisigTx(t *testing.T, chainID string, threshold int, keys []*secp256k1.PrivKey, signers []multisigMemberSpec, recipient string, amount int64, memo string, accNum, seq uint64) ([]byte, string) {
	t.Helper()
	_, anyPK, from := makeMultisigPubKey(t, threshold, keys)
	if recipient == "" {
		recipient = from
	}
	msg := &banktypes.MsgSend{FromAddress: from, ToAddress: recipient, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, amount))}
	body := &txtypes.TxBody{Messages: []*codectypes.Any{{TypeUrl: msgSendURL, Value: wire(t, msg)}}, Memo: memo}
	ba := cryptotypes.NewCompactBitArray(len(keys))
	modeInfos := make([]*txtypes.ModeInfo, 0, len(signers))
	for _, s := range signers {
		ba.SetIndex(s.index, true)
		modeInfos = append(modeInfos, &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: s.mode}}})
	}
	auth := &txtypes.AuthInfo{
		SignerInfos: []*txtypes.SignerInfo{{
			PublicKey: anyPK,
			ModeInfo:  &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Multi_{Multi: &txtypes.ModeInfo_Multi{Bitarray: ba, ModeInfos: modeInfos}}},
			Sequence:  seq,
		}},
		Fee: &txtypes.Fee{GasLimit: 140000, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 140000))},
	}
	raw := &txtypes.TxRaw{BodyBytes: wire(t, body), AuthInfoBytes: wire(t, auth)}
	_, multiSigBytes := signMultisigFor(t, chainID, raw, from, keys, signers, accNum, seq)
	raw.Signatures = [][]byte{multiSigBytes}
	return wire(t, raw), from
}

func TestAminoJSONMatchesLegacyStdSignBytes(t *testing.T) {
	// Register bank legacy amino types so legacytx.StdSignBytes works identically to Cosmos SDK.
	amino := codec.NewLegacyAmino()
	banktypes.RegisterLegacyAminoCodec(amino)
	legacytx.RegressionTestingAminoCodec = amino

	payer := secp256k1.GenPrivKey()
	payee := secp256k1.GenPrivKey()
	payerAddr := address(t, payer.PubKey().Address())
	payeeAddr := address(t, payee.PubKey().Address())

	t.Run("single MsgSend with memo timeout fee payer and granter", func(t *testing.T) {
		msg := &banktypes.MsgSend{FromAddress: payerAddr, ToAddress: payeeAddr, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 1000000))}
		feeCoins := sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 220000))
		memo := "zr1:pay:" + strings.Repeat("ab", 32)
		body := &txtypes.TxBody{
			Messages:      []*codectypes.Any{{TypeUrl: msgSendURL, Value: wire(t, msg)}},
			Memo:          memo,
			TimeoutHeight: 9001,
		}
		auth := &txtypes.AuthInfo{
			SignerInfos: []*txtypes.SignerInfo{{
				PublicKey: &codectypes.Any{TypeUrl: secp256k1URL, Value: wire(t, payer.PubKey())},
				ModeInfo:  &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON}}},
				Sequence:  12,
			}},
			Fee: &txtypes.Fee{GasLimit: 220000, Amount: feeCoins, Payer: payerAddr, Granter: payeeAddr},
		}
		raw := &txtypes.TxRaw{BodyBytes: wire(t, body), AuthInfoBytes: wire(t, auth)}
		got, err := aminoSignDocBytes(raw, "zerone-1", payerAddr, 7, 12)
		if err != nil {
			t.Fatal(err)
		}
		want := legacytx.StdSignBytes("zerone-1", 7, 12, 9001, legacytx.StdFee{Amount: feeCoins, Gas: 220000, Payer: payerAddr, Granter: payeeAddr}, []sdk.Msg{msg}, memo)
		if !bytes.Equal(got, want) {
			t.Fatalf("amino sign doc mismatch:\ngot:  %s\nwant: %s", got, want)
		}
	})

	t.Run("bilateral two-message MsgSend", func(t *testing.T) {
		msg0 := &banktypes.MsgSend{FromAddress: payerAddr, ToAddress: payeeAddr, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 1000000))}
		msg1 := &banktypes.MsgSend{FromAddress: payeeAddr, ToAddress: payeeAddr, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 1))}
		feeCoins := sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 220000))
		memo := "zr1:pay:" + strings.Repeat("cd", 32)
		body := &txtypes.TxBody{
			Messages: []*codectypes.Any{
				{TypeUrl: msgSendURL, Value: wire(t, msg0)},
				{TypeUrl: msgSendURL, Value: wire(t, msg1)},
			},
			Memo:          memo,
			TimeoutHeight: 120,
		}
		auth := &txtypes.AuthInfo{
			SignerInfos: []*txtypes.SignerInfo{
				{
					PublicKey: &codectypes.Any{TypeUrl: secp256k1URL, Value: wire(t, payer.PubKey())},
					ModeInfo:  &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON}}},
					Sequence:  3,
				},
				{
					PublicKey: &codectypes.Any{TypeUrl: secp256k1URL, Value: wire(t, payee.PubKey())},
					ModeInfo:  &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON}}},
					Sequence:  8,
				},
			},
			Fee: &txtypes.Fee{GasLimit: 220000, Amount: feeCoins},
		}
		raw := &txtypes.TxRaw{BodyBytes: wire(t, body), AuthInfoBytes: wire(t, auth)}
		got0, err := aminoSignDocBytes(raw, "zerone-1", payerAddr, 11, 3)
		if err != nil {
			t.Fatal(err)
		}
		want0 := legacytx.StdSignBytes("zerone-1", 11, 3, 120, legacytx.StdFee{Amount: feeCoins, Gas: 220000}, []sdk.Msg{msg0, msg1}, memo)
		if !bytes.Equal(got0, want0) {
			t.Fatalf("payer amino mismatch:\ngot:  %s\nwant: %s", got0, want0)
		}
		got1, err := aminoSignDocBytes(raw, "zerone-1", payeeAddr, 22, 8)
		if err != nil {
			t.Fatal(err)
		}
		want1 := legacytx.StdSignBytes("zerone-1", 22, 8, 120, legacytx.StdFee{Amount: feeCoins, Gas: 220000}, []sdk.Msg{msg0, msg1}, memo)
		if !bytes.Equal(got1, want1) {
			t.Fatalf("counterparty amino mismatch:\ngot:  %s\nwant: %s", got1, want1)
		}
	})
}

func TestSingleSignerAminoJSON(t *testing.T) {
	chain := newTestChain("test-amino", 100)
	sender := secp256k1.GenPrivKey()
	recipient := address(t, secp256k1.GenPrivKey().PubKey().Address())
	memo := "zr1:pay:" + strings.Repeat("12", 32)
	raw := makeSignedSingleTx(t, chain.pol.ChainID, sender, recipient, 50000, memo, 14, 7, 900, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON)
	w := transferWant{
		Sender:           address(t, sender.PubKey().Address()),
		Recipient:        recipient,
		Amount:           "50000",
		AccountNumber:    14,
		PayDigest:        strings.Repeat("12", 32),
		RequireExecution: true,
	}
	f := buildBlockFixture(t, chain, 50, raw, w)
	r, ok := checkTransfer(t, chain.pol, f.e, f.w)
	if !ok || r.Claims.TransferEffect.Status != statusProven || r.Transaction["sign_mode"] != "SIGN_MODE_LEGACY_AMINO_JSON" || r.Transaction["signing_mode"] != signingModeSingle {
		t.Fatalf("valid amino-json transfer not proven: ok=%v %+v %+v", ok, r.Claims, r.Transaction)
	}
	if r.Execution["commit_time"] != f.next.Time.UTC().Format(time.RFC3339Nano) {
		t.Fatalf("unexpected commit_time: %+v", r.Execution)
	}

	// Wrong account number must fail signature check.
	wBad := f.w
	wBad.AccountNumber = 15
	if r2, ok := checkTransfer(t, chain.pol, f.e, wBad); ok || !strings.Contains(r2.Claims.Authorisation.Reason, "signature does not verify") {
		t.Fatalf("wrong account number accepted: ok=%v %+v", ok, r2.Claims)
	}

	// Tampered signature must fail.
	var txRaw txtypes.TxRaw
	if err := proto.Unmarshal(raw, &txRaw); err != nil {
		t.Fatal(err)
	}
	txRaw.Signatures[0][0] ^= 1
	if _, err := verifyTransaction(wire(t, &txRaw), chain.pol.ChainID, f.w); err == nil {
		t.Fatal("tampered amino-json signature accepted")
	}
}

func TestMultisigTransfer(t *testing.T) {
	chain := newTestChain("test-msig", 100)
	k0, k1, k2 := secp256k1.GenPrivKey(), secp256k1.GenPrivKey(), secp256k1.GenPrivKey()

	t.Run("2-of-2 amino-json anchor", func(t *testing.T) {
		memo := "zr1:anc:" + strings.Repeat("7", 32) + ":1:" + strings.Repeat("ab", 32)
		raw, msigAddr := makeSignedMultisigTx(t, chain.pol.ChainID, 2, []*secp256k1.PrivKey{k0, k1}, []multisigMemberSpec{
			{0, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON},
			{1, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON},
		}, "", 1, memo, 19, 0)
		w := transferWant{Sender: msigAddr, Recipient: msigAddr, Amount: "1", AccountNumber: 19, Memo: &memo, RequireExecution: true}
		f := buildBlockFixture(t, chain, 60, raw, w)
		r, ok := checkTransfer(t, chain.pol, f.e, f.w)
		if !ok || r.Claims.TransferEffect.Status != statusProven || r.Transaction["signing_mode"] != "multisig" || r.Transaction["memo_class"] != "anc" || r.Transaction["sign_mode"] != "SIGN_MODE_LEGACY_AMINO_JSON" {
			t.Fatalf("valid 2-of-2 multisig anchor failed: ok=%v %+v %+v", ok, r.Claims, r.Transaction)
		}
		msigFacts, _ := r.Transaction["multisig"].(map[string]any)
		if msigFacts["threshold"] != 2 || msigFacts["total_keys"] != 2 {
			t.Fatalf("unexpected multisig facts: %+v", msigFacts)
		}
	})

	t.Run("2-of-3 mixed direct and amino-json", func(t *testing.T) {
		recipient := address(t, secp256k1.GenPrivKey().PubKey().Address())
		raw, msigAddr := makeSignedMultisigTx(t, chain.pol.ChainID, 2, []*secp256k1.PrivKey{k0, k1, k2}, []multisigMemberSpec{
			{0, signing.SignMode_SIGN_MODE_DIRECT},
			{2, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON},
		}, recipient, 777, "", 21, 5)
		w := transferWant{Sender: msigAddr, Recipient: recipient, Amount: "777", AccountNumber: 21, RequireExecution: true}
		f := buildBlockFixture(t, chain, 62, raw, w)
		r, ok := checkTransfer(t, chain.pol, f.e, f.w)
		if !ok || r.Claims.TransferEffect.Status != statusProven || r.Transaction["signing_mode"] != "multisig" {
			t.Fatalf("valid 2-of-3 mixed-mode multisig failed: ok=%v %+v %+v", ok, r.Claims, r.Transaction)
		}
		msigFacts := r.Transaction["multisig"].(map[string]any)
		if msigFacts["threshold"] != 2 || msigFacts["total_keys"] != 3 {
			t.Fatalf("unexpected 2-of-3 multisig facts: %+v", msigFacts)
		}
	})

	t.Run("3-of-3 all direct", func(t *testing.T) {
		recipient := address(t, secp256k1.GenPrivKey().PubKey().Address())
		raw, msigAddr := makeSignedMultisigTx(t, chain.pol.ChainID, 3, []*secp256k1.PrivKey{k0, k1, k2}, []multisigMemberSpec{
			{0, signing.SignMode_SIGN_MODE_DIRECT},
			{1, signing.SignMode_SIGN_MODE_DIRECT},
			{2, signing.SignMode_SIGN_MODE_DIRECT},
		}, recipient, 999, "", 23, 2)
		w := transferWant{Sender: msigAddr, Recipient: recipient, Amount: "999", AccountNumber: 23, RequireExecution: true}
		f := buildBlockFixture(t, chain, 64, raw, w)
		if r, ok := checkTransfer(t, chain.pol, f.e, f.w); !ok || r.Claims.TransferEffect.Status != statusProven {
			t.Fatalf("valid 3-of-3 multisig failed: ok=%v %+v", ok, r.Claims)
		}
	})

	t.Run("5-of-8 bitarray byte boundary", func(t *testing.T) {
		keys8 := make([]*secp256k1.PrivKey, 8)
		for i := range keys8 {
			keys8[i] = secp256k1.GenPrivKey()
		}
		recipient := address(t, secp256k1.GenPrivKey().PubKey().Address())
		raw, msigAddr := makeSignedMultisigTx(t, chain.pol.ChainID, 5, keys8, []multisigMemberSpec{
			{0, signing.SignMode_SIGN_MODE_DIRECT},
			{2, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON},
			{4, signing.SignMode_SIGN_MODE_DIRECT},
			{6, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON},
			{7, signing.SignMode_SIGN_MODE_DIRECT},
		}, recipient, 42, "", 25, 1)
		w := transferWant{Sender: msigAddr, Recipient: recipient, Amount: "42", AccountNumber: 25, RequireExecution: true}
		f := buildBlockFixture(t, chain, 66, raw, w)
		if r, ok := checkTransfer(t, chain.pol, f.e, f.w); !ok || r.Claims.TransferEffect.Status != statusProven {
			t.Fatalf("valid 5-of-8 multisig failed: ok=%v %+v", ok, r.Claims)
		}
	})

	t.Run("refusals", func(t *testing.T) {
		recipient := address(t, secp256k1.GenPrivKey().PubKey().Address())
		// Below threshold (1-of-2)
		raw1of2, msigAddr := makeSignedMultisigTx(t, chain.pol.ChainID, 2, []*secp256k1.PrivKey{k0, k1}, []multisigMemberSpec{
			{0, signing.SignMode_SIGN_MODE_DIRECT},
		}, recipient, 100, "", 5, 0)
		w := transferWant{Sender: msigAddr, Recipient: recipient, Amount: "100", AccountNumber: 5}
		if _, err := verifyTransaction(raw1of2, chain.pol.ChainID, w); err == nil || !strings.Contains(err.Error(), "below threshold") {
			t.Fatalf("1-of-2 accepted: %v", err)
		}

		// Valid 3 signatures on 2-of-3, then corrupt the 3rd signature — every present signature must verify.
		raw3, msig3Addr := makeSignedMultisigTx(t, chain.pol.ChainID, 2, []*secp256k1.PrivKey{k0, k1, k2}, []multisigMemberSpec{
			{0, signing.SignMode_SIGN_MODE_DIRECT},
			{1, signing.SignMode_SIGN_MODE_DIRECT},
			{2, signing.SignMode_SIGN_MODE_DIRECT},
		}, recipient, 100, "", 5, 0)
		var txRaw txtypes.TxRaw
		if err := proto.Unmarshal(raw3, &txRaw); err != nil {
			t.Fatal(err)
		}
		var msig multisigv1beta1.MultiSignature
		if err := protoV2.Unmarshal(txRaw.Signatures[0], &msig); err != nil {
			t.Fatal(err)
		}
		msig.Signatures[2][0] ^= 1
		txRaw.Signatures[0] = wireV2(t, &msig)
		w3 := transferWant{Sender: msig3Addr, Recipient: recipient, Amount: "100", AccountNumber: 5}
		if _, err := verifyTransaction(wire(t, &txRaw), chain.pol.ChainID, w3); err == nil || !strings.Contains(err.Error(), "does not verify") {
			t.Fatalf("bad 3rd signature alongside 2 valid accepted: %v", err)
		}

		// Duplicate member pubkey
		rawDup, dupAddr := makeSignedMultisigTx(t, chain.pol.ChainID, 2, []*secp256k1.PrivKey{k0, k0}, []multisigMemberSpec{
			{0, signing.SignMode_SIGN_MODE_DIRECT},
			{1, signing.SignMode_SIGN_MODE_DIRECT},
		}, recipient, 100, "", 5, 0)
		if _, err := verifyTransaction(rawDup, chain.pol.ChainID, transferWant{Sender: dupAddr, Recipient: recipient, Amount: "100", AccountNumber: 5}); err == nil || !strings.Contains(err.Error(), "duplicate member") {
			t.Fatalf("duplicate member key accepted: %v", err)
		}

		// Non-zero trailing unused bits in CompactBitArray
		rawValid, validAddr := makeSignedMultisigTx(t, chain.pol.ChainID, 2, []*secp256k1.PrivKey{k0, k1}, []multisigMemberSpec{
			{0, signing.SignMode_SIGN_MODE_DIRECT},
			{1, signing.SignMode_SIGN_MODE_DIRECT},
		}, recipient, 100, "", 5, 0)
		var txBA txtypes.TxRaw
		var authBA txtypes.AuthInfo
		_ = proto.Unmarshal(rawValid, &txBA)
		_ = proto.Unmarshal(txBA.AuthInfoBytes, &authBA)
		authBA.SignerInfos[0].ModeInfo.GetMulti().Bitarray.Elems[0] |= 0x01 // unused bit 0 when n=2
		txBA.AuthInfoBytes = wire(t, &authBA)
		if _, err := verifyTransaction(wire(t, &txBA), chain.pol.ChainID, transferWant{Sender: validAddr, Recipient: recipient, Amount: "100", AccountNumber: 5}); err == nil || !strings.Contains(err.Error(), "trailing bits") {
			t.Fatalf("non-zero trailing bitarray bits accepted: %v", err)
		}

		// Wrong bitarray length (n=3 bitarray on 2-key multisig)
		var txLen txtypes.TxRaw
		var authLen txtypes.AuthInfo
		_ = proto.Unmarshal(rawValid, &txLen)
		_ = proto.Unmarshal(txLen.AuthInfoBytes, &authLen)
		ba3 := cryptotypes.NewCompactBitArray(3)
		ba3.SetIndex(0, true)
		ba3.SetIndex(1, true)
		authLen.SignerInfos[0].ModeInfo.GetMulti().Bitarray = ba3
		txLen.AuthInfoBytes = wire(t, &authLen)
		if _, err := verifyTransaction(wire(t, &txLen), chain.pol.ChainID, transferWant{Sender: validAddr, Recipient: recipient, Amount: "100", AccountNumber: 5}); err == nil || !strings.Contains(err.Error(), "bitarray length") {
			t.Fatalf("mismatched bitarray length accepted: %v", err)
		}

		// Unknown protobuf field inside MultiSignature container
		var txUnk txtypes.TxRaw
		_ = proto.Unmarshal(rawValid, &txUnk)
		txUnk.Signatures[0] = append(append([]byte{}, txUnk.Signatures[0]...), 0x18, 0x01)
		if _, err := verifyTransaction(wire(t, &txUnk), chain.pol.ChainID, transferWant{Sender: validAddr, Recipient: recipient, Amount: "100", AccountNumber: 5}); err == nil || !strings.Contains(err.Error(), "multisig signature container") {
			t.Fatalf("unknown MultiSignature field accepted: %v", err)
		}

		// Wrong account number
		if _, err := verifyTransaction(rawValid, chain.pol.ChainID, transferWant{Sender: validAddr, Recipient: recipient, Amount: "100", AccountNumber: 6}); err == nil || !strings.Contains(err.Error(), "does not verify") {
			t.Fatalf("wrong multisig account number accepted: %v", err)
		}
	})
}

func TestBilateralTwoSignerTransfer(t *testing.T) {
	chain := newTestChain("test-bilat", 100)
	payer := secp256k1.GenPrivKey()
	payee := secp256k1.GenPrivKey()
	payerAddr := address(t, payer.PubKey().Address())
	payeeAddr := address(t, payee.PubKey().Address())
	payDigest := strings.Repeat("ef", 32)
	memo := "zr1:pay:" + payDigest

	buildBilateral := func(mode0, mode1 signing.SignMode, secondMsg *banktypes.MsgSend, tamperSecondSig bool) []byte {
		msg0 := &banktypes.MsgSend{FromAddress: payerAddr, ToAddress: payeeAddr, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 1000000))}
		if secondMsg == nil {
			secondMsg = &banktypes.MsgSend{FromAddress: payeeAddr, ToAddress: payeeAddr, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 1))}
		}
		body := &txtypes.TxBody{
			Messages: []*codectypes.Any{
				{TypeUrl: msgSendURL, Value: wire(t, msg0)},
				{TypeUrl: msgSendURL, Value: wire(t, secondMsg)},
			},
			Memo:          memo,
			TimeoutHeight: 500,
		}
		auth := &txtypes.AuthInfo{
			SignerInfos: []*txtypes.SignerInfo{
				{
					PublicKey: &codectypes.Any{TypeUrl: secp256k1URL, Value: wire(t, payer.PubKey())},
					ModeInfo:  &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: mode0}}},
					Sequence:  4,
				},
				{
					PublicKey: &codectypes.Any{TypeUrl: secp256k1URL, Value: wire(t, payee.PubKey())},
					ModeInfo:  &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: mode1}}},
					Sequence:  9,
				},
			},
			Fee: &txtypes.Fee{GasLimit: 220000, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 220000))},
		}
		raw := &txtypes.TxRaw{BodyBytes: wire(t, body), AuthInfoBytes: wire(t, auth)}
		doc0, err := signDocBytes(mode0, raw, chain.pol.ChainID, payerAddr, 11, 4)
		if err != nil {
			t.Fatal(err)
		}
		doc1, err := signDocBytes(mode1, raw, chain.pol.ChainID, payeeAddr, 22, 9)
		if err != nil {
			t.Fatal(err)
		}
		if tamperSecondSig {
			// Counterparty signed a different memo (as in t14_paid_act.py case 2).
			bodyOther := *body
			bodyOther.Memo = "zr1:pay:" + strings.Repeat("00", 32)
			rawOther := &txtypes.TxRaw{BodyBytes: wire(t, &bodyOther), AuthInfoBytes: raw.AuthInfoBytes}
			doc1, err = signDocBytes(mode1, rawOther, chain.pol.ChainID, payeeAddr, 22, 9)
			if err != nil {
				t.Fatal(err)
			}
		}
		sig0, err := payer.Sign(doc0)
		if err != nil {
			t.Fatal(err)
		}
		sig1, err := payee.Sign(doc1)
		if err != nil {
			t.Fatal(err)
		}
		raw.Signatures = [][]byte{sig0, sig1}
		return wire(t, raw)
	}

	t.Run("valid amino-json bilateral payment via CLI", func(t *testing.T) {
		raw := buildBilateral(signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON, nil, false)
		w := transferWant{
			Sender:                    payerAddr,
			Recipient:                 payeeAddr,
			Amount:                    "1000000",
			AccountNumber:             11,
			Counterparty:              payeeAddr,
			CounterpartyAccountNumber: 22,
			PayDigest:                 payDigest,
			RequireExecution:          true,
		}
		f := buildBlockFixture(t, chain, 70, raw, w)
		d := t.TempDir()
		save := func(name string, b []byte) string {
			p := filepath.Join(d, name)
			if err := os.WriteFile(p, b, 0600); err != nil {
				t.Fatal(err)
			}
			return p
		}
		code, out, errOut := runCLI(t, map[string]policy{chain.pol.ChainID: chain.pol},
			"transfer", "--chain", chain.pol.ChainID,
			"--tx", save("tx.json", f.e.Tx), "--commit", save("commit.json", f.e.Commit), "--validators", save("validators.json", f.e.Validators),
			"--block-results", save("br.json", f.e.BlockResults), "--next-commit", save("nc.json", f.e.NextCommit), "--next-validators", save("nv.json", f.e.NextValidators),
			"--txhash", f.w.TxHash, "--height", strconv.FormatInt(f.w.Height, 10),
			"--sender", payerAddr, "--recipient", payeeAddr, "--amount", "1000000", "--account-number", "11",
			"--counterparty", payeeAddr, "--counterparty-account-number", "22",
			"--pay-digest", payDigest, "--require-execution",
		)
		var r transferReport
		if code != 0 || json.Unmarshal([]byte(out), &r) != nil {
			t.Fatalf("bilateral CLI failed: exit %d stderr=%q\n%s", code, errOut, out)
		}
		if r.Claims.TransferEffect.Status != statusProven || r.Transaction["signing_mode"] != "bilateral_two_signer" ||
			r.Transaction["counterparty"] != payeeAddr || r.Transaction["counterparty_sequence"] != "9" {
			t.Fatalf("unexpected bilateral report: %+v %+v", r.Claims, r.Transaction)
		}
		if r.Execution["commit_time"] != f.next.Time.UTC().Format(time.RFC3339Nano) {
			t.Fatalf("missing commit_time: %+v", r.Execution)
		}
	})

	t.Run("bilateral where payer is 2-of-2 multisig and counterparty is single key", func(t *testing.T) {
		mk0, mk1 := secp256k1.GenPrivKey(), secp256k1.GenPrivKey()
		_, anyMPK, msigPayer := makeMultisigPubKey(t, 2, []*secp256k1.PrivKey{mk0, mk1})
		msg0 := &banktypes.MsgSend{FromAddress: msigPayer, ToAddress: payeeAddr, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 500))}
		msg1 := &banktypes.MsgSend{FromAddress: payeeAddr, ToAddress: payeeAddr, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 1))}
		body := &txtypes.TxBody{
			Messages: []*codectypes.Any{
				{TypeUrl: msgSendURL, Value: wire(t, msg0)},
				{TypeUrl: msgSendURL, Value: wire(t, msg1)},
			},
			Memo: memo,
		}
		ba := cryptotypes.NewCompactBitArray(2)
		ba.SetIndex(0, true)
		ba.SetIndex(1, true)
		auth := &txtypes.AuthInfo{
			SignerInfos: []*txtypes.SignerInfo{
				{
					PublicKey: anyMPK,
					ModeInfo: &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Multi_{Multi: &txtypes.ModeInfo_Multi{
						Bitarray: ba,
						ModeInfos: []*txtypes.ModeInfo{
							{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: signing.SignMode_SIGN_MODE_DIRECT}}},
							{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: signing.SignMode_SIGN_MODE_DIRECT}}},
						},
					}}},
					Sequence: 2,
				},
				{
					PublicKey: &codectypes.Any{TypeUrl: secp256k1URL, Value: wire(t, payee.PubKey())},
					ModeInfo:  &txtypes.ModeInfo{Sum: &txtypes.ModeInfo_Single_{Single: &txtypes.ModeInfo_Single{Mode: signing.SignMode_SIGN_MODE_DIRECT}}},
					Sequence:  6,
				},
			},
			Fee: &txtypes.Fee{GasLimit: 220000, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 220000))},
		}
		raw := &txtypes.TxRaw{BodyBytes: wire(t, body), AuthInfoBytes: wire(t, auth)}
		_, sig0 := signMultisigFor(t, chain.pol.ChainID, raw, msigPayer, []*secp256k1.PrivKey{mk0, mk1}, []multisigMemberSpec{
			{0, signing.SignMode_SIGN_MODE_DIRECT},
			{1, signing.SignMode_SIGN_MODE_DIRECT},
		}, 30, 2)
		doc1, err := signDocBytes(signing.SignMode_SIGN_MODE_DIRECT, raw, chain.pol.ChainID, payeeAddr, 22, 6)
		if err != nil {
			t.Fatal(err)
		}
		sig1, err := payee.Sign(doc1)
		if err != nil {
			t.Fatal(err)
		}
		raw.Signatures = [][]byte{sig0, sig1}
		w := transferWant{
			Sender:                    msigPayer,
			Recipient:                 payeeAddr,
			Amount:                    "500",
			AccountNumber:             30,
			Counterparty:              payeeAddr,
			CounterpartyAccountNumber: 22,
			PayDigest:                 payDigest,
			RequireExecution:          true,
		}
		f := buildBlockFixture(t, chain, 72, wire(t, raw), w)
		if r, ok := checkTransfer(t, chain.pol, f.e, f.w); !ok || r.Claims.TransferEffect.Status != statusProven || r.Transaction["signing_mode"] != "bilateral_two_signer" {
			t.Fatalf("bilateral multisig+single failed: ok=%v %+v", ok, r.Claims)
		}
	})

	t.Run("bilateral refusals", func(t *testing.T) {
		validRaw := buildBilateral(signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON, nil, false)
		w := transferWant{
			Sender: payerAddr, Recipient: payeeAddr, Amount: "1000000", AccountNumber: 11,
			Counterparty: payeeAddr, CounterpartyAccountNumber: 22, PayDigest: payDigest,
		}
		// Counterparty signed another text
		badSigRaw := buildBilateral(signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON, nil, true)
		if _, err := verifyTransaction(badSigRaw, chain.pol.ChainID, w); err == nil || !strings.Contains(err.Error(), "counterparty signer") {
			t.Fatalf("mismatched counterparty signature accepted: %v", err)
		}
		// Single-signer tx checked with --counterparty must fail
		singleRaw := makeSignedSingleTx(t, chain.pol.ChainID, payer, payeeAddr, 1000000, memo, 11, 4, 500, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON)
		if _, err := verifyTransaction(singleRaw, chain.pol.ChainID, w); err == nil || !strings.Contains(err.Error(), "exactly 2 are required") {
			t.Fatalf("single-signer tx accepted as bilateral: %v", err)
		}
		// Bilateral tx checked WITHOUT --counterparty must fail
		wNoCounterparty := w
		wNoCounterparty.Counterparty = ""
		wNoCounterparty.CounterpartyAccountNumber = 0
		if _, err := verifyTransaction(validRaw, chain.pol.ChainID, wNoCounterparty); err == nil || !strings.Contains(err.Error(), "2 messages") {
			t.Fatalf("bilateral tx accepted without --counterparty: %v", err)
		}
		// Wrong counterparty account number
		wBadAcc := w
		wBadAcc.CounterpartyAccountNumber = 999
		if _, err := verifyTransaction(validRaw, chain.pol.ChainID, wBadAcc); err == nil || !strings.Contains(err.Error(), "counterparty signer") {
			t.Fatalf("wrong counterparty account number accepted: %v", err)
		}
		// Second message sends 2uzrn instead of 1uzrn
		badAmt := buildBilateral(signing.SignMode_SIGN_MODE_DIRECT, signing.SignMode_SIGN_MODE_DIRECT,
			&banktypes.MsgSend{FromAddress: payeeAddr, ToAddress: payeeAddr, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 2))}, false)
		if _, err := verifyTransaction(badAmt, chain.pol.ChainID, w); err == nil || !strings.Contains(err.Error(), "1uzrn self-send") {
			t.Fatalf("2uzrn second message accepted: %v", err)
		}
		// Second message sends to someone other than counterparty
		badTo := buildBilateral(signing.SignMode_SIGN_MODE_DIRECT, signing.SignMode_SIGN_MODE_DIRECT,
			&banktypes.MsgSend{FromAddress: payeeAddr, ToAddress: payerAddr, Amount: sdk.NewCoins(sdk.NewInt64Coin(nativeDenom, 1))}, false)
		if _, err := verifyTransaction(badTo, chain.pol.ChainID, w); err == nil || !strings.Contains(err.Error(), "1uzrn self-send") {
			t.Fatalf("non-self-send second message accepted: %v", err)
		}
	})
}

func TestExternalPolicyFiles(t *testing.T) {
	chain := newTestChain("custom-4val", 40, 30, 20, 10)
	f := newTransfer(t, chain, txSpec{})
	d := t.TempDir()
	save := func(name string, b []byte) string {
		p := filepath.Join(d, name)
		if err := os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	// Mix integer and decimal-string voting_power to verify both forms.
	var vals []map[string]any
	for i, v := range chain.pol.Validators {
		var pow any = v.Power
		if i%2 == 1 {
			pow = strconv.FormatInt(v.Power, 10)
		}
		vals = append(vals, map[string]any{"public_key_base64": v.PublicKey, "voting_power": pow})
	}
	polBytes, err := json.Marshal(map[string]any{
		"chain_id":   chain.pol.ChainID,
		"label":      "CUSTOM_QUORUM",
		"words":      "Four test validators reviewed externally.",
		"source":     "test-external-policy.json",
		"validators": vals,
	})
	if err != nil {
		t.Fatal(err)
	}
	polPath := save("policy.json", polBytes)
	baseArgs := []string{
		"transfer", "--chain", chain.pol.ChainID, "--policy", polPath,
		"--tx", save("tx.json", f.e.Tx), "--commit", save("commit.json", f.e.Commit), "--validators", save("validators.json", f.e.Validators),
		"--block-results", save("br.json", f.e.BlockResults), "--next-commit", save("nc.json", f.e.NextCommit), "--next-validators", save("nv.json", f.e.NextValidators),
		"--txhash", f.w.TxHash, "--height", strconv.FormatInt(f.w.Height, 10),
		"--sender", f.w.Sender, "--recipient", f.w.Recipient, "--amount", f.w.Amount, "--account-number", strconv.FormatUint(f.w.AccountNumber, 10),
		"--require-execution",
	}

	// Custom chain (not in compiled table) works with --policy alone.
	code, out, errOut := runCLI(t, compiledPolicies(), baseArgs...)
	var r transferReport
	if code != 0 || json.Unmarshal([]byte(out), &r) != nil {
		t.Fatalf("external policy transfer failed: exit %d stderr=%q\n%s", code, errOut, out)
	}
	wantSHA := digest(polBytes)
	if r.AttestedBy.PolicySource != policySourceFile || r.AttestedBy.PolicySHA256 != wantSHA || r.InputSHA256["policy"] != wantSHA || len(r.AttestedBy.Validators) != 4 {
		t.Fatalf("external policy metadata mismatch: %+v %+v", r.AttestedBy, r.InputSHA256)
	}

	// State subcommand also accepts --policy.
	sf := newStateFixture(t, chain)
	sw := stateWant{Height: sf.h, Kind: "account", Address: address(t, sf.holder)}
	se := sf.valid(t, sw)
	code, out, errOut = runCLI(t, compiledPolicies(),
		"state", "--chain", chain.pol.ChainID, "--policy", polPath,
		"--query", save("q.json", se.Query), "--next-commit", save("snc.json", se.NextCommit), "--next-validators", save("snv.json", se.NextValidators),
		"--height", "3", "--kind", "account", "--address", sw.Address,
	)
	var sr stateReport
	if code != 0 || json.Unmarshal([]byte(out), &sr) != nil || sr.AttestedBy.PolicySource != policySourceFile || sr.AttestedBy.PolicySHA256 != wantSHA || sr.InputSHA256["policy"] != wantSHA {
		t.Fatalf("external policy state failed: exit %d stderr=%q\n%s", code, errOut, out)
	}

	// Overriding a compiled chain requires --allow-policy-override.
	overrideChain := newTestChain("zerone-1", 100)
	of := newTransfer(t, overrideChain, txSpec{})
	overrideBytes, _ := json.Marshal(map[string]any{
		"chain_id": "zerone-1",
		"label":    "OVERRIDE_TEST",
		"words":    "Explicitly overridden for rehearsal testing.",
		"source":   "override-policy.json",
		"validators": []map[string]any{{
			"public_key_base64": overrideChain.pol.Validators[0].PublicKey,
			"voting_power":      100,
		}},
	})
	overridePath := save("override.json", overrideBytes)
	overrideArgs := []string{
		"transfer", "--chain", "zerone-1", "--policy", overridePath,
		"--tx", save("otx.json", of.e.Tx), "--commit", save("ocommit.json", of.e.Commit), "--validators", save("ovals.json", of.e.Validators),
		"--txhash", of.w.TxHash, "--height", strconv.FormatInt(of.w.Height, 10),
		"--sender", of.w.Sender, "--recipient", of.w.Recipient, "--amount", of.w.Amount, "--account-number", strconv.FormatUint(of.w.AccountNumber, 10),
	}
	if code, _, _ := runCLI(t, compiledPolicies(), overrideArgs...); code != 2 {
		t.Fatalf("compiled chain override without --allow-policy-override got exit %d, want 2", code)
	}
	if code, out, errOut := runCLI(t, compiledPolicies(), append(overrideArgs, "--allow-policy-override")...); code != 0 || !strings.Contains(out, `"policy_source": "policy_file"`) {
		t.Fatalf("compiled chain override WITH --allow-policy-override failed: exit %d stderr=%q\n%s", code, errOut, out)
	}

	// Malformed policy files must be refused.
	key := chain.pol.Validators[0].PublicKey
	badPolicies := map[string]string{
		"unknown top field":       `{"chain_id":"x","label":"L","words":"W","source":"S","extra":1,"validators":[{"public_key_base64":"` + key + `","voting_power":1}]}`,
		"unknown validator field": `{"chain_id":"x","label":"L","words":"W","source":"S","validators":[{"public_key_base64":"` + key + `","voting_power":1,"note":"x"}]}`,
		"missing words":           `{"chain_id":"x","label":"L","source":"S","validators":[{"public_key_base64":"` + key + `","voting_power":1}]}`,
		"chain mismatch":          `{"chain_id":"y","label":"L","words":"W","source":"S","validators":[{"public_key_base64":"` + key + `","voting_power":1}]}`,
		"empty validators":        `{"chain_id":"x","label":"L","words":"W","source":"S","validators":[]}`,
		"zero voting power":       `{"chain_id":"x","label":"L","words":"W","source":"S","validators":[{"public_key_base64":"` + key + `","voting_power":0}]}`,
		"duplicate validator":     `{"chain_id":"x","label":"L","words":"W","source":"S","validators":[{"public_key_base64":"` + key + `","voting_power":1},{"public_key_base64":"` + key + `","voting_power":1}]}`,
		"duplicate json key":      `{"chain_id":"x","chain_id":"x","label":"L","words":"W","source":"S","validators":[{"public_key_base64":"` + key + `","voting_power":1}]}`,
		"case alias":              `{"Chain_id":"x","label":"L","words":"W","source":"S","validators":[{"public_key_base64":"` + key + `","voting_power":1}]}`,
	}
	for name, raw := range badPolicies {
		if _, err := loadPolicyFile([]byte(raw), "x"); err == nil {
			t.Fatalf("invalid policy %q accepted", name)
		}
	}
}
