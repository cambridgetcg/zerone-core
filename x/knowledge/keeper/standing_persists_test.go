package keeper_test

import (
	"fmt"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/zerone-chain/zerone/internal/activation"
	"github.com/zerone-chain/zerone/x/knowledge/keeper"
	"github.com/zerone-chain/zerone/x/knowledge/types"
)

// knowledge-standing-persists-v1, through real handlers, panels, begin blocks
// and genesis. Each rule is run with the marker on and off; the off arm of
// the whole scenario is pinned byte for byte by TestStandingPersists_OffGolden.

const (
	spVerified  = types.FactStatus_FACT_STATUS_VERIFIED
	spActive    = types.FactStatus_FACT_STATUS_ACTIVE
	spAtRisk    = types.FactStatus_FACT_STATUS_AT_RISK
	spExpired   = types.FactStatus_FACT_STATUS_EXPIRED
	spPruned    = types.FactStatus_FACT_STATUS_PRUNED
	spChallenge = types.FactStatus_FACT_STATUS_CHALLENGED
	spContested = types.FactStatus_FACT_STATUS_CONTESTED
	spDisproven = types.FactStatus_FACT_STATUS_DISPROVEN
	spProvision = types.FactStatus_FACT_STATUS_PROVISIONAL
	spNone      = types.FactStatus_FACT_STATUS_UNSPECIFIED
)

var spSelections = []struct {
	name string
	on   bool
}{{"marker on", true}, {"marker off", false}}

// spEnableInPlace turns the marker on as a later carrier would, in one cache:
// EnableStandingPersists, which restores what had faded, and reports it.
func (f *v11Fixture) spEnableInPlace(t *testing.T) keeper.StandingRestoration {
	t.Helper()
	cache, write := f.ctx.CacheContext()
	restoration, err := f.k.EnableStandingPersistsReporting(cache)
	require.NoError(t, err)
	write()
	return restoration
}

// spPanel seats one reviewer per vote, reveals and aggregates.
func (f *v11Fixture) spPanel(t *testing.T, claimID string, votes ...string) *types.VerificationRound {
	t.Helper()
	round := f.roundOf(t, claimID)
	reviewers := []string{v11Addr("sp-reviewer-1"), v11Addr("sp-reviewer-2"), v11Addr("sp-reviewer-3")}
	attestation := &types.ReviewAttestation{Reason: "Synthetic standing review of the stated record only."}
	for i, vote := range votes {
		f.bank.balances[reviewers[i]] = sdk.NewCoins(sdk.NewInt64Coin("uzrn", 100_000_000))
		hash, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, reviewers[i], vote, v11Confidence, []byte(fmt.Sprintf("sp-review-salt-%02d", i)), attestation)
		require.NoError(t, err)
		_, err = f.server.SubmitCommitment(f.ctx, &types.MsgSubmitCommitment{Verifier: reviewers[i], RoundId: round.Id, CommitHash: hash})
		require.NoError(t, err)
	}
	f.advanceTo(t, round.CommitDeadline)
	f.beginBlock(t)
	for i, vote := range votes {
		_, err := f.server.SubmitReveal(f.ctx, &types.MsgSubmitReveal{
			Verifier: reviewers[i], RoundId: round.Id, Vote: vote, Confidence: v11Confidence,
			Salt: []byte(fmt.Sprintf("sp-review-salt-%02d", i)), Attestation: attestation,
		})
		require.NoError(t, err)
	}
	f.advanceTo(t, round.CommitDeadline+1)
	f.beginBlock(t)
	done := f.roundOf(t, claimID)
	require.Equal(t, types.VerificationPhase_VERIFICATION_PHASE_COMPLETE, done.Phase)
	return done
}

// spEndings are the ways a challenge ends. refuted is true only for accept.
var spEndings = []struct {
	name    string
	refuted bool
	cause   string
	end     func(*testing.T, *v11Fixture, string)
}{
	{"accepted", true, "challenge_disproven", func(t *testing.T, f *v11Fixture, c string) {
		require.Equal(t, types.Verdict_VERDICT_ACCEPT, f.spPanel(t, c, "accept", "accept", "accept").Verdict)
	}},
	{"rejected", false, "challenge_survived", func(t *testing.T, f *v11Fixture, c string) {
		require.Equal(t, types.Verdict_VERDICT_REJECT, f.spPanel(t, c, "reject", "reject", "reject").Verdict)
	}},
	{"inconclusive", false, "challenge_inconclusive", func(t *testing.T, f *v11Fixture, c string) {
		require.Equal(t, types.Verdict_VERDICT_INCONCLUSIVE, f.spPanel(t, c, "accept", "reject", "malformed").Verdict)
	}},
	{"malformed", false, "challenge_inconclusive", func(t *testing.T, f *v11Fixture, c string) {
		require.Equal(t, types.Verdict_VERDICT_MALFORMED, f.spPanel(t, c, "malformed", "malformed", "malformed").Verdict)
	}},
	{"starved", false, "challenge_inconclusive", func(t *testing.T, f *v11Fixture, c string) { f.starve(t, c) }},
}

