package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"cosmossdk.io/log"
	"cosmossdk.io/store/metrics"
	"cosmossdk.io/store/rootmulti"
	storetypes "cosmossdk.io/store/types"
	abci "github.com/cometbft/cometbft/abci/types"
	rpctypes "github.com/cometbft/cometbft/rpc/core/types"
	cmttypes "github.com/cometbft/cometbft/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	cryptocodec "github.com/cosmos/cosmos-sdk/crypto/codec"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
)

type anchorBuildSpec struct {
	counter uint64
	head    string
	height  int64
	seq     uint64
}

func makeAnchorStreamEvidence(
	t *testing.T,
	chain testChain,
	stream string,
	publisher string,
	accNum uint64,
	buildRaw func(memo string, seq uint64) []byte,
	specs []anchorBuildSpec,
	includeExecution bool,
) ([]anchorEntryEvidence, []*cmttypes.Header) {
	t.Helper()
	entries := make([]anchorEntryEvidence, 0, len(specs))
	headers := make([]*cmttypes.Header, 0, len(specs))
	for _, sp := range specs {
		memo := fmt.Sprintf("zr1:anc:%s:%d:%s", stream, sp.counter, sp.head)
		raw := buildRaw(memo, sp.seq)
		f := buildBlockFixture(t, chain, sp.height, raw, transferWant{
			Sender: publisher, Recipient: publisher, Amount: "1", AccountNumber: accNum, Memo: &memo, RequireExecution: includeExecution,
		})
		ev := f.e
		if !includeExecution {
			ev.BlockResults, ev.NextCommit, ev.NextValidators = nil, nil, nil
		}
		entries = append(entries, anchorEntryEvidence{
			Spec: anchorEntrySpec{
				Counter: sp.counter,
				Head:    sp.head,
				TxHash:  f.w.TxHash,
				Height:  sp.height,
			},
			Evidence: ev,
		})
		headers = append(headers, f.header)
	}
	return entries, headers
}

// buildAccountStateEvidence commits IAVL versions up to max(openH, closeH) and
// produces verified account state proofs for opening (optional absent) and closing heights.
func buildAccountStateEvidence(
	t *testing.T,
	chain testChain,
	addrBytes []byte,
	pubKey cryptotypes.PubKey,
	accNum uint64,
	openH int64, openExists bool, openSeq uint64,
	closeH int64, closeSeq uint64,
) (*stateCheckEvidence, *stateCheckEvidence) {
	t.Helper()
	rs := rootmulti.NewStore(dbm.NewMemDB(), log.NewNopLogger(), metrics.NewNoOpMetrics())
	authKey := storetypes.NewKVStoreKey(authtypes.StoreKey)
	rs.MountStoreWithDB(authKey, storetypes.StoreTypeIAVL, nil)
	if err := rs.LoadLatestVersion(); err != nil {
		t.Fatal(err)
	}
	reg := codectypes.NewInterfaceRegistry()
	authtypes.RegisterInterfaces(reg)
	cryptocodec.RegisterInterfaces(reg)
	accounts := codec.CollInterfaceValue[sdk.AccountI](codec.NewProtoCodec(reg))

	addrStr := address(t, addrBytes)
	keyBytes := sdkAccountKey(t, sdk.AccAddress(addrBytes))
	sentinelAddr := authtypes.NewModuleAddress("fee_collector")
	sentinelBytes, err := accounts.Encode(authtypes.NewEmptyModuleAccount("fee_collector"))
	if err != nil {
		t.Fatal(err)
	}
	hashes := map[int64][]byte{}
	maxH := closeH
	if openH > maxH {
		maxH = openH
	}
	for v := int64(1); v <= maxH; v++ {
		if v == 1 {
			rs.GetKVStore(authKey).Set(sdkAccountKey(t, sentinelAddr), sentinelBytes)
		}
		if v == openH && openExists {
			acc := &authtypes.BaseAccount{Address: addrStr, AccountNumber: accNum, Sequence: openSeq}
			if err := acc.SetPubKey(pubKey); err != nil {
				t.Fatal(err)
			}
			b, err := accounts.Encode(acc)
			if err != nil {
				t.Fatal(err)
			}
			rs.GetKVStore(authKey).Set(keyBytes, b)
		}
		if v == closeH {
			acc := &authtypes.BaseAccount{Address: addrStr, AccountNumber: accNum, Sequence: closeSeq}
			if err := acc.SetPubKey(pubKey); err != nil {
				t.Fatal(err)
			}
			b, err := accounts.Encode(acc)
			if err != nil {
				t.Fatal(err)
			}
			rs.GetKVStore(authKey).Set(keyBytes, b)
		}
		id := rs.Commit()
		hashes[id.Version] = id.Hash
	}
	prove := func(h int64) *stateCheckEvidence {
		res, err := rs.Query(&storetypes.RequestQuery{Path: "/" + authtypes.StoreKey + "/key", Data: keyBytes, Height: h, Prove: true})
		if err != nil {
			t.Fatal(err)
		}
		res.Height = h
		nextH := chain.header(t, h+1)
		nextH.AppHash = hashes[h]
		return &stateCheckEvidence{
			Height: h,
			Evidence: stateEvidence{
				Query:          envelope(t, rpctypes.ResultABCIQuery{Response: abci.ResponseQuery(*res)}),
				NextCommit:     envelope(t, chain.commit(t, nextH)),
				NextValidators: chain.validators(t, h+1),
			},
		}
	}
	return prove(openH), prove(closeH)
}

