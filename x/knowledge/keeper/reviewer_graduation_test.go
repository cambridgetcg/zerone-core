package keeper_test

import (
	"testing"

	sdkmath "cosmossdk.io/math"
	storetypes "cosmossdk.io/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/zerone-chain/zerone/internal/activation"
	"github.com/zerone-chain/zerone/x/knowledge/types"
)

func enableGraduatedEntry(t *testing.T, f *seatFixture) {
	t.Helper()
	require.NoError(t, f.k.EnableGraduatedReviewerEntry(f.ctx))
	on, err := f.k.GraduatedReviewerEntryEnabled(f.ctx)
	require.NoError(t, err)
	require.True(t, on)
}

func TestGraduatedEntry_MarkerOffRefusesAndLeavesDepositUnchanged(t *testing.T) {
	f := newSeatFixture(t, nil)
	round := f.claim(t, "grad-off")
	rv := f.reviewer("prob-off", 50_000)

	hash, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, rv, "accept", 800_000, seatSalt(rv), seatAttestation)
	require.NoError(t, err)

	_, err = f.k.SubmitProbationaryCommitment(f.ctx, round.Id, rv, hash, "Independent scout")
	require.ErrorIs(t, err, types.ErrGraduatedEntryDisabled)

	// Effective deposit stays at base 100 ZRN when marker is off.
	dep, status, err := f.k.EffectiveCountedSeatDepositFor(f.ctx, rv, 100_000_000, "physics")
	require.NoError(t, err)
	require.Equal(t, uint64(100_000_000), dep)
	require.False(t, status.Graduated)
	require.Zero(t, f.bank.custody())
}

func TestGraduatedEntry_FullIsolationFromCountedRoundAndEarlyCompletion(t *testing.T) {
	f := newSeatFixture(t, nil)
	enableGraduatedEntry(t, f)

	round := f.claim(t, "isolated")
	// Three counted reviewers with 100 ZRN each.
	c1 := f.reviewer("counted-1", 100_000_000)
	c2 := f.reviewer("counted-2", 100_000_000)
	c3 := f.reviewer("counted-3", 100_000_000)
	// One newcomer with only 25,000 uzrn (0.025 ZRN).
	newcomer := f.reviewer("newcomer-iso", 25_000)

	require.NoError(t, f.commit(t, round, c1, "accept"))
	require.NoError(t, f.commit(t, round, c2, "accept"))
	require.NoError(t, f.commit(t, round, c3, "accept"))

	// Snapshot VerificationRound bytes before probationary commitment.
	roundBefore := f.ctx.KVStore(f.key).Get(types.RoundKey(round.Id))
	require.NotNil(t, roundBefore)

	probHash, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, newcomer, "reject", 700_000, seatSalt(newcomer), seatAttestation)
	require.NoError(t, err)
	seat, err := f.k.SubmitProbationaryCommitment(f.ctx, round.Id, newcomer, probHash, "Outside agent @scout; unrelated to operator")
	require.NoError(t, err)
	require.Equal(t, uint64(20_000), seat.DepositUzrn)
	require.Equal(t, int64(5_000), f.bank.balance(newcomer))

	// Strict U4 isolation: VerificationRound raw bytes are byte-for-byte unchanged!
	roundAfterCommit := f.ctx.KVStore(f.key).Get(types.RoundKey(round.Id))
	require.Equal(t, roundBefore, roundAfterCommit, "probationary commitment must not touch VerificationRound bytes")

	// One seat per address across BOTH classes (U2): counted seat cannot also take probationary seat.
	_, err = f.k.SubmitProbationaryCommitment(f.ctx, round.Id, c1, probHash, "Counted reviewer trying second seat")
	require.ErrorIs(t, err, types.ErrProbationarySeatExists)

	// Reveal phase opens at height 103. All three counted seats reveal immediately and complete the round EARLY.
	f.height(103)
	f.beginBlock(t)
	f.reveal(t, round, c1, "accept")
	f.reveal(t, round, c2, "accept")
	f.reveal(t, round, c3, "accept")
	f.beginBlock(t)

	// U6: Counted round completed early even though probationary seat has NOT revealed yet!
	completed := f.round(t, round.Id)
	require.Equal(t, types.VerificationPhase_VERIFICATION_PHASE_COMPLETE, completed.Phase)
	completedBytes := f.ctx.KVStore(f.key).Get(types.RoundKey(round.Id))

	// U6: Newcomer can STILL reveal until round.RevealDeadline (104), without mutating the completed round!
	f.height(104)
	revealedSeat, err := f.k.RevealProbationaryVote(f.ctx, round.Id, newcomer, "reject", 700_000, seatSalt(newcomer), seatAttestation)
	require.NoError(t, err)
	require.True(t, revealedSeat.Revealed)
	require.Equal(t, "reject", revealedSeat.Vote)
	require.Equal(t, completedBytes, f.ctx.KVStore(f.key).Get(types.RoundKey(round.Id)), "probationary reveal must not mutate completed VerificationRound")

	// Dedicated return queue pays back newcomer's 20,000 uzrn in full at ReleaseHeight (104).
	returned, err := f.k.ProcessProbationaryDepositReturns(f.ctx)
	require.NoError(t, err)
	require.Equal(t, 1, returned)
	require.Equal(t, int64(25_000), f.bank.balance(newcomer))
}