// spRefutation is the record the panel that disproved the counter-fact
// accepted.
func spRefutation(t *testing.T, f *v11Fixture, r standingRecords) string {
	t.Helper()
	return keeper.GenerateFactID(r.disproval, f.roundOf(t, r.disproval).VerdictBlock)
}

// ─── The marker ──────────────────────────────────────────────────────────────

func TestStandingPersists_MarkerReadsAreExact(t *testing.T) {
	require.Equal(t, []byte{0x9A}, types.StandingPersistsEnabledKey)
	f := setupStandingTest(t, false)
	kv := f.ctx.KVStore(f.key)
	key := types.StandingPersistsEnabledKey
	require.Nil(t, kv.Get(key))
	on, err := f.k.StandingPersistsEnabled(f.ctx)
	require.NoError(t, err)
	require.False(t, on, "absent reads as off")
	for _, bad := range [][]byte{{0}, {2}, {1, 1}} {
		kv.Set(key, bad)
		_, err := f.k.StandingPersistsEnabled(f.ctx)
		require.ErrorIs(t, err, activation.ErrMarkerFault)
		require.ErrorIs(t, f.k.EnableStandingPersists(f.ctx), activation.ErrMarkerFault, "a malformed marker is never repaired")
		require.Equal(t, bad, kv.Get(key))
	}
	kv.Delete(key)
	require.NoError(t, f.k.EnableStandingPersists(f.ctx))
	require.Equal(t, []byte{1}, kv.Get(key))
	require.NoError(t, f.k.EnableStandingPersists(f.ctx), "idempotent")
}

// The marker needs claim integrity, which needs record integrity. Without it,
// Enable writes nothing and an import selecting it is refused.
func TestStandingPersists_NeedsClaimIntegrity(t *testing.T) {
	f := setupV11SemanticsTest(t)
	before, _ := f.storeDigest(t)
	require.EqualError(t, f.k.EnableStandingPersists(f.ctx), "standing persists requires claim integrity")
	after, _ := f.storeDigest(t)
	require.Equal(t, before, after)

	gs := types.DefaultGenesis()
	gs.ClaimIntegrityEnabled = false
	g := newKnowledgeStoreFixture(t, "sp-refused")
	require.EqualError(t, g.k.InitGenesis(g.ctx, gs), "standing persists requires claim integrity")
}

// Native genesis selects the marker, an export carries it, and a file
// without the field (proto3 false) imports with it off.
func TestStandingPersists_GenesisSelection(t *testing.T) {
	require.True(t, types.DefaultGenesis().StandingPersistsEnabled)
	on := setupStandingTest(t, true)
	require.Equal(t, []byte{1}, on.ctx.KVStore(on.key).Get(types.StandingPersistsEnabledKey))
	require.True(t, on.k.ExportGenesis(on.ctx).StandingPersistsEnabled)
	off := setupStandingTest(t, false)
	require.Nil(t, off.ctx.KVStore(off.key).Get(types.StandingPersistsEnabledKey))
	require.False(t, off.k.ExportGenesis(off.ctx).StandingPersistsEnabled)
}

// ─── S1: epochs leave standing alone ─────────────────────────────────────────