func shaHex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func TestAnchorsProven(t *testing.T) {
	chain := newTestChain("test-anc", 100)
	stream := strings.Repeat("a1", 16)

	t.Run("single-key 3-entry stream via CLI with execution", func(t *testing.T) {
		key := secp256k1.GenPrivKey()
		pubAddr := address(t, key.PubKey().Address())
		entries, _ := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 7, func(memo string, seq uint64) []byte {
			return makeSignedSingleTx(t, chain.pol.ChainID, key, pubAddr, 1, memo, 7, seq, 0, signing.SignMode_SIGN_MODE_DIRECT)
		}, []anchorBuildSpec{
			{counter: 1, head: shaHex("h1"), height: 10, seq: 0},
			{counter: 2, head: shaHex("h2"), height: 15, seq: 1},
			{counter: 3, head: shaHex("h3"), height: 20, seq: 2},
		}, true)

		d := t.TempDir()
		save := func(rel string, b []byte) string {
			p := filepath.Join(d, rel)
			if err := os.WriteFile(p, b, 0600); err != nil {
				t.Fatal(err)
			}
			return rel
		}
		manifestEntries := make([]map[string]any, 0, len(entries))
		for i, item := range entries {
			pref := fmt.Sprintf("e%d-", i)
			manifestEntries = append(manifestEntries, map[string]any{
				"counter":         item.Spec.Counter,
				"head":            item.Spec.Head,
				"txhash":          item.Spec.TxHash,
				"height":          item.Spec.Height,
				"tx":              save(pref+"tx.json", item.Evidence.Tx),
				"commit":          save(pref+"commit.json", item.Evidence.Commit),
				"validators":      save(pref+"vals.json", item.Evidence.Validators),
				"block_results":   save(pref+"br.json", item.Evidence.BlockResults),
				"next_commit":     save(pref+"nc.json", item.Evidence.NextCommit),
				"next_validators": save(pref+"nv.json", item.Evidence.NextValidators),
			})
		}
		manifestRaw, err := json.Marshal(map[string]any{"entries": manifestEntries})
		if err != nil {
			t.Fatal(err)
		}
		manifestPath := filepath.Join(d, "manifest.json")
		if err := os.WriteFile(manifestPath, manifestRaw, 0600); err != nil {
			t.Fatal(err)
		}

		code, out, errOut := runCLI(t, map[string]policy{chain.pol.ChainID: chain.pol},
			"anchors", "--chain", chain.pol.ChainID, "--manifest", manifestPath,
			"--stream", stream, "--publisher", pubAddr, "--account-number", "7",
			"--require-execution",
		)
		var r anchorsReport
		if code != 0 || json.Unmarshal([]byte(out), &r) != nil {
			t.Fatalf("anchors CLI failed: exit %d stderr=%q\n%s", code, errOut, out)
		}
		if r.Schema != anchorsSchema || r.Claims.Entries.Status != statusProven || r.Claims.Continuity.Status != statusProven ||
			r.Claims.HeaderEquivocation.Status != statusProven || r.Claims.Completeness.Status != statusNotProven || len(r.Entries) != 3 {
			t.Fatalf("unexpected anchors report: %+v", r)
		}
		for i, e := range r.Entries {
			if e.CommitTime == "" || e.Sequence != strconv.Itoa(i) || e.SigningMode != signingModeSingle {
				t.Fatalf("entry %d missing commit_time/sequence/mode: %+v", i, e)
			}
		}
	})

	t.Run("2-of-2 multisig amino-json stream with start-counter and state completeness", func(t *testing.T) {
		k0, k1 := secp256k1.GenPrivKey(), secp256k1.GenPrivKey()
		mpk, _, pubAddr := makeMultisigPubKey(t, 2, []*secp256k1.PrivKey{k0, k1})
		entries, _ := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 19, func(memo string, seq uint64) []byte {
			raw, _ := makeSignedMultisigTx(t, chain.pol.ChainID, 2, []*secp256k1.PrivKey{k0, k1}, []multisigMemberSpec{
				{0, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON},
				{1, signing.SignMode_SIGN_MODE_LEGACY_AMINO_JSON},
			}, pubAddr, 1, memo, 19, seq)
			return raw
		}, []anchorBuildSpec{
			{counter: 5, head: shaHex("m5"), height: 10, seq: 10},
			{counter: 6, head: shaHex("m6"), height: 14, seq: 11},
		}, true)
		openSt, closeSt := buildAccountStateEvidence(t, chain, mpk.Address(), mpk, 19, 8, true, 10, 16, 12)
		r, ok := verifyAnchors(chain.pol, anchorsEvidence{
			Entries:      entries,
			OpeningState: openSt,
			ClosingState: closeSt,
		}, anchorsWant{
			Stream:              stream,
			Publisher:           pubAddr,
			AccountNumber:       19,
			StartCounter:        5,
			RequireExecution:    true,
			RequireCompleteness: true,
		})
		if !ok || r.Claims.Entries.Status != statusProven || r.Claims.Continuity.Status != statusProven ||
			r.Claims.Completeness.Status != statusProven || r.Claims.HeaderEquivocation.Status != statusProven {
			t.Fatalf("multisig complete anchor stream failed: ok=%v %+v", ok, r.Claims)
		}
		if r.Entries[0].SigningMode != "multisig" || r.Completeness["opening_sequence"] != "10" || r.Completeness["closing_sequence"] != "12" {
			t.Fatalf("unexpected multisig completeness report: %+v %+v", r.Entries, r.Completeness)
		}
	})

	t.Run("completeness starting from absent opening account", func(t *testing.T) {
		key := secp256k1.GenPrivKey()
		pubAddr := address(t, key.PubKey().Address())
		entries, _ := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 3, func(memo string, seq uint64) []byte {
			return makeSignedSingleTx(t, chain.pol.ChainID, key, pubAddr, 1, memo, 3, seq, 0, signing.SignMode_SIGN_MODE_DIRECT)
		}, []anchorBuildSpec{
			{counter: 1, head: shaHex("a1"), height: 6, seq: 0},
			{counter: 2, head: shaHex("a2"), height: 9, seq: 1},
		}, true)
		openSt, closeSt := buildAccountStateEvidence(t, chain, key.PubKey().Address(), key.PubKey(), 3, 4, false, 0, 12, 2)
		r, ok := verifyAnchors(chain.pol, anchorsEvidence{
			Entries:      entries,
			OpeningState: openSt,
			ClosingState: closeSt,
		}, anchorsWant{
			Stream: stream, Publisher: pubAddr, AccountNumber: 3, StartCounter: 1, RequireExecution: true, RequireCompleteness: true,
		})
		if !ok || r.Claims.Completeness.Status != statusProven || r.Completeness["opening_sequence"] != "0" || r.Completeness["closing_sequence"] != "2" {
			t.Fatalf("absent-opening completeness failed: ok=%v %+v %+v", ok, r.Claims, r.Completeness)
		}
	})
}