func TestGraduatedEntry_VindicatedDissentGraduatesWhileRubberStamperAndCherryPickerFail(t *testing.T) {
	f := newSeatFixture(t, nil)
	enableGraduatedEntry(t, f)

	// Lower threshold slightly for concise 5-round end-to-end test while keeping
	// all anti-cherry-pick (80% reveal rate) and 2x disproval penalty active.
	policy := types.DefaultGraduatedEntryPolicy()
	policy.MinRevealedToGraduate = 4
	policy.MinChallengeSurvivedToGraduate = 3
	policy.RequireDomainSurvival = true
	policy.MinDomainSurvivedToGraduate = 3
	require.NoError(t, f.k.SetGraduatedEntryPolicy(f.ctx, policy))

	// Three outside agents with small balances (0.1 ZRN each — 1000x below 100 ZRN!).
	dissenter := f.reviewer("vindicated-dissenter", 100_000)
	rubber := f.reviewer("rubber-stamper", 100_000)
	cherry := f.reviewer("cherry-picker", 200_000)

	// Run 5 rounds across heights:
	// - Rounds 0, 1, 2: claims later DISPROVEN by adversarial challenge (factSurvivedChallenge = false).
	//   - dissenter voted REJECT on all 3 -> 3 vindicated dissents!
	//   - rubber voted ACCEPT on all 3 -> 3 disproven endorsements (-6 net penalty)!
	// - Rounds 3, 4: claims SURVIVED adversarial challenge (factSurvivedChallenge = true).
	//   - dissenter voted ACCEPT on round 3 -> 4 revealed / 4 committed (100%), 4 net survived -> GRADUATES!
	//   - rubber voted ACCEPT on rounds 3, 4 -> 2 survived - 2*3 disproven = -4 net -> BLOCKED!
	//   - cherry commits in all 5 rounds, reveals only 3 (60% < 80% reveal floor) -> BLOCKED!
	outcomes := []bool{false, false, false, true, true}
	for i, survived := range outcomes {
		baseH := int64(100 + i*60)
		f.height(baseH)
		round := f.claim(t, "grad-round-"+string(rune('a'+i)))

		// Dissenter sits rounds 0..3 (4 total, all revealed).
		if i < 4 {
			vote := "reject"
			if survived {
				vote = "accept"
			}
			h, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, dissenter, vote, 850_000, seatSalt(dissenter), seatAttestation)
			require.NoError(t, err)
			_, err = f.k.SubmitProbationaryCommitment(f.ctx, round.Id, dissenter, h, "Independent Popperian scout")
			require.NoError(t, err)
		}

		// Rubber-stamper blindly votes accept on all 5 rounds.
		hRub, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, rubber, "accept", 950_000, seatSalt(rubber), seatAttestation)
		require.NoError(t, err)
		_, err = f.k.SubmitProbationaryCommitment(f.ctx, round.Id, rubber, hRub, "Always-accept bot")
		require.NoError(t, err)

		// Cherry-picker commits on all 5 rounds, reveals only 3 (hides 2).
		cherryVote := "reject"
		if survived {
			cherryVote = "accept"
		}
		hCh, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, cherry, cherryVote, 800_000, seatSalt(cherry), seatAttestation)
		require.NoError(t, err)
		_, err = f.k.SubmitProbationaryCommitment(f.ctx, round.Id, cherry, hCh, "Selective revealer")
		require.NoError(t, err)

		// Reveal phase (baseH + 3).
		f.height(baseH + 3)
		if i < 4 {
			vote := "reject"
			if survived {
				vote = "accept"
			}
			_, err = f.k.RevealProbationaryVote(f.ctx, round.Id, dissenter, vote, 850_000, seatSalt(dissenter), seatAttestation)
			require.NoError(t, err)
		}
		_, err = f.k.RevealProbationaryVote(f.ctx, round.Id, rubber, "accept", 950_000, seatSalt(rubber), seatAttestation)
		require.NoError(t, err)
		if i < 3 {
			_, err = f.k.RevealProbationaryVote(f.ctx, round.Id, cherry, cherryVote, 800_000, seatSalt(cherry), seatAttestation)
			require.NoError(t, err)
		}

		// Return deposits at ReleaseHeight (baseH + 4).
		f.height(baseH + 4)
		_, err = f.k.ProcessProbationaryDepositReturns(f.ctx)
		require.NoError(t, err)

		// Recording challenge outcome before/at RevealDeadline (baseH + 4) must be refused.
		_, err = f.k.RecordProbationaryChallengeOutcome(f.ctx, round.Id, survived)
		require.ErrorContains(t, err, "before reveal deadline")

		// After RevealDeadline (baseH + 5), record adversarial challenge outcome (idempotent).
		f.height(baseH + 5)
		n1, err := f.k.RecordProbationaryChallengeOutcome(f.ctx, round.Id, survived)
		require.NoError(t, err)
		require.Greater(t, n1, 0)
		n2, err := f.k.RecordProbationaryChallengeOutcome(f.ctx, round.Id, survived)
		require.NoError(t, err)
		require.Equal(t, 0, n2, "challenge outcome recording must be strictly idempotent")
	}

	// 1. Dissenter graduated via 3 vindicated dissents + 1 survived accept -> deposit drops 100 ZRN -> 1 ZRN!
	depDis, stDis, err := f.k.EffectiveCountedSeatDepositFor(f.ctx, dissenter, 100_000_000, "physics")
	require.NoError(t, err)
	require.True(t, stDis.Graduated)
	require.Equal(t, uint64(1_000_000), depDis)
	require.Equal(t, int64(4), stDis.NetSurvived)
	recDis, found, err := f.k.GetReviewerTrackRecord(f.ctx, dissenter)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, uint64(3), recDis.VindicatedDissents)
	require.Equal(t, uint64(0), recDis.DisprovenEndorsements)

	// Cross-domain guard: dissenter graduated in physics, NOT in biology!
	depBio, stBio, err := f.k.EffectiveCountedSeatDepositFor(f.ctx, dissenter, 100_000_000, "biology")
	require.NoError(t, err)
	require.False(t, stBio.Graduated)
	require.Equal(t, uint64(100_000_000), depBio)

	// 2. Rubber-stamper is BLOCKED despite 5/5 reveals!
	depRub, stRub, err := f.k.EffectiveCountedSeatDepositFor(f.ctx, rubber, 100_000_000, "physics")
	require.NoError(t, err)
	require.False(t, stRub.Graduated)
	require.Equal(t, int64(-4), stRub.NetSurvived)
	require.Equal(t, uint64(100_000_000), depRub)

	// 3. Cherry-picker is BLOCKED by 60% reveal rate (< 80%) despite 3/3 survived on revealed ones!
	depCh, stCh, err := f.k.EffectiveCountedSeatDepositFor(f.ctx, cherry, 100_000_000, "physics")
	require.NoError(t, err)
	require.False(t, stCh.Graduated)
	require.Equal(t, uint64(6000), stCh.RevealRateBps)
	require.Equal(t, uint64(100_000_000), depCh)

	// Every reviewer received 100% of their probationary deposits back!
	require.Equal(t, int64(100_000), f.bank.balance(dissenter))
	require.Equal(t, int64(100_000), f.bank.balance(rubber))
	require.Equal(t, int64(200_000), f.bank.balance(cherry))
	require.Zero(t, f.bank.custody())
}