// The whole scenario, then 200 more fitness epochs: with the marker on no
// record fades and no energy moves; with it off every unrefuted record is
// PRUNED. The ends of the holds follow S4: VERIFIED with it on, ACTIVE off.
func TestStandingPersists_EpochsLeaveStandingAlone(t *testing.T) {
	for _, sel := range spSelections {
		t.Run(sel.name, func(t *testing.T) {
			f := setupStandingTest(t, sel.on)
			r := spScenario(t, f)
			energy := map[string]uint64{}
			for _, id := range []string{r.survived, r.starved, r.malformed, r.patronised, r.contested} {
				energy[id] = f.fact(t, id).Energy
			}
			f.spEpochs(t, 200)
			for _, id := range []string{r.survived, r.starved, r.malformed, r.patronised, r.contested} {
				fact := f.fact(t, id)
				if !sel.on {
					require.Equal(t, spPruned, fact.Status)
					continue
				}
				require.Equal(t, spVerified, fact.Status, id)
				require.Equal(t, energy[id], fact.Energy, "metabolism did not run")
				require.Zero(t, fact.AtRiskSinceEpoch)
				for _, tr := range f.transitions(id) {
					require.NotContains(t, []types.FactStatus{spAtRisk, spExpired, spPruned}, tr.next)
				}
			}
			require.Equal(t, spDisproven, f.fact(t, r.counter).Status)
		})
	}
}

// Competition no longer prunes a full niche, and the niche fields it wrote
// stay as they were.
func TestStandingPersists_CompetitionPrunesNothing(t *testing.T) {
	for _, sel := range spSelections {
		t.Run(sel.name, func(t *testing.T) {
			f := setupStandingTest(t, sel.on)
			params, err := f.k.GetParams(f.ctx)
			require.NoError(t, err)
			params.CompetitionMaxNicheSize = 3
			require.NoError(t, f.k.SetParams(f.ctx, params))
			var ids []string
			for i := 0; i < 5; i++ {
				fact := makeNicheFact(fmt.Sprintf("sp-niche-%d", i), "physics", "standing niche subject", "",
					types.ClaimType_CLAIM_TYPE_ASSERTION, uint64(500_000-i*100_000), 500_000, spVerified)
				require.NoError(t, f.k.SetFact(f.ctx, fact))
				require.NoError(t, f.k.UpdateNicheIndex(f.ctx, fact))
				ids = append(ids, fact.Id)
			}
			f.spEpochs(t, 1)
			pruned := 0
			for _, id := range ids {
				fact := f.fact(t, id)
				if fact.Status == spPruned {
					pruned++
					require.Zero(t, fact.Energy)
				}
				if sel.on {
					require.Zero(t, fact.NicheRank, "competition did not rank")
				}
			}
			if sel.on {
				require.Zero(t, pruned)
			} else {
				require.Equal(t, 2, pruned)
			}
		})
	}
}

// The per-epoch citation counters are still cleared, so they cannot grow
// without bound, and they buy no energy.
func TestStandingPersists_EpochClearsCitationCounters(t *testing.T) {
	for _, sel := range spSelections {
		t.Run(sel.name, func(t *testing.T) {
			f := setupStandingTest(t, sel.on)
			_, id, _ := f.contraTarget(t, "sp-cited", "Synthetic standing probe: a record that is cited this epoch.")
			for i := 0; i < 3; i++ {
				f.k.IncrementNewCitationEpoch(f.ctx, id)
			}
			before := f.fact(t, id).Energy
			f.spEpochs(t, 1)
			require.Zero(t, f.k.GetNewCitationsThisEpoch(f.ctx, id))
			if sel.on {
				require.Equal(t, before, f.fact(t, id).Energy)
			} else {
				require.NotEqual(t, before, f.fact(t, id).Energy)
			}
		})
	}
}

// ─── S2: patronage is refused ────────────────────────────────────────────────

func TestStandingPersists_PatronageRefusedMovesNoCoin(t *testing.T) {
	for _, sel := range spSelections {
		t.Run(sel.name, func(t *testing.T) {
			f := setupStandingTest(t, sel.on)
			_, id, _ := f.contraTarget(t, "sp-patron-target", "Synthetic standing probe: a record a patron would pay for.")
			before, _ := f.storeDigest(t)
			sends := len(f.bank.sendCalls)
			_, err := f.server.PatronizeFact(f.ctx, &types.MsgPatronizeFact{
				Patron: v11Addr("sp-patron"), FactId: id, Amount: "1000000", DurationBlocks: 50_000,
			})
			if !sel.on {
				require.NoError(t, err)
				require.Len(t, f.bank.sendCalls, sends+1)
				return
			}
			require.EqualError(t, err, "patronage is closed: standing persists, so no record fades and there is nothing to keep alive; no patronage was taken")
			require.Len(t, f.bank.sendCalls, sends, "no coin moved")
			after, _ := f.storeDigest(t)
			require.Equal(t, before, after, "nothing written")
		})
	}
}

// ─── S3: the cooldown ignores population ─────────────────────────────────────

