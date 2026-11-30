package keeper

import (
	"context"

	"github.com/zerone-chain/zerone/x/knowledge/types"
)

// roundsExecution carries entry-point marker snapshots by value. It is never
// stored on the wired Keeper or in context. Its methods shadow the standalone
// entry points, so loops, cached contexts and challenge paths cannot re-read a
// marker. Unchanged orchestration bodies retain their historical call spelling.
// With every flag false each changed leaf keeps its predecessor behaviour: the
// calibration and zero-floor leaves dispatch to their frozen legacy bodies, and
// the dormant-fact contest's leaves (the end of a challenge, a disproval, the
// citation credit of a new fact's relations) act as before.
type roundsExecution struct {
	Keeper
	calibrationSmoothing     bool
	zeroConfidenceFloor      bool
	dormantFactContest       bool
	canonicalDomainHardening bool
}

// selectRoundsExecution reads every marker the round and block paths use, once,
// before any write. It is the entry of BeginBlocker and of the standalone
// Keeper.CompleteRound and Keeper.AdvanceRoundPhases; a fault in any marker is
// returned before anything is written.
func (k Keeper) selectRoundsExecution(ctx context.Context) (roundsExecution, error) {
	calibration, err := k.CalibrationSmoothingEnabled(ctx)
	if err != nil {
		return roundsExecution{}, err
	}
	floor, err := k.ZeroConfidenceFloorEnabled(ctx)
	if err != nil {
		return roundsExecution{}, err
	}
	// The dormant-fact contest decides whether the end of a challenge may
	// restore and credit its target, whether a second disproval of a fact is
	// skipped, and whether a contradiction feeds a dormant target
	// (dormant_fact_contest.go).
	dormant, err := k.DormantFactContestEnabled(ctx)
	if err != nil {
		return roundsExecution{}, err
	}
	domainHardening, err := k.CanonicalDomainHardeningEnabled(ctx)
	if err != nil {
		return roundsExecution{}, err
	}
	return roundsExecution{
		Keeper:                   k,
		calibrationSmoothing:     calibration,
		zeroConfidenceFloor:      floor,
		dormantFactContest:       dormant,
		canonicalDomainHardening: domainHardening,
	}, nil
}

// CompleteRound is also a standalone entry point. Block processing instead
// calls roundsExecution.CompleteRound with the already-selected booleans.
func (k Keeper) CompleteRound(ctx context.Context, round *types.VerificationRound, result *VerificationResult) error {
	execution, err := k.selectRoundsExecution(ctx)
	if err != nil {
		return err
	}
	return execution.CompleteRound(ctx, round, result)
}

func (k Keeper) AdvanceRoundPhases(ctx context.Context) error {
	execution, err := k.selectRoundsExecution(ctx)
	if err != nil {
		return err
	}
	return execution.AdvanceRoundPhases(ctx)
}

func (k Keeper) AdvanceConfidence(ctx context.Context) error {
	enabled, err := k.ZeroConfidenceFloorEnabled(ctx)
	if err != nil {
		return err
	}
	return (roundsExecution{Keeper: k, zeroConfidenceFloor: enabled}).AdvanceConfidence(ctx)
}

func (k roundsExecution) AdvanceConfidence(ctx context.Context) error {
	if !k.zeroConfidenceFloor {
		return k.advanceConfidenceLegacy(ctx)
	}
	return k.advanceConfidenceWithZeroFloor(ctx)
}

func (k Keeper) RecordSubmissionOutcome(ctx context.Context, submitter, methodID string, verdict types.Verdict) error {
	enabled, err := k.CalibrationSmoothingEnabled(ctx)
	if err != nil {
		return err
	}
	return (roundsExecution{Keeper: k, calibrationSmoothing: enabled}).RecordSubmissionOutcome(ctx, submitter, methodID, verdict)
}

func (k Keeper) RecordCorroborationForSubmitter(ctx context.Context, submitter, methodID string) error {
	enabled, err := k.CalibrationSmoothingEnabled(ctx)
	if err != nil {
		return err
	}
	return (roundsExecution{Keeper: k, calibrationSmoothing: enabled}).RecordCorroborationForSubmitter(ctx, submitter, methodID)
}

func (k Keeper) RecordDisprovalForSubmitter(ctx context.Context, submitter, methodID string) error {
	enabled, err := k.CalibrationSmoothingEnabled(ctx)
	if err != nil {
		return err
	}
	return (roundsExecution{Keeper: k, calibrationSmoothing: enabled}).RecordDisprovalForSubmitter(ctx, submitter, methodID)
}

func (k Keeper) RecordChallengeOutcome(ctx context.Context, challenger string, succeeded bool) error {
	enabled, err := k.CalibrationSmoothingEnabled(ctx)
	if err != nil {
		return err
	}
	return (roundsExecution{Keeper: k, calibrationSmoothing: enabled}).RecordChallengeOutcome(ctx, challenger, succeeded)
}
