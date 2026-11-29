package keeper_test

import (
	"testing"

	"github.com/stretchr/testify/require"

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