// 4,000 records in one domain, four times its base capacity. With the marker
// on, the wait between claims is the base cooldown under alignment pacing
// alone (75% pacing: 50 → 66 blocks), for a claim and for a conjecture; off,
// domain pressure multiplies it.
func TestStandingPersists_CooldownIgnoresPopulation(t *testing.T) {
	for _, sel := range spSelections {
		t.Run(sel.name, func(t *testing.T) {
			f := setupStandingTest(t, sel.on)
			f.k.SetPacingKeeper(&mockPacingKeeper{creationBps: 750_000, analysisBps: 750_000})
			for i := 0; i < 4_000; i++ {
				fact := makeTestFact(t, f.k, f.ctx, fmt.Sprintf("sp-population-%04d", i), fmt.Sprintf("Synthetic standing population record %d.", i), dedupDomain, "empirical", v11Addr("sp-population"), 800_000)
				f.k.IncrementDomainFactCount(f.ctx, dedupDomain, true, fact.Energy)
			}
			// GetEffectiveCooldown keeps its meaning in both arms; with the
			// marker on, the two handlers leave pressure out.
			require.Equal(t, uint64(264), f.k.GetEffectiveCooldown(f.ctx, dedupDomain), "pressure 4x on the 66-block pacing")

			author := v11Addr("sp-cooldown")
			f.mustSubmitClaim(t, author, "Synthetic standing probe: the first claim before a cooldown.", dedupDomain, nil)
			f.advanceTo(t, uint64(f.ctx.BlockHeight())+66)
			_, err := f.submitClaim(author, "Synthetic standing probe: the second claim after 66 blocks.", dedupDomain, nil)
			if !sel.on {
				require.ErrorContains(t, err, "claim cooldown active")
				_, err = f.postConjecture(author, "Synthetic standing probe: a conjecture after the same wait.")
				require.ErrorContains(t, err, "claim cooldown active")
				return
			}
			require.NoError(t, err)
			f.advanceTo(t, uint64(f.ctx.BlockHeight())+66)
			_, err = f.postConjecture(author, "Synthetic standing probe: a conjecture after the same wait.")
			require.NoError(t, err)
		})
	}
}

// ─── S4: a hold that refutes nothing restores the standing before it ─────────

func spChallengeFrom(t *testing.T, f *v11Fixture, tag string, wantPrior types.FactStatus, factID string, ending int) {
	t.Helper()
	e := spEndings[ending]
	require.Equal(t, wantPrior, f.fact(t, factID).Status)
	history := f.transitions(factID)
	c := f.challenge(t, v11Addr("sp-ch-"+tag), factID)
	e.end(t, f, c)
	if e.refuted {
		require.Equal(t, spDisproven, f.fact(t, factID).Status)
		return
	}
	on, err := f.k.StandingPersistsEnabled(f.ctx)
	require.NoError(t, err)
	want := wantPrior
	if !on {
		want = spActive // claim integrity's rule today
	}
	require.Equal(t, want, f.fact(t, factID).Status)
	require.Equal(t, append(history, v11Transition{wantPrior, spChallenge, "challenge_opened", c}, v11Transition{spChallenge, want, e.cause, c}), f.transitions(factID))
}

// From VERIFIED: a challenge a panel accepts refutes the record; one rejected,
// inconclusive, malformed or starved returns it to VERIFIED with the marker
// on, to ACTIVE with it off.
func TestStandingPersists_ChallengeFromVerified(t *testing.T) {
	for _, sel := range spSelections {
		for i, e := range spEndings {
			t.Run(sel.name+"/"+e.name, func(t *testing.T) {
				f := setupStandingTest(t, sel.on)
				_, id, _ := f.contraTarget(t, "sp-v-"+e.name, "Synthetic standing probe: a VERIFIED record challenged once ("+e.name+").")
				spChallengeFrom(t, f, fmt.Sprintf("v%d", i), spVerified, id, i)
				f.requireNoLiveRounds(t)
			})
		}
	}
}

// From ACTIVE: the record survived a challenge before the marker came on, as
// on a running chain; the marker is then turned on in place. Every unrefuted
// ending returns it to ACTIVE, not VERIFIED.
func TestStandingPersists_ChallengeFromActive(t *testing.T) {
	for i, e := range spEndings {
		t.Run(e.name, func(t *testing.T) {
			f := setupStandingTest(t, false)
			_, id, _ := f.contraTarget(t, "sp-a-"+e.name, "Synthetic standing probe: an ACTIVE record challenged again ("+e.name+").")
			spChallengeFrom(t, f, fmt.Sprintf("a0%d", i), spVerified, id, 1)
			require.Empty(t, f.spEnableInPlace(t).Restored, "nothing had faded")
			spChallengeFrom(t, f, fmt.Sprintf("a1%d", i), spActive, id, i)
			f.requireNoLiveRounds(t)
		})
	}
}