func TestGraduatedEntry_PartialDepositReturnFailureDoesNotBlockOthers(t *testing.T) {
	f := newSeatFixture(t, nil)
	enableGraduatedEntry(t, f)

	round := f.claim(t, "partial-return")
	r1 := f.reviewer("ret-fail-1", 50_000)
	r2 := f.reviewer("ret-ok-2", 50_000)

	h1, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, r1, "accept", 800_000, seatSalt(r1), seatAttestation)
	require.NoError(t, err)
	h2, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, r2, "accept", 800_000, seatSalt(r2), seatAttestation)
	require.NoError(t, err)

	_, err = f.k.SubmitProbationaryCommitment(f.ctx, round.Id, r1, h1, "Scout 1")
	require.NoError(t, err)
	_, err = f.k.SubmitProbationaryCommitment(f.ctx, round.Id, r2, h2, "Scout 2")
	require.NoError(t, err)

	// Inject return failure for r1 only; r2 must still get paid!
	f.bank.failReturnTo[r1] = true
	f.height(104)
	n, err := f.k.ProcessProbationaryDepositReturns(f.ctx)
	require.Error(t, err)
	require.Equal(t, 1, n)
	require.Equal(t, int64(30_000), f.bank.balance(r1), "r1 remains pending")
	require.Equal(t, int64(50_000), f.bank.balance(r2), "r2 paid despite r1 failure")

	// Clear injected failure; retry pays r1 and does NOT double-pay r2!
	delete(f.bank.failReturnTo, r1)
	f.height(105)
	n, err = f.k.ProcessProbationaryDepositReturns(f.ctx)
	require.NoError(t, err)
	require.Equal(t, 1, n)
	require.Equal(t, int64(50_000), f.bank.balance(r1))
	require.Equal(t, int64(50_000), f.bank.balance(r2))
	require.Equal(t, 1, f.bank.returnsTo(r2))
	require.Zero(t, f.bank.custody())
}

func TestGraduatedEntry_ChallengeOutcomeRefusedBeforeRevealDeadlinePreservesLateReveal(t *testing.T) {
	f := newSeatFixture(t, nil)
	enableGraduatedEntry(t, f)

	// Nonexistent round fails closed with ErrRoundNotFound.
	_, err := f.k.RecordProbationaryChallengeOutcome(f.ctx, "round-missing", true)
	require.ErrorIs(t, err, types.ErrRoundNotFound)

	round := f.claim(t, "u6-late-reveal")
	late := f.reviewer("late-revealer", 50_000)
	h, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, late, "accept", 800_000, seatSalt(late), seatAttestation)
	require.NoError(t, err)
	_, err = f.k.SubmitProbationaryCommitment(f.ctx, round.Id, late, h, "Late U6 revealer")
	require.NoError(t, err)

	// Calling RecordProbationaryChallengeOutcome before RevealDeadline (103 < 104)
	// must fail and MUST NOT write 0xA4 for the unrevealed seat.
	f.height(103)
	_, err = f.k.RecordProbationaryChallengeOutcome(f.ctx, round.Id, true)
	require.ErrorContains(t, err, "before reveal deadline")

	// Seat can still reveal at RevealDeadline (104) under U6.
	f.height(104)
	_, err = f.k.RevealProbationaryVote(f.ctx, round.Id, late, "accept", 800_000, seatSalt(late), seatAttestation)
	require.NoError(t, err)

	// Still refused at exact RevealDeadline (104), since other seats may still reveal in this block.
	_, err = f.k.RecordProbationaryChallengeOutcome(f.ctx, round.Id, true)
	require.ErrorContains(t, err, "before reveal deadline")

	// Succeeds at height 105 (> RevealDeadline) and credits the revealed seat.
	f.height(105)
	n, err := f.k.RecordProbationaryChallengeOutcome(f.ctx, round.Id, true)
	require.NoError(t, err)
	require.Equal(t, 1, n)

	rec, found, err := f.k.GetReviewerTrackRecord(f.ctx, late)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, uint64(1), rec.ChallengeSurvivedReviews)
}

