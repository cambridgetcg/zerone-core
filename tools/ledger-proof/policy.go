package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/cometbft/cometbft/crypto/ed25519"
	rpctypes "github.com/cometbft/cometbft/rpc/core/types"
	cmttypes "github.com/cometbft/cometbft/types"
)

const oneOperatorLabel = "ONE_OPERATOR"

const oneOperatorWords = "One operator's validator key signed these headers. " +
	"This shows what that operator's chain recorded. " +
	"It is not independent confirmation and not a promise of finality."

const (
	policySourceCompiled = "compiled"
	policySourceFile     = "policy_file"
)

type pinnedValidator struct {
	PublicKey string // standard base64 of a 32-byte Ed25519 key
	Power     int64
}

// A policy pins a chain's complete validator set. Compiled policies cover the
// repository's known networks; an external policy file can verify another
// network (or an explicitly overridden validator set) with its digest recorded
// in attested_by.
type policy struct {
	ChainID      string
	Validators   []pinnedValidator
	Label        string
	Words        string
	Source       string
	PolicySource string // "compiled" (default when empty) or "policy_file"
	PolicySHA256 string // hex SHA-256 of the policy file bytes when loaded from file
}

// compiledPolicies is the built-in trust table main uses. Every entry reuses
// pins this repository already holds. The x/bank and x/auth key layouts the
// state command reads are identical in cosmos-sdk v0.50.15 and v0.53.8, so the
// entries do not name an SDK line.
func compiledPolicies() map[string]policy {
	return map[string]policy{
		"zerone-dev-1": {
			ChainID:      "zerone-dev-1",
			Validators:   []pinnedValidator{{PublicKey: "C7jBQ2qhJ6uORoLnFoshmLIeKOeOtDnDlCsWdpgsJBg=", Power: 1000000}},
			Label:        oneOperatorLabel,
			Words:        oneOperatorWords,
			Source:       "tools/research-checkpoint/verify.go (public key); dashboard/public/research/checkpoints/2026-09-14-demimetric-v1/chain/validators.json (voting power at height 183706)",
			PolicySource: policySourceCompiled,
		},
		"zerone-testnet-1": {
			ChainID:      "zerone-testnet-1",
			Validators:   []pinnedValidator{{PublicKey: "Fi59pHgJWWSYvydfBDz/vuY0sAyWDtlaRBnT2lOfRPU=", Power: 100000}},
			Label:        oneOperatorLabel,
			Words:        oneOperatorWords,
			Source:       "deploy/testnet/artifacts/genesis.json (public key); deploy/topology/testnet/topology.json (validator address); observed /validators height 4632063 (voting power 100000)",
			PolicySource: policySourceCompiled,
		},
		"zerone-1": {
			ChainID:      "zerone-1",
			Validators:   []pinnedValidator{{PublicKey: "LA944mpk44k8Jr9EN/uOzSSf8G+Ng2LiIvf9FJBkl80=", Power: 11111}},
			Label:        oneOperatorLabel,
			Words:        oneOperatorWords,
			Source:       "deploy/legacy-observer/checkpoint/main.go (lines 32-34)",
			PolicySource: policySourceCompiled,
		},
	}
}

