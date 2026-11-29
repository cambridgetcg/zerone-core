package keeper

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	sdkmath "cosmossdk.io/math"
	storetypes "cosmossdk.io/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/zerone-chain/zerone/internal/activation"
	"github.com/zerone-chain/zerone/x/knowledge/types"
)

// GraduatedReviewerEntryEnabled reports whether the graduated reviewer-entry
// lane (knowledge-reviewer-entry-v2, marker 0x98) is active. Reads cost no gas.
func (k Keeper) GraduatedReviewerEntryEnabled(ctx context.Context) (bool, error) {
	return activation.Read(ctx, k.storeService, types.GraduatedReviewerEntryEnabledKey, "graduated-reviewer-entry")
}

// EnableGraduatedReviewerEntry turns on graduated reviewer entry after checking
// that its predecessor markers (seat deposits, reviewer-balance param, review
// neutrality, and record integrity) are all active.
func (k Keeper) EnableGraduatedReviewerEntry(ctx context.Context) error {
	enabled, err := k.GraduatedReviewerEntryEnabled(ctx)
	if err != nil || enabled {
		return err
	}
	for _, predecessor := range []struct {
		name string
		read func(context.Context) (bool, error)
	}{
		{"seat_deposit_enabled", k.SeatDepositEnabled},
		{"reviewer_balance_param_enabled", k.ReviewerBalanceParamEnabled},
		{"review_neutrality_enabled", k.ReviewNeutralityEnabled},
		{"record_integrity_enabled", k.RecordIntegrityEnabled},
		{"claim_integrity_enabled", k.ClaimIntegrityEnabled},
	} {
		on, err := predecessor.read(ctx)
		if err != nil {
			return err
		}
		if !on {
			return fmt.Errorf("graduated_reviewer_entry_enabled requires %s", predecessor.name)
		}
	}
	if k.bankKeeper != nil {
		if err := k.ValidateSeatDepositCustody(ctx); err != nil {
			return err
		}
	}
	return activation.Enable(ctx, k.storeService, types.GraduatedReviewerEntryEnabledKey, "graduated-reviewer-entry")
}

// ProbationaryDepositsHeld sums the locked, unreturned deposits across all
// stored probationary seats (0xA0) so seat-deposit custody covers both classes.
func (k Keeper) ProbationaryDepositsHeld(ctx context.Context) (sdkmath.Int, error) {
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(types.ProbationarySeatPrefix, storetypes.PrefixEndBytes(types.ProbationarySeatPrefix))
	if err != nil {
		return sdkmath.Int{}, err
	}
	total := sdkmath.ZeroInt()
	for ; it.Valid(); it.Next() {
		var seat types.ProbationarySeat
		if err := json.Unmarshal(it.Value(), &seat); err != nil {
			_ = it.Close()
			return sdkmath.Int{}, fmt.Errorf("decode probationary seat during custody scan: %w", err)
		}
		if seat.DepositReturnedAtBlock == 0 && seat.DepositUzrn > 0 {
			total = total.Add(sdkmath.NewIntFromUint64(seat.DepositUzrn))
		}
	}
	if err := closeSurvivalIterator(it); err != nil {
		return sdkmath.Int{}, err
	}
	return total, nil
}

// processGraduatedEntryBeginBlock drains due probationary deposit returns when
// marker 0x98 is active. With 0x98 off, it performs one gas-free marker read
// and returns immediately with zero state or gas impact.
func (k Keeper) processGraduatedEntryBeginBlock(ctx context.Context) error {
	enabled, err := k.GraduatedReviewerEntryEnabled(ctx)
	if err != nil || !enabled {
		return err
	}
	if _, err := k.ProcessProbationaryDepositReturns(ctx); err != nil {
		k.Logger(ctx).Error("probationary seat deposit returns remain pending", "error", err)
	}
	return nil
}