func TestGraduatedEntry_WiredEndToEndChallengeDisproofAndSurvivalAutoGraduatesIntoCountedSeat(t *testing.T) {
	f := newSeatFixture(t, nil)
	enableGraduatedEntry(t, f)

	policy := types.DefaultGraduatedEntryPolicy()
	policy.MinRevealedToGraduate = 1
	policy.MinChallengeSurvivedToGraduate = 1
	policy.RequireDomainSurvival = true
	policy.MinDomainSurvivedToGraduate = 1
	require.NoError(t, f.k.SetGraduatedEntryPolicy(f.ctx, policy))

	// Three 100 ZRN counted reviewers + two small-balance newcomers (1.02 ZRN each, ~98x below 100 ZRN).
	c1 := f.reviewer("wired-c1", 100_000_000)
	c2 := f.reviewer("wired-c2", 100_000_000)
	c3 := f.reviewer("wired-c3", 100_000_000)
	skeptic := f.reviewer("wired-skeptic", 1_020_000)
	rubber := f.reviewer("wired-rubber", 1_020_000)
	challenger := makeValidBech32Addr("wired-challenger")
	f.bank.balances[challenger] = sdk.NewCoins(sdk.NewInt64Coin("uzrn", 500_000_000))

	// 1. Round 1 (physics): counted panel accepts -> Fact 1 created.
	//    skeptic probationarily votes REJECT; rubber probationarily votes ACCEPT.
	r1 := f.claim(t, "wired-f1")
	require.NoError(t, f.commit(t, r1, c1, "accept"))
	require.NoError(t, f.commit(t, r1, c2, "accept"))
	require.NoError(t, f.commit(t, r1, c3, "accept"))

	hSk, err := types.ComputeReviewCommitmentV2(r1.CommitmentChainId, r1.Id, skeptic, "reject", 900_000, seatSalt(skeptic), seatAttestation)
	require.NoError(t, err)
	_, err = f.k.SubmitProbationaryCommitment(f.ctx, r1.Id, skeptic, hSk, "Independent skeptic")
	require.NoError(t, err)
	hRub, err := types.ComputeReviewCommitmentV2(r1.CommitmentChainId, r1.Id, rubber, "accept", 900_000, seatSalt(rubber), seatAttestation)
	require.NoError(t, err)
	_, err = f.k.SubmitProbationaryCommitment(f.ctx, r1.Id, rubber, hRub, "Blind rubber-stamper")
	require.NoError(t, err)

	// Reveal phase at 103.
	f.height(103)
	f.beginBlock(t)
	f.reveal(t, r1, c1, "accept")
	f.reveal(t, r1, c2, "accept")
	f.reveal(t, r1, c3, "accept")
	_, err = f.k.RevealProbationaryVote(f.ctx, r1.Id, skeptic, "reject", 900_000, seatSalt(skeptic), seatAttestation)
	require.NoError(t, err)
	_, err = f.k.RevealProbationaryVote(f.ctx, r1.Id, rubber, "accept", 900_000, seatSalt(rubber), seatAttestation)
	require.NoError(t, err)

	// Height 104 (RevealDeadline): BeginBlocker completes round 1 AND drains probationary returns automatically!
	f.height(104)
	f.beginBlock(t)
	// Height 105: pending queue returns counted seat deposits (100 ZRN each).
	f.height(105)
	f.beginBlock(t)

	require.Equal(t, int64(1_020_000), f.bank.balance(skeptic), "BeginBlocker must return skeptic's probationary deposit")
	require.Equal(t, int64(1_020_000), f.bank.balance(rubber), "BeginBlocker must return rubber's probationary deposit")
	require.Equal(t, int64(100_000_000), f.bank.balance(c1))
	require.Zero(t, f.bank.custody())

	// Locate Fact 1 created from Claim 1.
	var fact1 *types.Fact
	f.k.IterateFacts(f.ctx, func(fact *types.Fact) bool {
		if fact.ClaimId == r1.ClaimId {
			fact1 = fact
			return true
		}
		return false
	})
	require.NotNil(t, fact1, "Fact 1 must be created on round 1 acceptance")

	// 2. Real adversarial ChallengeFact on Fact 1 (height 110 > r1.RevealDeadline 104).
	//    Counted panel ACCEPTS the challenge -> Fact 1 becomes DISPROVEN ->
	//    SetFact(causeChallengeDisproven) AUTOMATICALLY credits skeptic and penalizes rubber!
	f.height(110)
	chResp, err := f.server.ChallengeFact(f.ctx, &types.MsgChallengeFact{
		Challenger: challenger,
		FactId:     fact1.Id,
		Reason:     "Reproducible counter-experiment disproving synthetic claim 1.",
		Stake:      "100000000",
	})
	require.NoError(t, err)
	chRound := f.round(t, chResp.RoundId)

	require.NoError(t, f.commit(t, chRound, c1, "accept"))
	require.NoError(t, f.commit(t, chRound, c2, "accept"))
	require.NoError(t, f.commit(t, chRound, c3, "accept"))
	f.height(113)
	f.beginBlock(t)
	f.reveal(t, chRound, c1, "accept")
	f.reveal(t, chRound, c2, "accept")
	f.reveal(t, chRound, c3, "accept")
	f.height(114)
	f.beginBlock(t)
	f.height(115)
	f.beginBlock(t)

	disprovenFact1, ok := f.k.GetFact(f.ctx, fact1.Id)
	require.True(t, ok)
	require.Equal(t, types.FactStatus_FACT_STATUS_DISPROVEN, disprovenFact1.Status)

	// Without calling RecordProbationaryChallengeOutcome manually:
	stSk, err := f.k.EvaluateReviewerGraduation(f.ctx, skeptic, "physics")
	require.NoError(t, err)
	require.True(t, stSk.Graduated, "skeptic must auto-graduate from real challenge disproof")
	recSk, found, err := f.k.GetReviewerTrackRecord(f.ctx, skeptic)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, uint64(1), recSk.VindicatedDissents)

	stRub, err := f.k.EvaluateReviewerGraduation(f.ctx, rubber, "physics")
	require.NoError(t, err)
	require.False(t, stRub.Graduated)
	require.Equal(t, int64(-2), stRub.NetSurvived)

	// 3. New physics round (height 200): real MsgServer.SubmitCommitment!
	//    - rubber (1.02 ZRN, NOT graduated) is refused (needs 100 ZRN).
	//    - skeptic (1.02 ZRN, GRADUATED) takes a REAL COUNTED SEAT locking 1 ZRN alongside c1 & c2 locking 100 ZRN!
	f.height(200)
	r2 := f.claim(t, "wired-f2")
	require.ErrorIs(t, f.commit(t, r2, rubber, "accept"), types.ErrSeatDepositRequired)
	require.NoError(t, f.commit(t, r2, skeptic, "accept"))
	require.NoError(t, f.commit(t, r2, c1, "accept"))
	require.NoError(t, f.commit(t, r2, c2, "accept"))

	require.Equal(t, int64(20_000), f.bank.balance(skeptic), "graduated reviewer locks 1,000,000 uzrn (1 ZRN)")
	require.Equal(t, int64(201_000_000), f.bank.custody(), "custody holds 100 + 100 + 1 ZRN")
	require.NoError(t, f.k.ValidateSeatDepositCustody(f.ctx))

	// Also place two probationary reviewers on r2 so we can prove real challenge SURVIVAL auto-credits earner!
	earner := f.reviewer("wired-earner", 50_000)
	honestDissenter := f.reviewer("wired-honest-dissenter", 50_000)
	hEarn, err := types.ComputeReviewCommitmentV2(r2.CommitmentChainId, r2.Id, earner, "accept", 850_000, seatSalt(earner), seatAttestation)
	require.NoError(t, err)
	_, err = f.k.SubmitProbationaryCommitment(f.ctx, r2.Id, earner, hEarn, "Earner scout")
	require.NoError(t, err)
	hHon, err := types.ComputeReviewCommitmentV2(r2.CommitmentChainId, r2.Id, honestDissenter, "reject", 850_000, seatSalt(honestDissenter), seatAttestation)
	require.NoError(t, err)
	_, err = f.k.SubmitProbationaryCommitment(f.ctx, r2.Id, honestDissenter, hHon, "Honest dissenter")
	require.NoError(t, err)

	// Reveal & complete r2; settle mixed 1 ZRN + 100 ZRN counted seat deposits!
	f.height(203)
	f.beginBlock(t)
	f.reveal(t, r2, skeptic, "accept")
	f.reveal(t, r2, c1, "accept")
	f.reveal(t, r2, c2, "accept")
	_, err = f.k.RevealProbationaryVote(f.ctx, r2.Id, earner, "accept", 850_000, seatSalt(earner), seatAttestation)
	require.NoError(t, err)
	_, err = f.k.RevealProbationaryVote(f.ctx, r2.Id, honestDissenter, "reject", 850_000, seatSalt(honestDissenter), seatAttestation)
	require.NoError(t, err)

	f.height(204)
	f.beginBlock(t)
	f.height(205)
	f.beginBlock(t)

	// Every counted seat got back the exact deposit it locked (1 ZRN for skeptic, 100 ZRN for c1 & c2)!
	require.Equal(t, int64(1_020_000), f.bank.balance(skeptic))
	require.Equal(t, int64(100_000_000), f.bank.balance(c1))
	require.Equal(t, int64(100_000_000), f.bank.balance(c2))
	require.Equal(t, int64(50_000), f.bank.balance(earner))
	require.Equal(t, int64(50_000), f.bank.balance(honestDissenter))
	require.Zero(t, f.bank.custody())

	// ExportGenesis fails closed while 0x98 is active (never emits a lossy or
	// unimportable genesis before the proto GenesisState carrier lands).
	var exportPanic any
	func() { defer func() { exportPanic = recover() }(); f.k.ExportGenesis(f.ctx) }()
	exportErr, ok := exportPanic.(error)
	require.True(t, ok, "ExportGenesis must fail closed with an error while 0x98 is active")
	require.ErrorContains(t, exportErr, "proto GenesisState carrier required")

	// 4. Real ChallengeFact on Fact 2 REJECTED by counted panel -> Fact 2 SURVIVES!
	var fact2 *types.Fact
	f.k.IterateFacts(f.ctx, func(fact *types.Fact) bool {
		if fact.ClaimId == r2.ClaimId {
			fact2 = fact
			return true
		}
		return false
	})
	require.NotNil(t, fact2)

	f.height(260)
	ch2Resp, err := f.server.ChallengeFact(f.ctx, &types.MsgChallengeFact{
		Challenger: challenger,
		FactId:     fact2.Id,
		Reason:     "Unsuccessful probe against synthetic claim 2.",
		Stake:      "100000000",
	})
	require.NoError(t, err)
	ch2Round := f.round(t, ch2Resp.RoundId)

	require.NoError(t, f.commit(t, ch2Round, c1, "reject"))
	require.NoError(t, f.commit(t, ch2Round, c2, "reject"))
	require.NoError(t, f.commit(t, ch2Round, c3, "reject"))
	f.height(263)
	f.beginBlock(t)
	f.reveal(t, ch2Round, c1, "reject")
	f.reveal(t, ch2Round, c2, "reject")
	f.reveal(t, ch2Round, c3, "reject")
	f.height(264)
	f.beginBlock(t)
	f.height(265)
	f.beginBlock(t)

	survivedFact2, ok := f.k.GetFact(f.ctx, fact2.Id)
	require.True(t, ok)
	require.Equal(t, types.FactStatus_FACT_STATUS_ACTIVE, survivedFact2.Status)

	// Automatic survival tracking: earner graduated; honestDissenter has zero penalty!
	stEarn, err := f.k.EvaluateReviewerGraduation(f.ctx, earner, "physics")
	require.NoError(t, err)
	require.True(t, stEarn.Graduated, "earner must auto-graduate when endorsed fact survives real challenge")

	stHon, err := f.k.EvaluateReviewerGraduation(f.ctx, honestDissenter, "physics")
	require.NoError(t, err)
	require.False(t, stHon.Graduated)
	require.Equal(t, int64(0), stHon.NetSurvived, "honest dissent must incur zero penalty")

	// 5. Real multi-challenge Popperian supersession (0x01 -> 0x02):
	//    Fact 2 survived Challenge #1 above; now Challenge #2 DISPROVES Fact 2!
	//    - earner's prior survival credit must be reversed (1 -> 0) and DisprovenEndorsements incremented (0 -> 1, net -2 -> ungraduated!).
	//    - honestDissenter must be promoted to VindicatedDissents == 1 (net +1 -> graduated!).
	//    - Terminal 0x02 must ignore any subsequent survival or duplicate disproof call.
	f.height(320)
	ch3Resp, err := f.server.ChallengeFact(f.ctx, &types.MsgChallengeFact{
		Challenger: challenger,
		FactId:     fact2.Id,
		Reason:     "Second independent reproduction disproving synthetic claim 2.",
		Stake:      "100000000",
	})
	require.NoError(t, err)
	ch3Round := f.round(t, ch3Resp.RoundId)

	require.NoError(t, f.commit(t, ch3Round, c1, "accept"))
	require.NoError(t, f.commit(t, ch3Round, c2, "accept"))
	require.NoError(t, f.commit(t, ch3Round, c3, "accept"))
	f.height(323)
	f.beginBlock(t)
	f.reveal(t, ch3Round, c1, "accept")
	f.reveal(t, ch3Round, c2, "accept")
	f.reveal(t, ch3Round, c3, "accept")
	f.height(324)
	f.beginBlock(t)
	f.height(325)
	f.beginBlock(t)

	disprovenFact2, ok := f.k.GetFact(f.ctx, fact2.Id)
	require.True(t, ok)
	require.Equal(t, types.FactStatus_FACT_STATUS_DISPROVEN, disprovenFact2.Status)

	stEarnAfter, err := f.k.EvaluateReviewerGraduation(f.ctx, earner, "physics")
	require.NoError(t, err)
	require.False(t, stEarnAfter.Graduated, "earner loses graduation when Challenge #2 disproves Fact 2")
	require.Equal(t, int64(-2), stEarnAfter.NetSurvived)
	recEarnAfter, found, err := f.k.GetReviewerTrackRecord(f.ctx, earner)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, uint64(0), recEarnAfter.ChallengeSurvivedReviews)
	require.Equal(t, uint64(0), recEarnAfter.DomainSurvived["physics"])
	require.Equal(t, uint64(1), recEarnAfter.DisprovenEndorsements)

	stHonAfter, err := f.k.EvaluateReviewerGraduation(f.ctx, honestDissenter, "physics")
	require.NoError(t, err)
	require.True(t, stHonAfter.Graduated, "honestDissenter auto-graduates when Challenge #2 vindicates their dissent")
	require.Equal(t, int64(1), stHonAfter.NetSurvived)
	recHonAfter, found, err := f.k.GetReviewerTrackRecord(f.ctx, honestDissenter)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, uint64(1), recHonAfter.VindicatedDissents)
	require.Equal(t, uint64(1), recHonAfter.ChallengeSurvivedReviews)

	// Terminal 0x02: cannot revert to 0x01 and duplicate disproof is idempotent.
	nRev, err := f.k.RecordProbationaryChallengeOutcome(f.ctx, r2.Id, true)
	require.NoError(t, err)
	require.Equal(t, 0, nRev, "terminal 0x02 disproof must never revert to 0x01 survival")
	nDup, err := f.k.RecordProbationaryChallengeOutcome(f.ctx, r2.Id, false)
	require.NoError(t, err)
	require.Equal(t, 0, nDup, "duplicate 0x02 disproof must be idempotent")
}

