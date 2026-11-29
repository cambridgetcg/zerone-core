package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	anchorsSchema     = "zerone.ledger-proof/anchors/v1"
	maxAnchorEntries  = 1024
	maxConflictChecks = 256
)

type anchorEntrySpec struct {
	Counter        uint64
	Head           string
	TxHash         string
	Height         int64
	Tx             string
	Commit         string
	Validators     string
	BlockResults   string
	NextCommit     string
	NextValidators string
}

type commitCheckSpec struct {
	Height     int64
	Commit     string
	Validators string
}

type stateCheckSpec struct {
	Height         int64
	Query          string
	NextCommit     string
	NextValidators string
}

type anchorManifest struct {
	Entries            []anchorEntrySpec
	ConflictingCommits []commitCheckSpec
	OpeningState       *stateCheckSpec
	ClosingState       *stateCheckSpec
}

type anchorsWant struct {
	Stream              string
	Publisher           string
	AccountNumber       uint64
	StartCounter        uint64
	RequireExecution    bool
	RequireCompleteness bool
}

type anchorEntryEvidence struct {
	Spec     anchorEntrySpec
	Evidence transferEvidence
}

type commitCheckEvidence struct {
	Height     int64
	Commit     []byte
	Validators []byte
}

type stateCheckEvidence struct {
	Height   int64
	Evidence stateEvidence
}

type anchorsEvidence struct {
	ManifestRaw        []byte
	Entries            []anchorEntryEvidence
	ConflictingCommits []commitCheckEvidence
	OpeningState       *stateCheckEvidence
	ClosingState       *stateCheckEvidence
}

type anchorEntryReport struct {
	Counter     string         `json:"counter"`
	Head        string         `json:"head"`
	TxHash      string         `json:"txhash"`
	Height      string         `json:"height"`
	SigningMode string         `json:"signing_mode,omitempty"`
	Sequence    string         `json:"sequence,omitempty"`
	HeaderTime  string         `json:"header_time,omitempty"`
	CommitTime  string         `json:"commit_time,omitempty"`
	BlockHash   string         `json:"block_hash,omitempty"`
	Claims      transferClaims `json:"claims"`
}

type equivocationFinding struct {
	Height     string `json:"height"`
	BlockHashA string `json:"block_hash_a"`
	BlockHashB string `json:"block_hash_b"`
}

type anchorsClaims struct {
	Entries            claim `json:"entries"`
	Continuity         claim `json:"continuity"`
	HeaderEquivocation claim `json:"header_equivocation"`
	Completeness       claim `json:"completeness"`
}

type anchorsReport struct {
	Schema       string                `json:"schema"`
	ChainID      string                `json:"chain_id"`
	Stream       string                `json:"stream"`
	Publisher    string                `json:"publisher"`
	AttestedBy   attestation           `json:"attested_by"`
	Claims       anchorsClaims         `json:"claims"`
	Expected     map[string]any        `json:"expected"`
	Entries      []anchorEntryReport   `json:"entries"`
	Equivocation []equivocationFinding `json:"equivocations,omitempty"`
	Completeness map[string]any        `json:"completeness,omitempty"`
	InputSHA256  map[string]string     `json:"input_sha256"`
}