// maybeRecordProbationaryChallengeOutcomeForFact connects real adversarial
// challenge outcomes (causeChallengeSurvived / causeChallengeDisproven in
// SetFact) to probationary track records when marker 0x98 is active. Fails
// closed on marker faults or malformed 0xA4 state so SetFact rolls back cleanly.
func (k Keeper) maybeRecordProbationaryChallengeOutcomeForFact(ctx context.Context, fact *types.Fact, factSurvivedChallenge bool) error {
	if fact == nil || fact.ClaimId == "" {
		return nil
	}
	enabled, err := k.GraduatedReviewerEntryEnabled(ctx)
	if err != nil {
		return err
	}
	if !enabled {
		return nil
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	if sdkCtx.BlockHeight() <= 0 {
		return nil
	}
	round, found := k.GetRoundByClaimID(ctx, fact.ClaimId)
	if !found || round == nil {
		return nil
	}
	height := uint64(sdkCtx.BlockHeight())
	if height <= round.RevealDeadline {
		return nil
	}
	_, err = k.RecordProbationaryChallengeOutcome(ctx, round.Id, factSurvivedChallenge)
	return err
}

// GetGraduatedEntryPolicy returns the stored graduation policy, or defaults if unset.
func (k Keeper) GetGraduatedEntryPolicy(ctx context.Context) (types.GraduatedEntryPolicy, error) {
	store := k.storeService.OpenKVStore(ctx)
	bz, err := store.Get(types.GraduatedEntryPolicyKey)
	if err != nil {
		return types.GraduatedEntryPolicy{}, err
	}
	if len(bz) == 0 {
		return types.DefaultGraduatedEntryPolicy(), nil
	}
	var policy types.GraduatedEntryPolicy
	if err := json.Unmarshal(bz, &policy); err != nil {
		return types.GraduatedEntryPolicy{}, fmt.Errorf("decode graduated entry policy: %w", err)
	}
	if err := policy.Validate(); err != nil {
		return types.GraduatedEntryPolicy{}, fmt.Errorf("stored graduated entry policy: %w", err)
	}
	return policy, nil
}

// SetGraduatedEntryPolicy validates and stores the graduated entry policy.
func (k Keeper) SetGraduatedEntryPolicy(ctx context.Context, policy types.GraduatedEntryPolicy) error {
	if err := policy.Validate(); err != nil {
		return err
	}
	bz, err := json.Marshal(policy)
	if err != nil {
		return fmt.Errorf("encode graduated entry policy: %w", err)
	}
	return k.storeService.OpenKVStore(ctx).Set(types.GraduatedEntryPolicyKey, bz)
}

// GetProbationarySeat reads one isolated probationary seat record.
func (k Keeper) GetProbationarySeat(ctx context.Context, roundID, verifier string) (types.ProbationarySeat, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.ProbationarySeatKey(roundID, verifier))
	if err != nil {
		return types.ProbationarySeat{}, false, err
	}
	if len(bz) == 0 {
		return types.ProbationarySeat{}, false, nil
	}
	var seat types.ProbationarySeat
	if err := json.Unmarshal(bz, &seat); err != nil {
		return types.ProbationarySeat{}, false, fmt.Errorf("decode probationary seat: %w", err)
	}
	return seat, true, nil
}

// GetProbationarySeatsForRound returns every probationary seat stored for a
// round in deterministic key order. Publicly readable (Commitment 11).
func (k Keeper) GetProbationarySeatsForRound(ctx context.Context, roundID string) ([]types.ProbationarySeat, error) {
	store := k.storeService.OpenKVStore(ctx)
	prefix := types.ProbationaryRoundSeatsPrefix(roundID)
	it, err := store.Iterator(prefix, storetypes.PrefixEndBytes(prefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var seats []types.ProbationarySeat
	for ; it.Valid(); it.Next() {
		var seat types.ProbationarySeat
		if err := json.Unmarshal(it.Value(), &seat); err != nil {
			return nil, fmt.Errorf("decode probationary seat: %w", err)
		}
		seats = append(seats, seat)
	}
	return seats, nil
}

// GetProbationarySeatCount returns the O(1) probationary seat count for a round.
func (k Keeper) GetProbationarySeatCount(ctx context.Context, roundID string) (uint32, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.ProbationaryRoundCountKey(roundID))
	if err != nil {
		return 0, err
	}
	if len(bz) == 0 {
		return 0, nil
	}
	if len(bz) != 4 {
		return 0, fmt.Errorf("malformed probationary seat count for round %s", roundID)
	}
	return binary.BigEndian.Uint32(bz), nil
}

func (k Keeper) setProbationarySeatCount(ctx context.Context, roundID string, count uint32) error {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, count)
	return k.storeService.OpenKVStore(ctx).Set(types.ProbationaryRoundCountKey(roundID), buf)
}