func TestGraduatedEntry_WiredSymmetricU2AndCustodyAndBeginBlockerDrain(t *testing.T) {
	f := newSeatFixture(t, nil)
	enableGraduatedEntry(t, f)

	round := f.claim(t, "u2-sym")
	both := f.reviewer("u2-both", 100_020_000)

	hProb, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, both, "accept", 800_000, seatSalt(both), seatAttestation)
	require.NoError(t, err)
	_, err = f.k.SubmitProbationaryCommitment(f.ctx, round.Id, both, hProb, "Scout testing U2 symmetry")
	require.NoError(t, err)

	// Symmetric U2: address holding a probationary seat is refused a counted seat via MsgServer!
	err = f.commit(t, round, both, "accept")
	require.ErrorIs(t, err, types.ErrProbationarySeatExists)
	require.Equal(t, int64(100_000_000), f.bank.balance(both), "counted deposit must not move")

	// SeatDepositCustody includes unreturned probationary deposits.
	owed, held, err := f.k.SeatDepositCustody(f.ctx)
	require.NoError(t, err)
	require.Equal(t, sdkmath.NewInt(20_000), owed)
	require.Equal(t, sdkmath.NewInt(20_000), held)
	require.NoError(t, f.k.ValidateSeatDepositCustody(f.ctx))

	// BeginBlocker automatically returns probationary deposit at ReleaseHeight (104).
	f.height(104)
	f.beginBlock(t)
	require.Equal(t, int64(100_020_000), f.bank.balance(both))
	owed, held, err = f.k.SeatDepositCustody(f.ctx)
	require.NoError(t, err)
	require.True(t, owed.IsZero())
	require.True(t, held.IsZero())
}