// A contradiction accepted against an ACTIVE record contests it; when its
// counter-fact is disproven the record returns to ACTIVE with the marker on.
// With it off, claim integrity releases it to VERIFIED.
func TestStandingPersists_ContradictionReleaseRestoresPriorStanding(t *testing.T) {
	for _, sel := range spSelections {
		t.Run(sel.name, func(t *testing.T) {
			f := setupStandingTest(t, false)
			_, id, minimum := f.contraTarget(t, "sp-cr", "Synthetic standing probe: an ACTIVE record a counter-fact contradicts.")
			spChallengeFrom(t, f, "cr0", spVerified, id, 1)
			if sel.on {
				f.spEnableInPlace(t)
			}
			f.nextBlock(t)
			a := f.mustContradict(t, v11Addr("sp-cr-k"), id, "Synthetic standing probe: an accepted finding that contradicts the record.", minimum)
			k := f.accept(t, a, v11Reviewers()...)
			require.Equal(t, spContested, f.fact(t, id).Status)
			f.vdDisprove(t, v11Addr("sp-cr-kc"), k)
			want := spVerified
			if sel.on {
				want = spActive
			}
			require.Equal(t, want, f.fact(t, id).Status)
			tr := f.transitions(id)
			require.Equal(t, v11Transition{spContested, want, "counterfact_disproven", k}, tr[len(tr)-1])
			f.requireNoLiveRounds(t)
		})
	}
}

// Two holds overlap: ACTIVE, contested by K, then challenged. The challenge
// survives, and K still stands, so the record returns to CONTESTED, as claim
// integrity rules. When K falls the record returns to ACTIVE, the standing
// before both holds.
func TestStandingPersists_OverlappingHoldsReachTheStandingBeforeBoth(t *testing.T) {
	f := setupStandingTest(t, false)
	_, id, minimum := f.contraTarget(t, "sp-ov", "Synthetic standing probe: an ACTIVE record under two holds.")
	spChallengeFrom(t, f, "ov0", spVerified, id, 1)
	f.spEnableInPlace(t)
	f.nextBlock(t)
	a := f.mustContradict(t, v11Addr("sp-ov-k"), id, "Synthetic standing probe: a standing counter-fact to the record.", minimum)
	k := f.accept(t, a, v11Reviewers()...)
	c := f.challenge(t, v11Addr("sp-ov-c"), id)
	require.Equal(t, types.Verdict_VERDICT_REJECT, f.spPanel(t, c, "reject", "reject", "reject").Verdict)
	require.Equal(t, spContested, f.fact(t, id).Status, "a remaining contest reason keeps it CONTESTED")
	f.vdDisprove(t, v11Addr("sp-ov-kc"), k)
	require.Equal(t, spActive, f.fact(t, id).Status)
	f.requireNoLiveRounds(t)
}

// A conjecture still returns to PROVISIONAL.
func TestStandingPersists_ConjectureStaysProvisional(t *testing.T) {
	f := setupStandingTest(t, true)
	claimID, err := f.postConjecture(v11Addr("sp-conj"), "Synthetic standing probe: a conjecture that a challenge does not refute.")
	require.NoError(t, err)
	id := f.accept(t, claimID, v11Reviewers()...)
	require.Equal(t, spProvision, f.fact(t, id).Status)
	params, err := f.k.GetParams(f.ctx)
	require.NoError(t, err)
	opened, err := f.server.ChallengeProvisionalFact(f.ctx, &types.MsgChallengeProvisionalFact{
		Challenger: v11Addr("sp-conj-c"), FactId: id, ClaimId: claimID, Stake: params.MinChallengeStake,
		Reason: "Synthetic standing provisional challenge that no panel reviews.",
	})
	require.NoError(t, err)
	round, found := f.k.GetVerificationRound(f.ctx, opened.ChallengeId)
	require.True(t, found)
	f.starve(t, round.ClaimId)
	require.Equal(t, spProvision, f.fact(t, id).Status)
}

// ─── S5: records that had faded are restored once ────────────────────────────