func TestAnchorsRefusals(t *testing.T) {
	chain := newTestChain("test-anc-bad", 100)
	stream := strings.Repeat("b2", 16)
	key := secp256k1.GenPrivKey()
	pubAddr := address(t, key.PubKey().Address())
	build := func(memo string, seq uint64) []byte {
		return makeSignedSingleTx(t, chain.pol.ChainID, key, pubAddr, 1, memo, 5, seq, 0, signing.SignMode_SIGN_MODE_DIRECT)
	}
	baseWant := anchorsWant{Stream: stream, Publisher: pubAddr, AccountNumber: 5, StartCounter: 1, RequireExecution: true}

	t.Run("stream equivocation (conflicting heads for same counter)", func(t *testing.T) {
		entries, _ := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 5, build, []anchorBuildSpec{
			{counter: 1, head: shaHex("h1"), height: 10, seq: 0},
			{counter: 2, head: shaHex("h2-fork-A"), height: 12, seq: 1},
			{counter: 2, head: shaHex("h2-fork-B"), height: 14, seq: 2},
		}, true)
		r, ok := verifyAnchors(chain.pol, anchorsEvidence{Entries: entries}, baseWant)
		if ok || r.Claims.Entries.Status != statusProven || r.Claims.Continuity.Status != statusNotProven || !strings.Contains(r.Claims.Continuity.Reason, "stream equivocation") {
			t.Fatalf("stream equivocation not refused: ok=%v %+v", ok, r.Claims)
		}
	})

	t.Run("counter gap", func(t *testing.T) {
		entries, _ := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 5, build, []anchorBuildSpec{
			{counter: 1, head: shaHex("h1"), height: 10, seq: 0},
			{counter: 3, head: shaHex("h3"), height: 12, seq: 1},
		}, true)
		r, ok := verifyAnchors(chain.pol, anchorsEvidence{Entries: entries}, baseWant)
		if ok || !strings.Contains(r.Claims.Continuity.Reason, "expected contiguous counter 2") {
			t.Fatalf("counter gap not refused: ok=%v %+v", ok, r.Claims)
		}
	})

	t.Run("decreasing height", func(t *testing.T) {
		entries, _ := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 5, build, []anchorBuildSpec{
			{counter: 1, head: shaHex("h1"), height: 15, seq: 0},
			{counter: 2, head: shaHex("h2"), height: 12, seq: 1},
		}, true)
		r, ok := verifyAnchors(chain.pol, anchorsEvidence{Entries: entries}, baseWant)
		if ok || !strings.Contains(r.Claims.Continuity.Reason, "precedes previous entry height") {
			t.Fatalf("decreasing height not refused: ok=%v %+v", ok, r.Claims)
		}
	})

	t.Run("non-advancing sequence", func(t *testing.T) {
		entries, _ := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 5, build, []anchorBuildSpec{
			{counter: 1, head: shaHex("h1"), height: 10, seq: 2},
			{counter: 2, head: shaHex("h2"), height: 12, seq: 2},
		}, true)
		r, ok := verifyAnchors(chain.pol, anchorsEvidence{Entries: entries}, baseWant)
		if ok || !strings.Contains(r.Claims.Continuity.Reason, "does not strictly advance") {
			t.Fatalf("non-advancing sequence not refused: ok=%v %+v", ok, r.Claims)
		}
	})

	t.Run("header equivocation via conflicting_commits", func(t *testing.T) {
		entries, headers := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 5, build, []anchorBuildSpec{
			{counter: 1, head: shaHex("h1"), height: 10, seq: 0},
		}, true)
		// Forge a second valid commit at height 10 signing a different AppHash (operator double-sign).
		altHeader := *headers[0]
		altHeader.AppHash = []byte(strings.Repeat("Z", 32))
		conflict := commitCheckEvidence{
			Height:     10,
			Commit:     envelope(t, chain.commit(t, &altHeader)),
			Validators: chain.validators(t, 10),
		}
		r, ok := verifyAnchors(chain.pol, anchorsEvidence{
			Entries:            entries,
			ConflictingCommits: []commitCheckEvidence{conflict},
		}, baseWant)
		if ok || r.Claims.HeaderEquivocation.Status != statusNotProven || len(r.Equivocation) != 1 || r.Equivocation[0].Height != "10" {
			t.Fatalf("header equivocation not detected: ok=%v %+v %+v", ok, r.Claims, r.Equivocation)
		}
	})

	t.Run("header equivocation across two entries at same height", func(t *testing.T) {
		// Two entries at the same height 10, each built in its own separate block header -> different DataHash -> valid equivocating headers!
		entries, _ := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 5, build, []anchorBuildSpec{
			{counter: 1, head: shaHex("h1"), height: 10, seq: 0},
			{counter: 2, head: shaHex("h2"), height: 10, seq: 1},
		}, true)
		r, ok := verifyAnchors(chain.pol, anchorsEvidence{Entries: entries}, baseWant)
		if ok || r.Claims.HeaderEquivocation.Status != statusNotProven || len(r.Equivocation) == 0 {
			t.Fatalf("cross-entry header equivocation not detected: ok=%v %+v %+v", ok, r.Claims, r.Equivocation)
		}
	})

	t.Run("incomplete sequence range (hidden omitted tx)", func(t *testing.T) {
		entries, _ := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 5, build, []anchorBuildSpec{
			{counter: 1, head: shaHex("h1"), height: 10, seq: 0},
			{counter: 2, head: shaHex("h2"), height: 14, seq: 2}, // seq 1 was omitted!
		}, true)
		openSt, closeSt := buildAccountStateEvidence(t, chain, key.PubKey().Address(), key.PubKey(), 5, 8, false, 0, 16, 3)
		r, ok := verifyAnchors(chain.pol, anchorsEvidence{
			Entries:      entries,
			OpeningState: openSt,
			ClosingState: closeSt,
		}, anchorsWant{
			Stream: stream, Publisher: pubAddr, AccountNumber: 5, StartCounter: 1, RequireExecution: true, RequireCompleteness: true,
		})
		if ok || r.Claims.Completeness.Status != statusNotProven || !strings.Contains(r.Claims.Completeness.Reason, "does not match") {
			t.Fatalf("omitted transaction not caught by completeness: ok=%v %+v", ok, r.Claims)
		}
	})

	t.Run("require-completeness without state proofs", func(t *testing.T) {
		entries, _ := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 5, build, []anchorBuildSpec{
			{counter: 1, head: shaHex("h1"), height: 10, seq: 0},
		}, true)
		w := baseWant
		w.RequireCompleteness = true
		r, ok := verifyAnchors(chain.pol, anchorsEvidence{Entries: entries}, w)
		if ok || r.Claims.Completeness.Status != statusNotProven {
			t.Fatalf("--require-completeness passed without state proofs: ok=%v %+v", ok, r.Claims)
		}
	})

	t.Run("opening and closing state height boundaries", func(t *testing.T) {
		entries, _ := makeAnchorStreamEvidence(t, chain, stream, pubAddr, 5, build, []anchorBuildSpec{
			{counter: 1, head: shaHex("h1"), height: 10, seq: 0},
		}, true)
		// opening_state at height 10 (must precede first anchor height 10)
		openBad, closeOK := buildAccountStateEvidence(t, chain, key.PubKey().Address(), key.PubKey(), 5, 10, false, 0, 12, 1)
		r, ok := verifyAnchors(chain.pol, anchorsEvidence{Entries: entries, OpeningState: openBad, ClosingState: closeOK}, anchorsWant{
			Stream: stream, Publisher: pubAddr, AccountNumber: 5, StartCounter: 1, RequireExecution: true, RequireCompleteness: true,
		})
		if ok || !strings.Contains(r.Claims.Completeness.Reason, "must precede the first anchor height") {
			t.Fatalf("opening_state >= first anchor height accepted: ok=%v %+v", ok, r.Claims)
		}
		// closing_state at height 9 (must be >= last anchor height 10)
		openOK, closeBad := buildAccountStateEvidence(t, chain, key.PubKey().Address(), key.PubKey(), 5, 8, false, 0, 9, 1)
		r, ok = verifyAnchors(chain.pol, anchorsEvidence{Entries: entries, OpeningState: openOK, ClosingState: closeBad}, anchorsWant{
			Stream: stream, Publisher: pubAddr, AccountNumber: 5, StartCounter: 1, RequireExecution: true, RequireCompleteness: true,
		})
		if ok || !strings.Contains(r.Claims.Completeness.Reason, "at or after the last anchor height") {
			t.Fatalf("closing_state < last anchor height accepted: ok=%v %+v", ok, r.Claims)
		}
	})

	t.Run("manifest path traversal and schema refusals", func(t *testing.T) {
		for name, raw := range map[string]string{
			"unknown top field":  `{"entries":[],"extra":1}`,
			"empty entries":      `{"entries":[]}`,
			"path traversal":     `{"entries":[{"counter":1,"head":"` + shaHex("a") + `","txhash":"` + shaHex("b") + `","height":1,"tx":"../escape.json","commit":"c.json","validators":"v.json"}]}`,
			"absolute path":      `{"entries":[{"counter":1,"head":"` + shaHex("a") + `","txhash":"` + shaHex("b") + `","height":1,"tx":"/etc/passwd","commit":"c.json","validators":"v.json"}]}`,
			"counter zero":       `{"entries":[{"counter":0,"head":"` + shaHex("a") + `","txhash":"` + shaHex("b") + `","height":1,"tx":"t.json","commit":"c.json","validators":"v.json"}]}`,
			"invalid head hex":   `{"entries":[{"counter":1,"head":"not-hex","txhash":"` + shaHex("b") + `","height":1,"tx":"t.json","commit":"c.json","validators":"v.json"}]}`,
			"partial exec paths": `{"entries":[{"counter":1,"head":"` + shaHex("a") + `","txhash":"` + shaHex("b") + `","height":1,"tx":"t.json","commit":"c.json","validators":"v.json","block_results":"br.json"}]}`,
		} {
			if _, err := parseAnchorManifest([]byte(raw)); err == nil {
				t.Fatalf("invalid manifest %q accepted", name)
			}
		}
	})

	t.Run("anchors CLI usage errors", func(t *testing.T) {
		base := []string{"anchors", "--chain", chain.pol.ChainID, "--manifest", "m.json", "--stream", stream, "--publisher", pubAddr, "--account-number", "5"}
		for name, args := range map[string][]string{
			"missing stream":     cut(base, "--stream"),
			"uppercase stream":   replace(base, "--stream", strings.ToUpper(stream)),
			"short stream":       replace(base, "--stream", "abcd"),
			"start counter zero": append(append([]string{}, base...), "--start-counter", "0"),
			"missing manifest":   cut(base, "--manifest"),
			"missing publisher":  cut(base, "--publisher"),
		} {
			if code, out, errText := runCLI(t, map[string]policy{chain.pol.ChainID: chain.pol}, args...); code != 2 || out != "" || !strings.Contains(errText, "usage:") {
				t.Fatalf("%s: exit %d stdout=%q stderr=%q", name, code, out, errText)
			}
		}
	})
}