func runAnchors(args []string, policies map[string]policy) (any, bool, error) {
	var requireExecution, requireCompleteness, allowOverride boolFlag
	names := []string{"chain", "policy", "manifest", "stream", "publisher", "account-number", "start-counter"}
	v, err := parseFlags("anchors", args, names, map[string]*boolFlag{
		"require-execution":     &requireExecution,
		"require-completeness":  &requireCompleteness,
		"allow-policy-override": &allowOverride,
	})
	if err != nil {
		return nil, false, err
	}
	if err := requireFlags(v, "chain", "manifest", "stream", "publisher", "account-number"); err != nil {
		return nil, false, err
	}
	if v["policy"].given && v["policy"].value == "" {
		return nil, false, usageError("--policy needs a file path")
	}
	p, policyRaw, err := resolvePolicy(policies, v["chain"].value, v["policy"].value, allowOverride.value)
	if err != nil {
		return nil, false, err
	}
	w := anchorsWant{
		Stream:              v["stream"].value,
		Publisher:           v["publisher"].value,
		StartCounter:        1,
		RequireExecution:    requireExecution.value,
		RequireCompleteness: requireCompleteness.value,
	}
	if !streamPattern.MatchString(w.Stream) {
		return nil, false, usageError("--stream requires 32 lowercase hex characters")
	}
	if _, err := parseAddress(w.Publisher, 20); err != nil {
		return nil, false, usagef("--publisher: %v", err)
	}
	if w.AccountNumber, err = canonicalUint(v["account-number"].value, "account-number"); err != nil {
		return nil, false, err
	}
	if v["start-counter"].given {
		sc, err := canonicalUint(v["start-counter"].value, "start-counter")
		if err != nil || sc == 0 {
			return nil, false, usageError("--start-counter requires a positive canonical decimal")
		}
		w.StartCounter = sc
	}
	manifestPath := v["manifest"].value
	manifestRaw, err := readInput(manifestPath)
	if err != nil {
		return nil, false, fmt.Errorf("--manifest: %w", err)
	}
	manifest, err := parseAnchorManifest(manifestRaw)
	if err != nil {
		return nil, false, err
	}
	baseDir := filepath.Dir(manifestPath)
	ev, err := loadAnchorsEvidence(baseDir, manifestRaw, manifest)
	if err != nil {
		return nil, false, err
	}
	r, ok := verifyAnchors(p, ev, w)
	if len(policyRaw) != 0 {
		r.InputSHA256["policy"] = digest(policyRaw)
	}
	return r, ok, nil
}

func validateManifestRelPath(rel string) (string, error) {
	if rel == "" || filepath.IsAbs(rel) || strings.ContainsRune(rel, '\x00') {
		return "", fmt.Errorf("manifest path %q must be a relative path", rel)
	}
	cleaned := filepath.Clean(rel)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("manifest path %q escapes manifest directory", rel)
	}
	return cleaned, nil
}

func resolveManifestPath(baseDir, rel string) (string, error) {
	cleaned, err := validateManifestRelPath(rel)
	if err != nil {
		return "", err
	}
	return filepath.Join(baseDir, cleaned), nil
}

func parseJSONUint(raw json.RawMessage, label string) (uint64, error) {
	if len(raw) == 0 {
		return 0, fmt.Errorf("missing %q", label)
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return canonicalUint(s, label)
	}
	var n json.Number
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber()
	if err := dec.Decode(&n); err != nil {
		return 0, fmt.Errorf("invalid %q", label)
	}
	return canonicalUint(n.String(), label)
}