func TestGraduatedEntry_ActivationGuardsZeroGasAndFaultHandling(t *testing.T) {
	// Missing predecessor (claim_integrity_enabled off) refuses EnableGraduatedReviewerEntry.
	fNoClaimInt := newSeatFixture(t, func(gs *types.GenesisState) {
		gs.ClaimIntegrityEnabled = false
	})
	require.ErrorContains(t, fNoClaimInt.k.EnableGraduatedReviewerEntry(fNoClaimInt.ctx), "claim_integrity_enabled")

	// Gas-free marker reads both off and on.
	f := newSeatFixture(t, nil)
	meter := storetypes.NewGasMeter(1_000_000)
	ctx := f.ctx.WithGasMeter(meter)
	on, err := f.k.GraduatedReviewerEntryEnabled(ctx)
	require.NoError(t, err)
	require.False(t, on)
	require.Zero(t, meter.GasConsumed())

	enableGraduatedEntry(t, f)
	on, err = f.k.GraduatedReviewerEntryEnabled(ctx)
	require.NoError(t, err)
	require.True(t, on)
	require.Zero(t, meter.GasConsumed())

	// Malformed 0x98 marker wraps activation.ErrMarkerFault and fails closed on BeginBlocker & ExportGenesis.
	f.ctx.KVStore(f.key).Set(types.GraduatedReviewerEntryEnabledKey, []byte{2})
	_, err = f.k.GraduatedReviewerEntryEnabled(f.ctx)
	require.ErrorIs(t, err, activation.ErrMarkerFault)
	require.ErrorIs(t, f.k.BeginBlocker(f.ctx), activation.ErrMarkerFault)
	var recovered any
	func() { defer func() { recovered = recover() }(); f.k.ExportGenesis(f.ctx) }()
	panicErr, ok := recovered.(error)
	require.True(t, ok)
	require.ErrorIs(t, panicErr, activation.ErrMarkerFault)
}