// A chain without the marker runs the scenario until its records are PRUNED,
// and is exported. The file imported with the marker on restores each record
// to the standing it held before it faded, by one appended transition; the
// history before it is the exported history. An export of that chain imports
// again unchanged, and nothing is restored a second time.
func TestStandingPersists_ImportRestoresFadedRecords(t *testing.T) {
	old := setupStandingTest(t, false)
	r := spScenario(t, old)
	gs := old.k.ExportGenesis(old.ctx)
	require.False(t, gs.StandingPersistsEnabled)
	gs.StandingPersistsEnabled = true

	f := newKnowledgeStoreFixture(t, old.ctx.ChainID())
	f.advanceTo(t, uint64(old.ctx.BlockHeight()))
	require.NoError(t, f.k.InitGenesis(f.ctx, gs))
	want := map[string]types.FactStatus{
		r.survived: spActive, r.starved: spActive, r.malformed: spActive, // their challenges ended in ACTIVE before they faded
		r.patronised: spVerified, r.contested: spVerified, spRefutation(t, old, r): spVerified,
	}
	active := uint64(0)
	for id, status := range want {
		before := old.transitions(id)
		require.Equal(t, spPruned, before[len(before)-1].next)
		fact := f.fact(t, id)
		require.Equal(t, status, fact.Status, id)
		require.Zero(t, fact.AtRiskSinceEpoch)
		require.Equal(t, old.fact(t, id).Energy, fact.Energy, "energy is left as it was")
		require.Equal(t, append(before, v11Transition{spPruned, status, "standing_persists", ""}), f.transitions(id))
		active++
	}
	require.Equal(t, spDisproven, f.fact(t, r.counter).Status, "a refuted record stays refuted")
	stats, found := f.k.GetDomainStats(f.ctx, dedupDomain)
	require.True(t, found)
	// Recounted as the incremental bookkeeping counts: every record that has
	// not faded, so the restored records and the disproven counter-fact.
	require.Equal(t, active+1, stats.ActiveCount)
	require.Zero(t, stats.AtRiskCount)

	again, err := f.k.RestoreFadedStanding(f.ctx)
	require.NoError(t, err)
	require.Empty(t, again.Restored)
	exported := f.k.ExportGenesis(f.ctx)
	g := newKnowledgeStoreFixture(t, old.ctx.ChainID())
	g.advanceTo(t, uint64(f.ctx.BlockHeight()))
	require.NoError(t, g.k.InitGenesis(g.ctx, exported))
	require.True(t, proto.Equal(exported, g.k.ExportGenesis(g.ctx)), "an export imports again unchanged")
	for id, status := range want {
		require.Equal(t, status, g.fact(t, id).Status)
		require.Equal(t, f.transitions(id), g.transitions(id))
	}
}