func (k Keeper) setProbationarySeat(ctx context.Context, seat types.ProbationarySeat) error {
	bz, err := json.Marshal(seat)
	if err != nil {
		return fmt.Errorf("encode probationary seat: %w", err)
	}
	return k.storeService.OpenKVStore(ctx).Set(types.ProbationarySeatKey(seat.RoundID, seat.Verifier), bz)
}

// GetReviewerTrackRecord returns the public, non-conformity Popper survival
// track record for a reviewer (Commitment 11).
func (k Keeper) GetReviewerTrackRecord(ctx context.Context, verifier string) (types.ReviewerTrackRecord, bool, error) {
	bz, err := k.storeService.OpenKVStore(ctx).Get(types.ReviewerTrackRecordKey(verifier))
	if err != nil {
		return types.ReviewerTrackRecord{}, false, err
	}
	if len(bz) == 0 {
		return types.ReviewerTrackRecord{Verifier: verifier}, false, nil
	}
	var rec types.ReviewerTrackRecord
	if err := json.Unmarshal(bz, &rec); err != nil {
		return types.ReviewerTrackRecord{}, false, fmt.Errorf("decode reviewer track record: %w", err)
	}
	return rec, true, nil
}

func (k Keeper) setReviewerTrackRecord(ctx context.Context, rec types.ReviewerTrackRecord) error {
	bz, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("encode reviewer track record: %w", err)
	}
	return k.storeService.OpenKVStore(ctx).Set(types.ReviewerTrackRecordKey(rec.Verifier), bz)
}