func TestGraduatedEntry_SetFactPropagatesMarkerFaultAndMalformedOutcomeAndGuardsNegativeHeight(t *testing.T) {
	f := newSeatFixture(t, nil)
	enableGraduatedEntry(t, f)

	round := f.claim(t, "fault-prop")
	rv := f.reviewer("fault-rv", 50_000)
	h, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, rv, "accept", 800_000, seatSalt(rv), seatAttestation)
	require.NoError(t, err)

	// Negative and zero heights must fail closed without wrapping uint64.
	for _, badHeight := range []int64{0, -1} {
		f.height(badHeight)
		_, err = f.k.SubmitProbationaryCommitment(f.ctx, round.Id, rv, h, "Negative height check")
		require.ErrorContains(t, err, "invalid block height")
		_, err = f.k.RevealProbationaryVote(f.ctx, round.Id, rv, "accept", 800_000, seatSalt(rv), seatAttestation)
		require.ErrorContains(t, err, "invalid block height")
		_, err = f.k.RecordProbationaryChallengeOutcome(f.ctx, round.Id, true)
		require.ErrorContains(t, err, "invalid block height")
	}

	// Commit and reveal at valid heights.
	f.height(100)
	_, err = f.k.SubmitProbationaryCommitment(f.ctx, round.Id, rv, h, "Valid height check")
	require.NoError(t, err)
	f.height(103)
	_, err = f.k.RevealProbationaryVote(f.ctx, round.Id, rv, "accept", 800_000, seatSalt(rv), seatAttestation)
	require.NoError(t, err)

	// Malformed 0xA4 byte outside {0x01, 0x02} fails closed.
	f.height(105)
	guardKey := types.ReviewerOutcomeAppliedKey(round.Id, rv)
	f.ctx.KVStore(f.key).Set(guardKey, []byte{0x03})
	_, err = f.k.RecordProbationaryChallengeOutcome(f.ctx, round.Id, true)
	require.ErrorContains(t, err, "malformed probationary outcome state")
	f.ctx.KVStore(f.key).Set(guardKey, []byte{0x01, 0x02})
	_, err = f.k.RecordProbationaryChallengeOutcome(f.ctx, round.Id, false)
	require.ErrorContains(t, err, "malformed probationary outcome state")
	f.ctx.KVStore(f.key).Delete(guardKey)

	// Create a real fact and challenge it, then corrupt marker 0x98 -> challenge
	// SetFact hook MUST propagate activation.ErrMarkerFault instead of swallowing it.
	c1 := f.reviewer("fault-c1", 100_000_000)
	c2 := f.reviewer("fault-c2", 100_000_000)
	c3 := f.reviewer("fault-c3", 100_000_000)
	f.height(200)
	rFact := f.claim(t, "fault-fact")
	require.NoError(t, f.commit(t, rFact, c1, "accept"))
	require.NoError(t, f.commit(t, rFact, c2, "accept"))
	require.NoError(t, f.commit(t, rFact, c3, "accept"))
	f.height(203)
	f.beginBlock(t)
	f.reveal(t, rFact, c1, "accept")
	f.reveal(t, rFact, c2, "accept")
	f.reveal(t, rFact, c3, "accept")
	f.height(204)
	f.beginBlock(t)
	f.height(205)
	f.beginBlock(t)

	var fact *types.Fact
	f.k.IterateFacts(f.ctx, func(cand *types.Fact) bool {
		if cand.ClaimId == rFact.ClaimId {
			fact = cand
			return true
		}
		return false
	})
	require.NotNil(t, fact)

	// Corrupt 0x98 and trigger a real challenge disproof -> BeginBlocker must
	// surface activation.ErrMarkerFault (or refuse the SetFact transition atomically).
	challenger := makeValidBech32Addr("fault-challenger")
	f.bank.balances[challenger] = sdk.NewCoins(sdk.NewInt64Coin("uzrn", 200_000_000))
	f.height(210)
	chResp, err := f.server.ChallengeFact(f.ctx, &types.MsgChallengeFact{
		Challenger: challenger,
		FactId:     fact.Id,
		Reason:     "Challenge triggering SetFact with corrupted 0x98 marker.",
		Stake:      "100000000",
	})
	require.NoError(t, err)
	chRound := f.round(t, chResp.RoundId)
	require.NoError(t, f.commit(t, chRound, c1, "accept"))
	require.NoError(t, f.commit(t, chRound, c2, "accept"))
	require.NoError(t, f.commit(t, chRound, c3, "accept"))
	f.height(213)
	f.beginBlock(t)
	f.reveal(t, chRound, c1, "accept")
	f.reveal(t, chRound, c2, "accept")
	f.reveal(t, chRound, c3, "accept")

	// Corrupt 0x98 before the challenge completes: BeginBlocker fails closed with ErrMarkerFault
	// and the fact does NOT silently transition to DISPROVEN!
	f.ctx.KVStore(f.key).Set(types.GraduatedReviewerEntryEnabledKey, []byte{2})
	f.height(214)
	err = f.k.BeginBlocker(f.ctx)
	require.ErrorIs(t, err, activation.ErrMarkerFault)
	unchanged, found := f.k.GetFact(f.ctx, fact.Id)
	require.True(t, found)
	require.Equal(t, types.FactStatus_FACT_STATUS_CHALLENGED, unchanged.Status, "fact transition must roll back on 0x98 marker fault")

	// Strict Step B genesis validation: ValidateGenesisRounds must still refuse
	// a lowered seat deposit (1 ZRN != 100 ZRN) when 0x98 is not part of GenesisState.
	gs := types.DefaultGenesis()
	rCopy := f.round(t, rFact.Id)
	rCopy.Commits[0].SeatDeposit = "1000000"
	rCopy.SeatDepositReturns.Returns[0].Amount = "1000000"
	claimObj, ok := f.k.GetClaim(f.ctx, rFact.ClaimId)
	require.True(t, ok)
	gs.PendingClaims = []*types.Claim{claimObj}
	gs.CompletedRounds = []*types.VerificationRound{rCopy}
	require.ErrorContains(t, types.ValidateGenesisRounds(gs), "must hold the round's deposit")
}