// A hand-written file: faded records with history, without history, with a
// history that does not end where the record is, a conjecture, an AT_RISK and
// an EXPIRED record, and a niche-pruned record at energy 0.
func TestStandingPersists_ImportRestoresHandWrittenRecords(t *testing.T) {
	gs := types.DefaultGenesis()
	fact := func(id string, status types.FactStatus) *types.Fact {
		return &types.Fact{
			Id: id, Content: "Synthetic standing import record " + id + ".", Domain: "physics", Category: "empirical",
			Status: status, Confidence: 800_000, SubmittedAtBlock: 5, VerifiedAtBlock: 10, LastVerifiedBlock: 10, Energy: 90_000,
		}
	}
	history := map[string][]types.FactStatus{}
	add := func(f *types.Fact, statuses ...types.FactStatus) {
		gs.Facts = append(gs.Facts, f)
		history[f.Id] = statuses
		for i := 1; i < len(statuses); i++ {
			gs.StatusTransitions = append(gs.StatusTransitions, &types.StatusTransition{
				FactId: f.Id, Seq: uint64(i), PriorStatus: statuses[i-1], NewStatus: statuses[i], BlockHeight: uint64(10 * i), CauseEventType: "unknown",
			})
		}
		if len(statuses) > 1 {
			gs.StatusTransitionCounters = append(gs.StatusTransitionCounters, &types.StatusTransitionCounter{FactId: f.Id, Sequence: uint64(len(statuses) - 1)})
		}
	}
	withRisk := fact("e0000000000000000000000000000002", spAtRisk)
	withRisk.AtRiskSinceEpoch = 7
	conjecture := fact("e0000000000000000000000000000005", spPruned)
	conjecture.ClaimType = types.ClaimType_CLAIM_TYPE_CONJECTURE
	niche := fact("e0000000000000000000000000000006", spPruned)
	niche.Energy, niche.NicheKey, niche.NicheRank, niche.NicheSize = 0, "sp-niche", 11, 11
	add(fact("e0000000000000000000000000000001", spPruned), spNone, spVerified, spAtRisk, spExpired, spPruned)
	add(withRisk, spNone, spVerified, spAtRisk)
	add(fact("e0000000000000000000000000000003", spExpired), spNone, spVerified, spChallenge, spActive, spAtRisk, spExpired)
	add(fact("e0000000000000000000000000000004", spPruned))
	add(conjecture, spNone, spProvision, spAtRisk, spExpired, spPruned)
	add(niche, spNone, spVerified, spPruned)
	add(fact("e0000000000000000000000000000007", spPruned), spNone, spVerified, spAtRisk)
	add(fact("e0000000000000000000000000000008", spVerified), spNone, spVerified)
	want := map[string]types.FactStatus{
		"e0000000000000000000000000000001": spVerified,
		"e0000000000000000000000000000002": spVerified,
		"e0000000000000000000000000000003": spActive,
		"e0000000000000000000000000000004": spActive, // no history
		"e0000000000000000000000000000005": spProvision,
		"e0000000000000000000000000000006": spVerified,
		"e0000000000000000000000000000007": spActive, // history ends AT_RISK, not PRUNED
		"e0000000000000000000000000000008": spVerified,
	}

	for _, sel := range spSelections {
		t.Run(sel.name, func(t *testing.T) {
			file := proto.Clone(gs).(*types.GenesisState)
			file.StandingPersistsEnabled = sel.on
			f := newKnowledgeStoreFixture(t, "sp-hand-import")
			require.NoError(t, f.k.InitGenesis(f.ctx, file))
			for _, in := range file.Facts {
				got := f.fact(t, in.Id)
				tr := f.transitions(in.Id)
				if !sel.on || in.Status == spVerified {
					require.Equal(t, in.Status, got.Status, "off: imported as it was")
					require.Len(t, tr, max(len(history[in.Id])-1, 0))
					continue
				}
				require.Equal(t, want[in.Id], got.Status, in.Id)
				require.Zero(t, got.AtRiskSinceEpoch)
				require.Equal(t, in.Energy, got.Energy)
				require.Equal(t, in.NicheKey, got.NicheKey)
				require.Equal(t, in.NicheRank, got.NicheRank)
				require.Len(t, tr, max(len(history[in.Id])-1, 0)+1)
				require.Equal(t, v11Transition{in.Status, want[in.Id], "standing_persists", ""}, tr[len(tr)-1])
			}
			if sel.on {
				stats, _ := f.k.GetDomainStats(f.ctx, "physics")
				require.Equal(t, uint64(8), stats.ActiveCount)
				require.Zero(t, stats.AtRiskCount)
			}
		})
	}
}

// Turned on in place, as a later carrier would: the same restorations, and a
// second run changes nothing.
func TestStandingPersists_InPlaceRestorationRunsOnce(t *testing.T) {
	f := setupStandingTest(t, false)
	r := spScenario(t, f)
	f.freshEvents()
	first := f.spEnableInPlace(t)
	require.ElementsMatch(t, []string{r.survived, r.starved, r.malformed, r.patronised, r.contested, spRefutation(t, f, r)}, first.Restored)
	require.Empty(t, first.Kept)
	var events []map[string]string
	for _, id := range first.Restored {
		fact := f.fact(t, id)
		events = append(events, map[string]string{
			"fact_id": id, "old_status": spPruned.String(), "new_status": fact.Status.String(),
			"energy": fmt.Sprint(fact.Energy), "reason": "standing_persists", "epoch": "0",
		})
	}
	require.Equal(t, events, v11Event(f.ctx, "zerone.knowledge.fact_status_changed"), "one event for each restored record, in key order")
	before, _ := f.storeDigest(t)
	second, err := f.k.RestoreFadedStanding(f.ctx)
	require.NoError(t, err)
	require.Empty(t, second.Restored)
	after, _ := f.storeDigest(t)
	require.Equal(t, before, after)

	off := setupStandingTest(t, false)
	_, err = off.k.RestoreFadedStanding(off.ctx)
	require.EqualError(t, err, "restoring faded standing requires the standing-persists marker")
}