// SubmitProbationaryCommitment records an isolated probationary seat in a
// seat-deposit round without writing a single byte to VerificationRound or
// reducing the 512-seat counted cap.
//
// Invariants enforced:
//   - Marker-gated behind GraduatedReviewerEntryEnabled (0x98).
//   - Requires zerone_auth reviewer admission and claim-integrity non-conflict.
//   - One seat per address per round across BOTH counted and probationary classes.
//   - Controller statement S1 validated (1..256 UTF-8 bytes, no control/bidi).
//   - Locks policy.ProbationarySeatDepositUzrn in knowledge_seat_deposits
//     atomically with storage and enqueues its isolated return at RevealDeadline.
//   - Increments ReviewerTrackRecord.TotalCommitted immediately so abandoning
//     commitments reduces reveal rate (anti-cherry-picking).
func (k Keeper) SubmitProbationaryCommitment(
	ctx context.Context,
	roundID string,
	verifier string,
	commitHash []byte,
	controllerStatement string,
) (types.ProbationarySeat, error) {
	enabled, err := k.GraduatedReviewerEntryEnabled(ctx)
	if err != nil {
		return types.ProbationarySeat{}, err
	}
	if !enabled {
		return types.ProbationarySeat{}, types.ErrGraduatedEntryDisabled
	}
	if _, err := types.CanonicalReviewAddress(verifier); err != nil {
		return types.ProbationarySeat{}, err
	}
	if len(commitHash) != sha256.Size {
		return types.ProbationarySeat{}, fmt.Errorf("scheme-2 probationary commitment must be a SHA-256 digest")
	}
	if err := types.ValidateControllerStatement(controllerStatement); err != nil {
		return types.ProbationarySeat{}, err
	}
	if k.bankKeeper == nil {
		return types.ProbationarySeat{}, types.ErrSeatDepositRequired.Wrap("the bank keeper is unavailable to lock a probationary seat deposit")
	}
	if k.zeroneAuthKeeper == nil {
		return types.ProbationarySeat{}, types.ErrReviewerNotAdmitted.Wrap("zerone_auth is unavailable to admit the reviewer")
	}
	if err := k.zeroneAuthKeeper.CheckReviewer(ctx, verifier); err != nil {
		return types.ProbationarySeat{}, err
	}

	round, found := k.GetVerificationRound(ctx, roundID)
	if !found {
		return types.ProbationarySeat{}, types.ErrRoundNotFound
	}
	if round.SeatTerms == nil || round.CommitmentScheme != types.CommitmentSchemeReviewV2 {
		return types.ProbationarySeat{}, fmt.Errorf("round %s does not accept scheme-2 probationary seats", roundID)
	}
	if round.Phase != types.VerificationPhase_VERIFICATION_PHASE_COMMIT {
		return types.ProbationarySeat{}, types.ErrRoundNotInCommitPhase
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	if sdkCtx.BlockHeight() <= 0 {
		return types.ProbationarySeat{}, fmt.Errorf("invalid block height %d", sdkCtx.BlockHeight())
	}
	height := uint64(sdkCtx.BlockHeight())
	if height > round.CommitDeadline {
		return types.ProbationarySeat{}, fmt.Errorf("commit phase has ended at block %d", round.CommitDeadline)
	}

	integrity, err := k.ClaimIntegrityEnabled(ctx)
	if err != nil {
		return types.ProbationarySeat{}, err
	}
	if integrity {
		if err := k.refuseConflictedReviewer(ctx, round, verifier); err != nil {
			return types.ProbationarySeat{}, err
		}
	}

	// One seat per address across both counted and probationary classes (U2).
	if findCommitByVerifier(round.Commits, verifier) != nil {
		return types.ProbationarySeat{}, types.ErrProbationarySeatExists.Wrap("address already holds a counted seat in this round")
	}
	if _, exists, err := k.GetProbationarySeat(ctx, roundID, verifier); err != nil {
		return types.ProbationarySeat{}, err
	} else if exists {
		return types.ProbationarySeat{}, types.ErrProbationarySeatExists.Wrap("address already holds a probationary seat in this round")
	}

	policy, err := k.GetGraduatedEntryPolicy(ctx)
	if err != nil {
		return types.ProbationarySeat{}, err
	}
	count, err := k.GetProbationarySeatCount(ctx, roundID)
	if err != nil {
		return types.ProbationarySeat{}, err
	}
	if count >= policy.MaxProbationarySeatsPerRound {
		return types.ProbationarySeat{}, types.ErrProbationarySeatsFull.Wrapf("round %s has %d of %d probationary seats filled", roundID, count, policy.MaxProbationarySeatsPerRound)
	}

	domain := ""
	if claim, ok := k.GetClaim(ctx, round.ClaimId); ok {
		domain = claim.Domain
	}

	releaseHeight := round.RevealDeadline
	if releaseHeight == 0 {
		releaseHeight = round.AggregationDeadline
	}
	if releaseHeight < height {
		releaseHeight = height
	}

	seat := types.ProbationarySeat{
		RoundID:             roundID,
		ClaimID:             round.ClaimId,
		Domain:              domain,
		Verifier:            verifier,
		CommitHashHex:       hex.EncodeToString(commitHash),
		ControllerStatement: controllerStatement,
		DepositUzrn:         policy.ProbationarySeatDepositUzrn,
		CommittedAtBlock:    height,
		ReleaseHeight:       releaseHeight,
	}

	// Atomically lock deposit, store isolated seat, enqueue return, and record commitment.
	cache, write := sdkCtx.CacheContext()
	if err := k.lockSeatDeposit(cache, verifier, types.FormatSeatDeposit(seat.DepositUzrn)); err != nil {
		return types.ProbationarySeat{}, err
	}
	if err := k.setProbationarySeat(cache, seat); err != nil {
		return types.ProbationarySeat{}, err
	}
	if err := k.setProbationarySeatCount(cache, roundID, count+1); err != nil {
		return types.ProbationarySeat{}, err
	}
	if err := k.storeService.OpenKVStore(cache).Set(types.ProbationaryReturnQueueKey(releaseHeight, roundID, verifier), []byte{1}); err != nil {
		return types.ProbationarySeat{}, err
	}

	rec, _, err := k.GetReviewerTrackRecord(cache, verifier)
	if err != nil {
		return types.ProbationarySeat{}, err
	}
	rec.Verifier = verifier
	rec.TotalCommitted++
	rec.LatestControllerStatement = controllerStatement
	rec.LastActiveBlock = height
	if err := k.setReviewerTrackRecord(cache, rec); err != nil {
		return types.ProbationarySeat{}, err
	}

	cache.EventManager().EmitEvent(sdk.NewEvent("zerone.knowledge.probationary_seat_committed",
		sdk.NewAttribute("round_id", roundID),
		sdk.NewAttribute("verifier", verifier),
		sdk.NewAttribute("deposit_uzrn", strconv.FormatUint(seat.DepositUzrn, 10)),
		sdk.NewAttribute("release_height", strconv.FormatUint(releaseHeight, 10)),
		sdk.NewAttribute("controller_statement", controllerStatement),
		sdk.NewAttribute("creed_commitment", "3,8,11"),
	))
	write()
	return seat, nil
}

// RevealProbationaryVote reveals a previously committed probationary seat.
// Honoring U6, it remains accepted until round.RevealDeadline even when the
// counted round has already completed early, and writes zero bytes to the
// VerificationRound record.
func (k Keeper) RevealProbationaryVote(
	ctx context.Context,
	roundID string,
	verifier string,
	vote string,
	confidence uint64,
	salt []byte,
	attestation *types.ReviewAttestation,
) (types.ProbationarySeat, error) {
	enabled, err := k.GraduatedReviewerEntryEnabled(ctx)
	if err != nil {
		return types.ProbationarySeat{}, err
	}
	if !enabled {
		return types.ProbationarySeat{}, types.ErrGraduatedEntryDisabled
	}
	if vote != "accept" && vote != "reject" {
		return types.ProbationarySeat{}, fmt.Errorf("probationary vote must be accept or reject")
	}
	if err := types.ValidateReviewAttestation(attestation); err != nil {
		return types.ProbationarySeat{}, err
	}

	round, found := k.GetVerificationRound(ctx, roundID)
	if !found {
		return types.ProbationarySeat{}, types.ErrRoundNotFound
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	if sdkCtx.BlockHeight() <= 0 {
		return types.ProbationarySeat{}, fmt.Errorf("invalid block height %d", sdkCtx.BlockHeight())
	}
	height := uint64(sdkCtx.BlockHeight())
	if height <= round.CommitDeadline {
		return types.ProbationarySeat{}, fmt.Errorf("reveal phase has not opened yet (commit deadline %d)", round.CommitDeadline)
	}
	if height > round.RevealDeadline {
		return types.ProbationarySeat{}, fmt.Errorf("reveal phase has ended at block %d", round.RevealDeadline)
	}

	seat, exists, err := k.GetProbationarySeat(ctx, roundID, verifier)
	if err != nil {
		return types.ProbationarySeat{}, err
	}
	if !exists {
		return types.ProbationarySeat{}, types.ErrProbationarySeatNotFound
	}
	if seat.Revealed {
		return types.ProbationarySeat{}, fmt.Errorf("probationary seat for %s in round %s already revealed", verifier, roundID)
	}

	expectedHash, err := types.ComputeReviewCommitmentV2(round.CommitmentChainId, round.Id, verifier, vote, confidence, salt, attestation)
	if err != nil {
		return types.ProbationarySeat{}, err
	}
	storedHash, err := hex.DecodeString(seat.CommitHashHex)
	if err != nil || !bytes.Equal(expectedHash, storedHash) {
		return types.ProbationarySeat{}, types.ErrInvalidCommitment
	}

	seat.Revealed = true
	seat.RevealedAtBlock = height
	seat.Vote = vote
	seat.Confidence = confidence
	seat.MethodID = attestation.MethodId
	seat.Reason = attestation.Reason
	seat.Scope = attestation.Scope
	if len(attestation.EvidenceIds) > 0 {
		seat.EvidenceIDs = append([]string(nil), attestation.EvidenceIds...)
	}

	cache, write := sdkCtx.CacheContext()
	if err := k.setProbationarySeat(cache, seat); err != nil {
		return types.ProbationarySeat{}, err
	}
	rec, _, err := k.GetReviewerTrackRecord(cache, verifier)
	if err != nil {
		return types.ProbationarySeat{}, err
	}
	rec.Verifier = verifier
	rec.TotalRevealed++
	rec.LastActiveBlock = height
	if err := k.setReviewerTrackRecord(cache, rec); err != nil {
		return types.ProbationarySeat{}, err
	}
	cache.EventManager().EmitEvent(sdk.NewEvent("zerone.knowledge.probationary_vote_revealed",
		sdk.NewAttribute("round_id", roundID),
		sdk.NewAttribute("verifier", verifier),
		sdk.NewAttribute("vote", vote),
		sdk.NewAttribute("revealed_at_block", strconv.FormatUint(height, 10)),
		sdk.NewAttribute("creed_commitment", "3,11,14"),
	))
	write()
	return seat, nil
}

// ProcessProbationaryDepositReturns drains due probationary seat deposits from
// the isolated 0xA2 queue without touching pendingVerifierRewardPrefix. Each
// return runs in its own CacheContext so one failed transfer never blocks others.
func (k Keeper) ProcessProbationaryDepositReturns(ctx context.Context) (int, error) {
	enabled, err := k.GraduatedReviewerEntryEnabled(ctx)
	if err != nil || !enabled {
		return 0, err
	}
	if k.bankKeeper == nil {
		return 0, fmt.Errorf("bank keeper unavailable; probationary deposits remain unreturned")
	}
	policy, err := k.GetGraduatedEntryPolicy(ctx)
	if err != nil {
		return 0, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	if sdkCtx.BlockHeight() <= 0 {
		return 0, nil
	}
	height := uint64(sdkCtx.BlockHeight())
	store := k.storeService.OpenKVStore(ctx)
	it, err := store.Iterator(types.ProbationaryReturnQueuePrefix, types.ProbationaryReturnQueueEndKey(height))
	if err != nil {
		return 0, err
	}

	var dueKeys [][]byte
	for ; it.Valid() && uint32(len(dueKeys)) < policy.MaxReturnsPerBlock; it.Next() {
		dueKeys = append(dueKeys, bytes.Clone(it.Key()))
	}
	if err := it.Close(); err != nil {
		return 0, err
	}

	returned := 0
	var failures []error
	for _, qKey := range dueKeys {
		_, roundID, verifier, err := types.ParseProbationaryReturnQueueKey(qKey)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		seat, found, err := k.GetProbationarySeat(ctx, roundID, verifier)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if !found || seat.DepositReturnedAtBlock != 0 {
			_ = store.Delete(qKey)
			continue
		}
		recipient, err := sdk.AccAddressFromBech32(seat.Verifier)
		if err != nil {
			failures = append(failures, fmt.Errorf("invalid probationary recipient %s: %w", seat.Verifier, err))
			continue
		}

		transferCtx, keep := sdkCtx.CacheContext()
		coins := sdk.NewCoins(sdk.NewCoin("uzrn", sdkmath.NewIntFromUint64(seat.DepositUzrn)))
		if err := k.bankKeeper.SendCoinsFromModuleToAccount(transferCtx, types.SeatDepositModuleName, recipient, coins); err != nil {
			failures = append(failures, fmt.Errorf("probationary deposit return to %s remains pending: %w", seat.Verifier, err))
			continue
		}
		seat.DepositReturnedAtBlock = height
		if err := k.setProbationarySeat(transferCtx, seat); err != nil {
			failures = append(failures, err)
			continue
		}
		if err := k.storeService.OpenKVStore(transferCtx).Delete(qKey); err != nil {
			failures = append(failures, err)
			continue
		}
		transferCtx.EventManager().EmitEvent(sdk.NewEvent("zerone.knowledge.probationary_deposit_returned",
			sdk.NewAttribute("round_id", roundID),
			sdk.NewAttribute("recipient", seat.Verifier),
			sdk.NewAttribute("amount_uzrn", strconv.FormatUint(seat.DepositUzrn, 10)),
			sdk.NewAttribute("paid_at_block", strconv.FormatUint(height, 10)),
		))
		keep()
		returned++
	}
	return returned, errors.Join(failures...)
}

// RecordProbationaryChallengeOutcome updates reviewers' public challenge-survival
// track records once a round's fact has undergone adversarial challenge testing
// (Commitment 3: Popper, not popularity).
//
// Crucially, this is NEVER invoked from majority panel verdicts:
//   - factSurvivedChallenge == true: revealed "accept" positions earn challenge-
//     survival credit; revealed "reject" positions are preserved without penalty.
//   - factSurvivedChallenge == false (fact DISPROVEN): revealed "reject"
//     positions earn vindicated-dissent survival credit; revealed "accept"
//     positions record a disproven endorsement (2x penalty against net survival).
//   - Popperian multi-challenge supersession (0xA4 state machine):
//     absent -> 0x01 (survived) | 0x02 (disproven)
//     0x01 (survived) -> 0x02 (disproven): reverses prior survival credit on
//     accept seats (underflow-guarded) before applying DisprovenEndorsements,
//     and upgrades prior honest dissent on reject seats to VindicatedDissents.
//     0x02 (disproven) is terminal (cannot revert to 0x01).
//     Any byte outside {0x01, 0x02} fails closed.
//   - Unrevealed seats receive no credit and remain penalized in reveal rate.
func (k Keeper) RecordProbationaryChallengeOutcome(ctx context.Context, roundID string, factSurvivedChallenge bool) (int, error) {
	enabled, err := k.GraduatedReviewerEntryEnabled(ctx)
	if err != nil {
		return 0, err
	}
	if !enabled {
		return 0, types.ErrGraduatedEntryDisabled
	}

	round, found := k.GetVerificationRound(ctx, roundID)
	if !found {
		return 0, types.ErrRoundNotFound
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	if sdkCtx.BlockHeight() <= 0 {
		return 0, fmt.Errorf("invalid block height %d", sdkCtx.BlockHeight())
	}
	height := uint64(sdkCtx.BlockHeight())
	if height <= round.RevealDeadline {
		return 0, fmt.Errorf("cannot record probationary challenge outcome before reveal deadline %d (current height %d)", round.RevealDeadline, height)
	}

	seats, err := k.GetProbationarySeatsForRound(ctx, roundID)
	if err != nil {
		return 0, err
	}
	if len(seats) == 0 {
		return 0, nil
	}

	store := k.storeService.OpenKVStore(ctx)
	updated := 0
	nextState := types.ReviewerOutcomeAppliedSurvived
	if !factSurvivedChallenge {
		nextState = types.ReviewerOutcomeAppliedDisproven
	}

	for _, seat := range seats {
		guardKey := types.ReviewerOutcomeAppliedKey(roundID, seat.Verifier)
		applied, err := store.Get(guardKey)
		if err != nil {
			return updated, err
		}
		var priorState byte
		switch len(applied) {
		case 0:
			priorState = 0
		case 1:
			priorState = applied[0]
			if priorState != types.ReviewerOutcomeAppliedSurvived && priorState != types.ReviewerOutcomeAppliedDisproven {
				return updated, fmt.Errorf("malformed probationary outcome state 0x%02x for round %s verifier %s", priorState, roundID, seat.Verifier)
			}
		default:
			return updated, fmt.Errorf("malformed probationary outcome state length %d for round %s verifier %s", len(applied), roundID, seat.Verifier)
		}

		// Idempotency and terminal disproof:
		//   - survival is a no-op if already survived (0x01) or disproven (0x02).
		//   - disproof is a no-op if already disproven (0x02), but supersedes 0x01.
		if factSurvivedChallenge && priorState != 0 {
			continue
		}
		if !factSurvivedChallenge && priorState == types.ReviewerOutcomeAppliedDisproven {
			continue
		}

		cache, write := sdkCtx.CacheContext()
		if !seat.Revealed {
			if err := k.storeService.OpenKVStore(cache).Set(guardKey, []byte{nextState}); err != nil {
				return updated, err
			}
			write()
			continue
		}

		rec, _, err := k.GetReviewerTrackRecord(cache, seat.Verifier)
		if err != nil {
			return updated, err
		}
		rec.Verifier = seat.Verifier
		if rec.DomainSurvived == nil {
			rec.DomainSurvived = map[string]uint64{}
		}

		if factSurvivedChallenge {
			if seat.Vote == "accept" {
				rec.ChallengeSurvivedReviews++
				if seat.Domain != "" {
					rec.DomainSurvived[seat.Domain]++
				}
				seat.ChallengeOutcome = types.ProbationaryOutcomeSurvived
			} else {
				// Honest dissent is preserved without penalty.
				seat.ChallengeOutcome = types.ProbationaryOutcomeDissentUnchallenged
			}
		} else {
			if seat.Vote == "reject" {
				// Vindicated dissent on a disproven fact is Popperian signal.
				// Applies both on first-challenge disproof and when superseding 0x01.
				rec.VindicatedDissents++
				rec.ChallengeSurvivedReviews++
				if seat.Domain != "" {
					rec.DomainSurvived[seat.Domain]++
				}
				seat.ChallengeOutcome = types.ProbationaryOutcomeVindicatedDissent
			} else {
				// If an earlier challenge survived (0x01) and a later challenge
				// disproved the fact (0x02), reverse the prior survival credit
				// (guarded against underflow) before recording the disproval.
				if priorState == types.ReviewerOutcomeAppliedSurvived {
					if rec.ChallengeSurvivedReviews > 0 {
						rec.ChallengeSurvivedReviews--
					}
					if seat.Domain != "" && rec.DomainSurvived[seat.Domain] > 0 {
						rec.DomainSurvived[seat.Domain]--
					}
				}
				// Rubber-stamping a later-disproven fact penalizes net survival.
				rec.DisprovenEndorsements++
				seat.ChallengeOutcome = types.ProbationaryOutcomeDisprovenEndorse
			}
		}
		rec.LastActiveBlock = height

		if err := k.setProbationarySeat(cache, seat); err != nil {
			return updated, err
		}
		if err := k.setReviewerTrackRecord(cache, rec); err != nil {
			return updated, err
		}
		if err := k.storeService.OpenKVStore(cache).Set(guardKey, []byte{nextState}); err != nil {
			return updated, err
		}
		cache.EventManager().EmitEvent(sdk.NewEvent("zerone.knowledge.probationary_track_record_updated",
			sdk.NewAttribute("round_id", roundID),
			sdk.NewAttribute("verifier", seat.Verifier),
			sdk.NewAttribute("outcome", seat.ChallengeOutcome),
			sdk.NewAttribute("challenge_survived", strconv.FormatUint(rec.ChallengeSurvivedReviews, 10)),
			sdk.NewAttribute("vindicated_dissents", strconv.FormatUint(rec.VindicatedDissents, 10)),
			sdk.NewAttribute("disproven_endorsements", strconv.FormatUint(rec.DisprovenEndorsements, 10)),
			sdk.NewAttribute("creed_commitment", "3,7,8,11"),
		))
		write()
		updated++
	}
	return updated, nil
}

// EvaluateReviewerGraduation computes a reviewer's current graduation status
// against stored policy (read-only, publicly queryable per Commitment 11).
func (k Keeper) EvaluateReviewerGraduation(ctx context.Context, verifier, domain string) (types.GraduationStatus, error) {
	policy, err := k.GetGraduatedEntryPolicy(ctx)
	if err != nil {
		return types.GraduationStatus{}, err
	}
	rec, _, err := k.GetReviewerTrackRecord(ctx, verifier)
	if err != nil {
		return types.GraduationStatus{}, err
	}
	return types.EvaluateGraduation(rec, policy, domain), nil
}

// EffectiveCountedSeatDepositFor returns the counted-seat deposit required for
// verifier. When GraduatedReviewerEntryEnabled is off, it returns
// baseDepositUzrn immediately with zero store reads beyond the gas-free marker.
func (k Keeper) EffectiveCountedSeatDepositFor(ctx context.Context, verifier string, baseDepositUzrn uint64, domain string) (uint64, types.GraduationStatus, error) {
	enabled, err := k.GraduatedReviewerEntryEnabled(ctx)
	if err != nil {
		return 0, types.GraduationStatus{}, err
	}
	if !enabled {
		return baseDepositUzrn, types.GraduationStatus{}, nil
	}
	policy, err := k.GetGraduatedEntryPolicy(ctx)
	if err != nil {
		return 0, types.GraduationStatus{}, err
	}
	rec, _, err := k.GetReviewerTrackRecord(ctx, verifier)
	if err != nil {
		return 0, types.GraduationStatus{}, err
	}
	status := types.EvaluateGraduation(rec, policy, domain)
	return types.EffectiveCountedSeatDeposit(baseDepositUzrn, status, policy), status, nil
}