func parseAnchorManifest(raw []byte) (anchorManifest, error) {
	if err := strictJSON(raw); err != nil {
		return anchorManifest{}, fmt.Errorf("manifest: %w", err)
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return anchorManifest{}, fmt.Errorf("manifest: %w", err)
	}
	for k := range top {
		switch k {
		case "entries", "conflicting_commits", "opening_state", "closing_state":
		default:
			return anchorManifest{}, fmt.Errorf("manifest: unexpected member %q", k)
		}
	}
	entriesRaw, ok := top["entries"]
	if !ok {
		return anchorManifest{}, errors.New(`manifest: missing "entries"`)
	}
	var rawEntries []json.RawMessage
	if err := json.Unmarshal(entriesRaw, &rawEntries); err != nil || len(rawEntries) == 0 || len(rawEntries) > maxAnchorEntries {
		return anchorManifest{}, fmt.Errorf(`manifest: "entries" must be an array of 1 to %d items`, maxAnchorEntries)
	}
	readStr := func(m map[string]json.RawMessage, key string, required bool) (string, error) {
		v, ok := m[key]
		if !ok {
			if required {
				return "", fmt.Errorf("missing %q", key)
			}
			return "", nil
		}
		var s string
		if err := json.Unmarshal(v, &s); err != nil || (required && s == "") {
			return "", fmt.Errorf("invalid %q", key)
		}
		return s, nil
	}
	readPath := func(m map[string]json.RawMessage, key string, required bool) (string, error) {
		s, err := readStr(m, key, required)
		if err != nil || s == "" {
			return s, err
		}
		if _, err := validateManifestRelPath(s); err != nil {
			return "", fmt.Errorf("%q: %w", key, err)
		}
		return s, nil
	}
	out := anchorManifest{Entries: make([]anchorEntrySpec, 0, len(rawEntries))}
	for i, item := range rawEntries {
		var m map[string]json.RawMessage
		if err := json.Unmarshal(item, &m); err != nil {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: %w", i, err)
		}
		for k := range m {
			switch k {
			case "counter", "head", "txhash", "height", "tx", "commit", "validators", "block_results", "next_commit", "next_validators":
			default:
				return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: unexpected member %q", i, k)
			}
		}
		ctr, err := parseJSONUint(m["counter"], "counter")
		if err != nil || ctr == 0 {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: invalid counter", i)
		}
		hVal, err := parseJSONUint(m["height"], "height")
		if err != nil || hVal == 0 || hVal >= uint64(^uint64(0)>>1) {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: invalid height", i)
		}
		head, err := readStr(m, "head", true)
		if err != nil || !digestPattern.MatchString(head) {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: head must be 64 lowercase hex characters", i)
		}
		txhash, err := readStr(m, "txhash", true)
		if err != nil || !hashPattern.MatchString(txhash) {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: txhash must be 64 hex characters", i)
		}
		txPath, err := readPath(m, "tx", true)
		if err != nil {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: %w", i, err)
		}
		commitPath, err := readPath(m, "commit", true)
		if err != nil {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: %w", i, err)
		}
		valPath, err := readPath(m, "validators", true)
		if err != nil {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: %w", i, err)
		}
		brPath, err := readPath(m, "block_results", false)
		if err != nil {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: %w", i, err)
		}
		ncPath, err := readPath(m, "next_commit", false)
		if err != nil {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: %w", i, err)
		}
		nvPath, err := readPath(m, "next_validators", false)
		if err != nil {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: %w", i, err)
		}
		execCount := 0
		for _, p := range []string{brPath, ncPath, nvPath} {
			if p != "" {
				execCount++
			}
		}
		if execCount != 0 && execCount != 3 {
			return anchorManifest{}, fmt.Errorf("manifest: entries[%d]: block_results, next_commit and next_validators go together", i)
		}
		out.Entries = append(out.Entries, anchorEntrySpec{
			Counter: ctr, Head: head, TxHash: txhash, Height: int64(hVal),
			Tx: txPath, Commit: commitPath, Validators: valPath,
			BlockResults: brPath, NextCommit: ncPath, NextValidators: nvPath,
		})
	}
	if rawConf, ok := top["conflicting_commits"]; ok {
		var list []json.RawMessage
		if err := json.Unmarshal(rawConf, &list); err != nil || len(list) > maxConflictChecks {
			return anchorManifest{}, fmt.Errorf(`manifest: "conflicting_commits" must be an array of at most %d items`, maxConflictChecks)
		}
		for i, item := range list {
			var m map[string]json.RawMessage
			if err := json.Unmarshal(item, &m); err != nil {
				return anchorManifest{}, fmt.Errorf("manifest: conflicting_commits[%d]: %w", i, err)
			}
			for k := range m {
				switch k {
				case "height", "commit", "validators":
				default:
					return anchorManifest{}, fmt.Errorf("manifest: conflicting_commits[%d]: unexpected member %q", i, k)
				}
			}
			hVal, err := parseJSONUint(m["height"], "height")
			if err != nil || hVal == 0 || hVal >= uint64(^uint64(0)>>1) {
				return anchorManifest{}, fmt.Errorf("manifest: conflicting_commits[%d]: invalid height", i)
			}
			cp, err := readPath(m, "commit", true)
			if err != nil {
				return anchorManifest{}, fmt.Errorf("manifest: conflicting_commits[%d]: %w", i, err)
			}
			vp, err := readPath(m, "validators", true)
			if err != nil {
				return anchorManifest{}, fmt.Errorf("manifest: conflicting_commits[%d]: %w", i, err)
			}
			out.ConflictingCommits = append(out.ConflictingCommits, commitCheckSpec{Height: int64(hVal), Commit: cp, Validators: vp})
		}
	}
	parseStateSpec := func(key string) (*stateCheckSpec, error) {
		v, ok := top[key]
		if !ok {
			return nil, nil
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(v, &m); err != nil {
			return nil, fmt.Errorf("manifest: %s: %w", key, err)
		}
		for k := range m {
			switch k {
			case "height", "query", "next_commit", "next_validators":
			default:
				return nil, fmt.Errorf("manifest: %s: unexpected member %q", key, k)
			}
		}
		hVal, err := parseJSONUint(m["height"], "height")
		if err != nil || hVal == 0 || hVal >= uint64(^uint64(0)>>1) {
			return nil, fmt.Errorf("manifest: %s: invalid height", key)
		}
		qp, err := readPath(m, "query", true)
		if err != nil {
			return nil, fmt.Errorf("manifest: %s: %w", key, err)
		}
		nc, err := readPath(m, "next_commit", true)
		if err != nil {
			return nil, fmt.Errorf("manifest: %s: %w", key, err)
		}
		nv, err := readPath(m, "next_validators", true)
		if err != nil {
			return nil, fmt.Errorf("manifest: %s: %w", key, err)
		}
		return &stateCheckSpec{Height: int64(hVal), Query: qp, NextCommit: nc, NextValidators: nv}, nil
	}
	var err error
	if out.OpeningState, err = parseStateSpec("opening_state"); err != nil {
		return anchorManifest{}, err
	}
	if out.ClosingState, err = parseStateSpec("closing_state"); err != nil {
		return anchorManifest{}, err
	}
	if (out.OpeningState == nil) != (out.ClosingState == nil) {
		return anchorManifest{}, errors.New("manifest: opening_state and closing_state must be supplied together")
	}
	return out, nil
}

func loadAnchorsEvidence(baseDir string, manifestRaw []byte, m anchorManifest) (anchorsEvidence, error) {
	readRel := func(rel string) ([]byte, error) {
		p, err := resolveManifestPath(baseDir, rel)
		if err != nil {
			return nil, err
		}
		return readInput(p)
	}
	ev := anchorsEvidence{ManifestRaw: manifestRaw}
	for i, s := range m.Entries {
		txB, err := readRel(s.Tx)
		if err != nil {
			return anchorsEvidence{}, fmt.Errorf("entries[%d].tx: %w", i, err)
		}
		cB, err := readRel(s.Commit)
		if err != nil {
			return anchorsEvidence{}, fmt.Errorf("entries[%d].commit: %w", i, err)
		}
		vB, err := readRel(s.Validators)
		if err != nil {
			return anchorsEvidence{}, fmt.Errorf("entries[%d].validators: %w", i, err)
		}
		te := transferEvidence{Tx: txB, Commit: cB, Validators: vB}
		if s.BlockResults != "" {
			if te.BlockResults, err = readRel(s.BlockResults); err != nil {
				return anchorsEvidence{}, fmt.Errorf("entries[%d].block_results: %w", i, err)
			}
			if te.NextCommit, err = readRel(s.NextCommit); err != nil {
				return anchorsEvidence{}, fmt.Errorf("entries[%d].next_commit: %w", i, err)
			}
			if te.NextValidators, err = readRel(s.NextValidators); err != nil {
				return anchorsEvidence{}, fmt.Errorf("entries[%d].next_validators: %w", i, err)
			}
		}
		ev.Entries = append(ev.Entries, anchorEntryEvidence{Spec: s, Evidence: te})
	}
	for i, c := range m.ConflictingCommits {
		cb, err := readRel(c.Commit)
		if err != nil {
			return anchorsEvidence{}, fmt.Errorf("conflicting_commits[%d].commit: %w", i, err)
		}
		vb, err := readRel(c.Validators)
		if err != nil {
			return anchorsEvidence{}, fmt.Errorf("conflicting_commits[%d].validators: %w", i, err)
		}
		ev.ConflictingCommits = append(ev.ConflictingCommits, commitCheckEvidence{Height: c.Height, Commit: cb, Validators: vb})
	}
	loadState := func(label string, s *stateCheckSpec) (*stateCheckEvidence, error) {
		if s == nil {
			return nil, nil
		}
		q, err := readRel(s.Query)
		if err != nil {
			return nil, fmt.Errorf("%s.query: %w", label, err)
		}
		nc, err := readRel(s.NextCommit)
		if err != nil {
			return nil, fmt.Errorf("%s.next_commit: %w", label, err)
		}
		nv, err := readRel(s.NextValidators)
		if err != nil {
			return nil, fmt.Errorf("%s.next_validators: %w", label, err)
		}
		return &stateCheckEvidence{Height: s.Height, Evidence: stateEvidence{Query: q, NextCommit: nc, NextValidators: nv}}, nil
	}
	var err error
	if ev.OpeningState, err = loadState("opening_state", m.OpeningState); err != nil {
		return anchorsEvidence{}, err
	}
	if ev.ClosingState, err = loadState("closing_state", m.ClosingState); err != nil {
		return anchorsEvidence{}, err
	}
	return ev, nil
}

func verifyAnchors(p policy, ev anchorsEvidence, w anchorsWant) (anchorsReport, bool) {
	r := anchorsReport{
		Schema:     anchorsSchema,
		ChainID:    p.ChainID,
		Stream:     w.Stream,
		Publisher:  w.Publisher,
		AttestedBy: p.attestation(),
		Expected: map[string]any{
			"stream":               w.Stream,
			"publisher":            w.Publisher,
			"account_number":       strconv.FormatUint(w.AccountNumber, 10),
			"start_counter":        strconv.FormatUint(w.StartCounter, 10),
			"require_execution":    w.RequireExecution,
			"require_completeness": w.RequireCompleteness,
		},
		Entries:     make([]anchorEntryReport, 0, len(ev.Entries)),
		InputSHA256: map[string]string{},
	}
	if len(ev.ManifestRaw) != 0 {
		r.InputSHA256["manifest"] = digest(ev.ManifestRaw)
	}
	if len(ev.Entries) == 0 {
		reason := "no anchor entries supplied"
		r.Claims = anchorsClaims{
			Entries:            notProven(reason),
			Continuity:         notProven(reason),
			HeaderEquivocation: notProven(reason),
			Completeness:       notProven(reason),
		}
		return r, false
	}

	seenBlockHash := map[int64]string{}
	recordHeader := func(height int64, blockHash string) {
		if blockHash == "" {
			return
		}
		if prev, exists := seenBlockHash[height]; exists && prev != blockHash {
			r.Equivocation = append(r.Equivocation, equivocationFinding{
				Height:     strconv.FormatInt(height, 10),
				BlockHashA: prev,
				BlockHashB: blockHash,
			})
			return
		}
		seenBlockHash[height] = blockHash
	}

	allEntriesOK := true
	var firstEntryErr string
	sequences := make([]uint64, len(ev.Entries))
	hasSeq := make([]bool, len(ev.Entries))

	for i, item := range ev.Entries {
		memo := fmt.Sprintf("zr1:anc:%s:%d:%s", w.Stream, item.Spec.Counter, item.Spec.Head)
		tw := transferWant{
			TxHash:           item.Spec.TxHash,
			Height:           item.Spec.Height,
			Sender:           w.Publisher,
			Recipient:        w.Publisher,
			Amount:           "1",
			AccountNumber:    w.AccountNumber,
			Memo:             &memo,
			RequireExecution: w.RequireExecution,
		}
		tr, ok := verifyTransfer(p, item.Evidence, tw)
		er := anchorEntryReport{
			Counter: strconv.FormatUint(item.Spec.Counter, 10),
			Head:    item.Spec.Head,
			TxHash:  strings.ToUpper(item.Spec.TxHash),
			Height:  strconv.FormatInt(item.Spec.Height, 10),
			Claims:  tr.Claims,
		}
		if tr.Transaction != nil {
			if sm, ok := tr.Transaction["signing_mode"].(string); ok {
				er.SigningMode = sm
			}
			if sq, ok := tr.Transaction["sequence"].(string); ok {
				er.Sequence = sq
				if u, err := strconv.ParseUint(sq, 10, 64); err == nil {
					sequences[i] = u
					hasSeq[i] = true
				}
			}
		}
		if tr.Block != nil {
			if ht, ok := tr.Block["time"].(string); ok {
				er.HeaderTime = ht
			}
			if hh, ok := tr.Block["header_hash"].(string); ok {
				er.BlockHash = hh
				recordHeader(item.Spec.Height, hh)
			}
		}
		if tr.Execution != nil {
			if ct, ok := tr.Execution["commit_time"].(string); ok {
				er.CommitTime = ct
			}
			if nh, ok := tr.Execution["next_header_hash"].(string); ok {
				recordHeader(item.Spec.Height+1, nh)
			}
		}
		if !ok {
			allEntriesOK = false
			if firstEntryErr == "" {
				firstEntryErr = fmt.Sprintf("entry %d (counter %d) failed verification", i, item.Spec.Counter)
			}
		}
		r.Entries = append(r.Entries, er)
	}
	if allEntriesOK {
		r.Claims.Entries = proven()
	} else {
		r.Claims.Entries = notProven(firstEntryErr)
	}

	// Continuity & stream equivocation check.
	contReason := ""
	seenHeadByCounter := map[uint64]string{}
	for _, item := range ev.Entries {
		if prevHead, dup := seenHeadByCounter[item.Spec.Counter]; dup {
			if prevHead != item.Spec.Head {
				contReason = fmt.Sprintf("stream equivocation: conflicting heads for counter %d (%s vs %s)", item.Spec.Counter, prevHead, item.Spec.Head)
			} else {
				contReason = fmt.Sprintf("duplicate anchor counter %d", item.Spec.Counter)
			}
			break
		}
		seenHeadByCounter[item.Spec.Counter] = item.Spec.Head
	}
	if contReason == "" {
		for i, item := range ev.Entries {
			wantCounter := w.StartCounter + uint64(i)
			if item.Spec.Counter != wantCounter {
				contReason = fmt.Sprintf("entry %d has counter %d, expected contiguous counter %d", i, item.Spec.Counter, wantCounter)
				break
			}
			if i > 0 && item.Spec.Height < ev.Entries[i-1].Spec.Height {
				contReason = fmt.Sprintf("entry %d height %d precedes previous entry height %d", i, item.Spec.Height, ev.Entries[i-1].Spec.Height)
				break
			}
			if !hasSeq[i] {
				contReason = fmt.Sprintf("entry %d account sequence is not proven", i)
				break
			}
			if i > 0 && sequences[i] <= sequences[i-1] {
				contReason = fmt.Sprintf("entry %d sequence %d does not strictly advance past %d", i, sequences[i], sequences[i-1])
				break
			}
		}
	}
	if contReason == "" && allEntriesOK {
		r.Claims.Continuity = proven()
	} else if contReason != "" {
		r.Claims.Continuity = notProven(contReason)
	} else {
		r.Claims.Continuity = notProven("cannot prove continuity while an entry failed verification")
	}

	// Additional conflicting commit checks (header equivocation detection).
	var conflictErr string
	for i, cc := range ev.ConflictingCommits {
		sh, err := trustedHeader(p, cc.Commit, cc.Validators, cc.Height)
		if err != nil {
			if conflictErr == "" {
				conflictErr = fmt.Sprintf("conflicting_commits[%d] at height %d failed header verification: %v", i, cc.Height, err)
			}
			continue
		}
		recordHeader(cc.Height, upperHex(sh.Hash()))
	}

	// Optional opening/closing state proofs for anchor-stream completeness.
	stateRequested := ev.OpeningState != nil || ev.ClosingState != nil || w.RequireCompleteness
	if !stateRequested {
		r.Claims.Completeness = notProven("opening_state and closing_state were not supplied")
	} else if ev.OpeningState == nil || ev.ClosingState == nil {
		r.Claims.Completeness = notProven("opening_state and closing_state must both be supplied to prove completeness")
	} else {
		openR, openOK := verifyState(p, ev.OpeningState.Evidence, stateWant{Height: ev.OpeningState.Height, Kind: "account", Address: w.Publisher})
		closeR, closeOK := verifyState(p, ev.ClosingState.Evidence, stateWant{Height: ev.ClosingState.Height, Kind: "account", Address: w.Publisher})
		if openR.Header != nil {
			if hh, ok := openR.Header["header_hash"].(string); ok {
				recordHeader(ev.OpeningState.Height+1, hh)
			}
		}
		if closeR.Header != nil {
			if hh, ok := closeR.Header["header_hash"].(string); ok {
				recordHeader(ev.ClosingState.Height+1, hh)
			}
		}
		switch {
		case !openOK:
			r.Claims.Completeness = notProven("opening_state account proof failed")
		case !closeOK:
			r.Claims.Completeness = notProven("closing_state account proof failed")
		case !allEntriesOK || r.Claims.Continuity.Status != statusProven:
			r.Claims.Completeness = notProven("entries and continuity must be proven before completeness")
		case ev.OpeningState.Height >= ev.Entries[0].Spec.Height:
			r.Claims.Completeness = notProven("opening_state height must precede the first anchor height")
		case ev.ClosingState.Height < ev.Entries[len(ev.Entries)-1].Spec.Height:
			r.Claims.Completeness = notProven("closing_state height must be at or after the last anchor height")
		default:
			openSeq, closeSeq, err := extractStateSequences(openR, closeR, w.AccountNumber)
			if err != nil {
				r.Claims.Completeness = notProven(err.Error())
			} else {
				delta := closeSeq - openSeq
				wantCount := uint64(len(ev.Entries))
				seqExact := delta == wantCount
				for i := range ev.Entries {
					if sequences[i] != openSeq+uint64(i) {
						seqExact = false
						break
					}
				}
				r.Completeness = map[string]any{
					"opening_height":   strconv.FormatInt(ev.OpeningState.Height, 10),
					"closing_height":   strconv.FormatInt(ev.ClosingState.Height, 10),
					"opening_sequence": strconv.FormatUint(openSeq, 10),
					"closing_sequence": strconv.FormatUint(closeSeq, 10),
					"sequence_delta":   strconv.FormatUint(delta, 10),
					"verified_anchors": wantCount,
				}
				if openR.Header != nil {
					if t, ok := openR.Header["time"].(string); ok {
						r.Completeness["opening_commit_time"] = t
					}
				}
				if closeR.Header != nil {
					if t, ok := closeR.Header["time"].(string); ok {
						r.Completeness["closing_commit_time"] = t
					}
				}
				if !seqExact {
					r.Claims.Completeness = notProven(fmt.Sprintf("account sequence advanced by %d (%d to %d) across range, which does not match %d contiguous anchor sequences starting at %d", delta, openSeq, closeSeq, wantCount, openSeq))
				} else {
					r.Claims.Completeness = proven()
				}
			}
		}
	}

	switch {
	case len(r.Equivocation) > 0:
		f := r.Equivocation[0]
		r.Claims.HeaderEquivocation = notProven(fmt.Sprintf("equivocation detected at height %s: two valid commits sign different block hashes (%s vs %s)", f.Height, f.BlockHashA, f.BlockHashB))
	case conflictErr != "":
		r.Claims.HeaderEquivocation = notProven(conflictErr)
	case !allEntriesOK:
		r.Claims.HeaderEquivocation = notProven("cannot confirm absence of equivocation while an entry failed header verification")
	default:
		r.Claims.HeaderEquivocation = proven()
	}

	ok := r.Claims.Entries.Status == statusProven &&
		r.Claims.Continuity.Status == statusProven &&
		r.Claims.HeaderEquivocation.Status == statusProven &&
		(!stateRequested || r.Claims.Completeness.Status == statusProven)
	return r, ok
}

func extractStateSequences(openR, closeR stateReport, wantAccountNumber uint64) (uint64, uint64, error) {
	var openSeq uint64
	if openR.Account["exists"] == true {
		if an, _ := openR.Account["account_number"].(string); an != strconv.FormatUint(wantAccountNumber, 10) {
			return 0, 0, fmt.Errorf("opening_state account_number is %q, not %d", an, wantAccountNumber)
		}
		sq, _ := openR.Account["sequence"].(string)
		u, err := strconv.ParseUint(sq, 10, 64)
		if err != nil {
			return 0, 0, errors.New("opening_state has invalid sequence")
		}
		openSeq = u
	}
	if closeR.Account["exists"] != true {
		return 0, 0, errors.New("closing_state shows publisher account absent")
	}
	if an, _ := closeR.Account["account_number"].(string); an != strconv.FormatUint(wantAccountNumber, 10) {
		return 0, 0, fmt.Errorf("closing_state account_number is %q, not %d", an, wantAccountNumber)
	}
	csq, _ := closeR.Account["sequence"].(string)
	closeSeq, err := strconv.ParseUint(csq, 10, 64)
	if err != nil {
		return 0, 0, errors.New("closing_state has invalid sequence")
	}
	if closeSeq < openSeq {
		return 0, 0, fmt.Errorf("closing_state sequence %d is below opening_state sequence %d", closeSeq, openSeq)
	}
	return openSeq, closeSeq, nil
}