// loadPolicyFile parses a reviewed external trust-policy JSON file using exact
// field matching so unknown or case-aliased keys are refused.
func loadPolicyFile(raw []byte, expectedChainID string) (policy, error) {
	if err := strictJSON(raw); err != nil {
		return policy{}, fmt.Errorf("policy file: %w", err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return policy{}, fmt.Errorf("policy file: %w", err)
	}
	for k := range top {
		switch k {
		case "chain_id", "label", "words", "source", "validators":
		default:
			return policy{}, fmt.Errorf("policy file: unexpected member %q", k)
		}
	}
	readStr := func(key string) (string, error) {
		v, ok := top[key]
		if !ok {
			return "", fmt.Errorf("policy file: missing %q", key)
		}
		var s string
		if err := json.Unmarshal(v, &s); err != nil || s == "" {
			return "", fmt.Errorf("policy file: %q must be a nonempty string", key)
		}
		return s, nil
	}
	chainID, err := readStr("chain_id")
	if err != nil {
		return policy{}, err
	}
	if chainID != expectedChainID {
		return policy{}, fmt.Errorf("policy file is for chain %q, not --chain %q", chainID, expectedChainID)
	}
	label, err := readStr("label")
	if err != nil {
		return policy{}, err
	}
	words, err := readStr("words")
	if err != nil {
		return policy{}, err
	}
	source, err := readStr("source")
	if err != nil {
		return policy{}, err
	}
	valsRaw, ok := top["validators"]
	if !ok {
		return policy{}, errors.New(`policy file: missing "validators"`)
	}
	var rawList []json.RawMessage
	if err := json.Unmarshal(valsRaw, &rawList); err != nil || len(rawList) == 0 {
		return policy{}, errors.New(`policy file: "validators" must be a nonempty array`)
	}
	vals := make([]pinnedValidator, 0, len(rawList))
	for i, item := range rawList {
		var m map[string]json.RawMessage
		if err := json.Unmarshal(item, &m); err != nil {
			return policy{}, fmt.Errorf("policy file: validator[%d]: %w", i, err)
		}
		for k := range m {
			switch k {
			case "public_key_base64", "voting_power":
			default:
				return policy{}, fmt.Errorf("policy file: validator[%d]: unexpected member %q", i, k)
			}
		}
		var pk string
		if err := json.Unmarshal(m["public_key_base64"], &pk); err != nil || pk == "" {
			return policy{}, fmt.Errorf("policy file: validator[%d]: invalid public_key_base64", i)
		}
		var power int64
		if err := json.Unmarshal(m["voting_power"], &power); err != nil {
			var powerText string
			if err2 := json.Unmarshal(m["voting_power"], &powerText); err2 != nil {
				return policy{}, fmt.Errorf("policy file: validator[%d]: invalid voting_power", i)
			}
			u, err2 := canonicalUint(powerText, "voting_power")
			if err2 != nil || u == 0 || u > uint64(cmttypes.MaxTotalVotingPower) {
				return policy{}, fmt.Errorf("policy file: validator[%d]: invalid voting_power", i)
			}
			power = int64(u)
		}
		vals = append(vals, pinnedValidator{PublicKey: pk, Power: power})
	}
	p := policy{
		ChainID:      chainID,
		Validators:   vals,
		Label:        label,
		Words:        words,
		Source:       source,
		PolicySource: policySourceFile,
		PolicySHA256: digest(raw),
	}
	if _, err := p.validatorSet(); err != nil {
		return policy{}, fmt.Errorf("policy file: %w", err)
	}
	return p, nil
}

func resolvePolicy(policies map[string]policy, chain, policyPath string, allowOverride bool) (policy, []byte, error) {
	if policyPath == "" {
		if allowOverride {
			return policy{}, nil, usageError("--allow-policy-override requires --policy")
		}
		p, err := lookupPolicy(policies, chain)
		return p, nil, err
	}
	if _, exists := policies[chain]; exists && !allowOverride {
		return policy{}, nil, usagef("chain %q already has a compiled trust policy; pass --allow-policy-override to replace it with --policy", chain)
	}
	raw, err := readInput(policyPath)
	if err != nil {
		return policy{}, nil, fmt.Errorf("--policy: %w", err)
	}
	p, err := loadPolicyFile(raw, chain)
	if err != nil {
		return policy{}, nil, err
	}
	return p, raw, nil
}

func (p policy) validatorSet() (*cmttypes.ValidatorSet, error) {
	if p.ChainID == "" || len(p.Validators) == 0 || p.Label == "" || p.Words == "" || p.Source == "" {
		return nil, errors.New("incomplete trust policy")
	}
	var total int64
	seen := map[string]bool{}
	vals := make([]*cmttypes.Validator, 0, len(p.Validators))
	for _, v := range p.Validators {
		key, err := base64.StdEncoding.DecodeString(v.PublicKey)
		if err != nil || len(key) != ed25519.PubKeySize || seen[string(key)] || v.Power <= 0 || v.Power > cmttypes.MaxTotalVotingPower-total {
			return nil, errors.New("invalid pinned validator")
		}
		seen[string(key)] = true
		total += v.Power
		vals = append(vals, cmttypes.NewValidator(ed25519.PubKey(key), v.Power))
	}
	return cmttypes.NewValidatorSet(vals), nil
}

type attestedValidator struct {
	Address     string `json:"address"`
	PublicKey   string `json:"public_key_base64"`
	VotingPower string `json:"voting_power"`
}

type attestation struct {
	Label        string              `json:"label"`
	Words        string              `json:"words"`
	Validators   []attestedValidator `json:"validators"`
	PinSource    string              `json:"pin_source"`
	PolicySource string              `json:"policy_source"`
	PolicySHA256 string              `json:"policy_sha256,omitempty"`
}

// attestation states whose signatures every proof in a report rests on.
func (p policy) attestation() attestation {
	src := p.PolicySource
	if src == "" {
		src = policySourceCompiled
	}
	a := attestation{
		Label:        p.Label,
		Words:        p.Words,
		PinSource:    p.Source,
		PolicySource: src,
		PolicySHA256: p.PolicySHA256,
		Validators:   []attestedValidator{},
	}
	if set, err := p.validatorSet(); err == nil {
		for _, v := range set.Validators {
			a.Validators = append(a.Validators, attestedValidator{Address: upperHex(v.Address), PublicKey: base64.StdEncoding.EncodeToString(v.PubKey.Bytes()), VotingPower: strconv.FormatInt(v.VotingPower, 10)})
		}
	}
	return a
}

// trustedHeader returns the header at height only if its validator response
// is exactly the pinned set, that set hashes to the header's validators hash,
// the header hashes to the commit's block ID, and the commit carries valid
// signatures from more than two thirds of the pinned power.
func trustedHeader(p policy, commitRaw, validatorsRaw []byte, height int64) (*cmttypes.SignedHeader, error) {
	pinned, err := p.validatorSet()
	if err != nil {
		return nil, err
	}
	var c rpctypes.ResultCommit
	var v rpctypes.ResultValidators
	if err := rpcResult(commitRaw, &c); err != nil {
		return nil, fmt.Errorf("commit response: %w", err)
	}
	if err := rpcResult(validatorsRaw, &v); err != nil {
		return nil, fmt.Errorf("validators response: %w", err)
	}
	sh := c.SignedHeader
	if err := sh.ValidateBasic(p.ChainID); err != nil {
		return nil, err
	}
	// ValidateBasic leaves the commit's own block ID unchecked, and VerifyCommit
	// panics while canonicalising a malformed one.
	if err := sh.Commit.BlockID.ValidateBasic(); err != nil {
		return nil, fmt.Errorf("commit block ID: %w", err)
	}
	if sh.Height != height {
		return nil, fmt.Errorf("signed header is for height %d, not %d", sh.Height, height)
	}
	if v.BlockHeight != height {
		return nil, fmt.Errorf("validator response is for height %d, not %d", v.BlockHeight, height)
	}
	if len(v.Validators) != pinned.Size() || v.Count != pinned.Size() || v.Total != pinned.Size() {
		return nil, errors.New("validator response is not exactly the pinned set")
	}
	seen := map[string]bool{}
	for _, x := range v.Validators {
		if x == nil || x.PubKey == nil {
			return nil, errors.New("validator response has an empty entry")
		}
		_, want := pinned.GetByAddress(x.Address)
		if want == nil || seen[string(x.Address)] || !x.PubKey.Equals(want.PubKey) || !bytes.Equal(x.PubKey.Address(), x.Address) || x.VotingPower != want.VotingPower {
			return nil, fmt.Errorf("validator %X in the response is not in the pinned set with its pinned power", x.Address)
		}
		seen[string(x.Address)] = true
	}
	if !bytes.Equal(pinned.Hash(), sh.ValidatorsHash) {
		return nil, errors.New("header's validators hash is not the hash of the pinned set")
	}
	if !pinned.HasAddress(sh.ProposerAddress) {
		return nil, errors.New("header's proposer is not in the pinned set")
	}
	// No ValidateBasic checks a commit signature's timestamp, and VerifyCommit
	// panics on one that a protobuf timestamp cannot carry (years 1 to 9999).
	for i, cs := range sh.Commit.Signatures {
		if y := cs.Timestamp.UTC().Year(); y < 1 || y > 9999 {
			return nil, fmt.Errorf("commit signature %d timestamp is outside years 1 to 9999", i)
		}
	}
	if err := verifyCommit(pinned, p.ChainID, height, sh.Commit); err != nil {
		return nil, fmt.Errorf("commit signatures: %w", err)
	}
	return &sh, nil
}

// verifyCommit turns a panic inside CometBFT's commit verification into a
// refusal. Evidence is untrusted input: it may be refused, and must never
// crash the command.
func verifyCommit(set *cmttypes.ValidatorSet, chainID string, height int64, c *cmttypes.Commit) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("commit could not be verified: %v", r)
		}
	}()
	return set.VerifyCommit(chainID, c.BlockID, height, c)
}