// A PRUNED record released its text, and a later claim took it: a claim with
// the same text, which takes its content-hash entry, or with other words and
// the same structure, which takes its canonical-hash entry. That record now
// speaks for the text, so the PRUNED one is kept as it is, whether the later
// claim was accepted, starved or is pending. A structured PRUNED record whose
// text nobody took is restored, although its canonical-hash entry names it.
func TestStandingPersists_PrunedRecordWhoseTextWasTakenIsKept(t *testing.T) {
	const text = "Synthetic standing probe: a record whose text is admitted again after it fell."
	structure := dedupStructured("standing twin sample A")
	for _, later := range []string{"accepted", "starved", "pending", "canonical twin"} {
		t.Run(later, func(t *testing.T) {
			f := setupStandingTest(t, false)
			a := f.mustSubmitClaim(t, v11Addr("sp-twin-a"), text, dedupDomain, structure)
			twin := f.accept(t, a, v11Reviewers()...)
			c := f.mustSubmitClaim(t, v11Addr("sp-twin-alone"), "Synthetic standing probe: a record whose text nobody takes.", dedupDomain, dedupStructured("standing lone sample C"))
			alone := f.accept(t, c, v11Reviewers()...)
			f.spEpochs(t, 80)
			require.Equal(t, spPruned, f.fact(t, twin).Status)
			require.Equal(t, spPruned, f.fact(t, alone).Status)
			canonicalKey := types.CanonicalHashKey(f.claim(t, a).CanonicalHash)
			require.Equal(t, twin, f.entry(canonicalKey))
			require.Equal(t, alone, f.entry(types.CanonicalHashKey(f.claim(t, c).CanonicalHash)), "the lone record's own entry names it")

			var b string
			if later == "canonical twin" {
				b = f.mustSubmitClaim(t, v11Addr("sp-twin-b"), "Synthetic standing probe: other words for the record that fell.", dedupDomain, structure)
				require.NotEqual(t, twin, f.entry(canonicalKey), "the canonical entry is taken")
				require.Equal(t, a, f.entry(dedupContentKey(text)), "the content entry is not")
			} else {
				b = f.mustSubmitClaim(t, v11Addr("sp-twin-b"), text, dedupDomain, nil)
				require.Equal(t, b, f.entry(dedupContentKey(text)), "the content entry is taken")
				require.Equal(t, twin, f.entry(canonicalKey), "the canonical entry is not")
			}
			switch later {
			case "accepted":
				f.accept(t, b, v11Reviewers()...)
			case "starved":
				f.starve(t, b)
			}
			restoration := f.spEnableInPlace(t)
			require.Equal(t, []string{twin}, restoration.Kept)
			require.Contains(t, restoration.Restored, alone)
			require.Equal(t, spPruned, f.fact(t, twin).Status)
			require.Equal(t, spVerified, f.fact(t, alone).Status)
			// The domain is recounted: the restored record counts, as does
			// the twin's fact once accepted; the kept PRUNED record does not.
			want := uint64(1)
			if later == "accepted" {
				want = 2
			}
			stats, _ := f.k.GetDomainStats(f.ctx, dedupDomain)
			require.Equal(t, want, stats.ActiveCount)
		})
	}
}

// ─── Marker faults ───────────────────────────────────────────────────────────

// A malformed marker refuses a claim, a conjecture and a patronage payment
// before any coin moves.
func TestStandingPersists_MarkerFaultRefusesTransactions(t *testing.T) {
	f := setupStandingTest(t, true)
	_, id, _ := f.contraTarget(t, "sp-fault", "Synthetic standing probe: a record under a malformed marker.")
	f.ctx.KVStore(f.key).Set(types.StandingPersistsEnabledKey, []byte{2})
	sends := len(f.bank.sendCalls)
	_, err := f.server.PatronizeFact(f.ctx, &types.MsgPatronizeFact{Patron: v11Addr("sp-patron"), FactId: id, Amount: "1", DurationBlocks: 1})
	require.ErrorIs(t, err, activation.ErrMarkerFault)
	_, err = f.submitClaim(v11Addr("sp-fault-author"), "Synthetic standing probe: a claim under a malformed marker.", dedupDomain, nil)
	require.ErrorIs(t, err, activation.ErrMarkerFault)
	_, err = f.postConjecture(v11Addr("sp-fault-author"), "Synthetic standing probe: a conjecture under a malformed marker.")
	require.ErrorIs(t, err, activation.ErrMarkerFault)
	require.Len(t, f.bank.sendCalls, sends)
	require.ErrorIs(t, f.k.BeginBlocker(f.ctx), activation.ErrMarkerFault)
}
