package keeper

import (
	"context"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/zerone-chain/zerone/x/substrate_bridge/types"
)

// BeginBlocker scans AWAITING_RESOLUTION attestations and:
//   - times out any older than Params.MaxPendingWindowBlocks (settle-as-PARTIAL or REJECTED)
//   - drains READY attestations into SETTLED (called from settlement engine,
//     but BeginBlocker also pulls them in case OnClaimResolved didn't fire
//     for the last pending claim).
func (k Keeper) BeginBlocker(ctx context.Context) error {
	canonicalHardening, err := k.CanonicalBridgeHardeningEnabled(ctx)
	if err != nil {
		return err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)

	// Select the cited-reward escrow repair once, before any begin-block write,
	// for both settlement and the escrow sweep. The reader is gas-free; a
	// malformed or unreadable marker wraps activation.ErrMarkerFault and is
	// returned, never read as off.
	citedRewardEscrow, err := k.CitedRewardEscrowEnabled(ctx)
	if err != nil {
		return err
	}

	// Fail closed while enforcement is unarmed. Every mint path — settlement
	// (SettleAttestation) and witness-reward release (SweepWitnessRewards) —
	// is reached only from here, and each authorizes a mint by consulting the
	// 0x8E source index. On a plan-less restart the substrate-dedupe-v1 handler
	// has not run, so that index is empty and unarmed: a pre-existing in-flight
	// attestation whose already-settled twin minted before the index existed
	// would find its source "free" and mint a second time. Deferring settlement
	// (rather than zeroing rewards) leaves the attestations in flight, losing
	// nothing; the handler seeds the index + arms, and the very next block
	// settles them correctly — the seeded holder suppresses the duplicate. A
	// fresh chain is always armed before anything can settle, because the only
	// creator of attestations, SubmitExternalAttestation, arms on its first call.
	if !k.IsDedupeArmed(ctx) {
		return nil
	}

	var currentHeight uint64
	if canonicalHardening {
		if h := sdkCtx.BlockHeight(); h > 0 {
			currentHeight = uint64(h)
		}
	} else {
		currentHeight = uint64(sdkCtx.BlockHeight())
	}
	params := k.GetParams(ctx)

	// Timeout scan.
	var timedOut []string
	k.IterateAttestationsByStatus(ctx, types.AttestationStatus_ATTESTATION_STATUS_AWAITING_RESOLUTION, func(id string) bool {
		att, found := k.GetAttestation(ctx, id)
		if !found {
			return false
		}
		var timedOutNow bool
		if canonicalHardening {
			timedOutNow = currentHeight >= att.SubmittedAtBlock &&
				currentHeight-att.SubmittedAtBlock >= params.MaxPendingWindowBlocks
		} else {
			timedOutNow = currentHeight-att.SubmittedAtBlock >= params.MaxPendingWindowBlocks
		}
		if timedOutNow {
			timedOut = append(timedOut, id)
		}
		return false
	})
	for _, id := range timedOut {
		if err := k.settleAttestation(ctx, id, citedRewardEscrow, canonicalHardening); err != nil {
			k.Logger(sdkCtx).Error("timeout-settle failed", "attestation_id", id, "err", err)
		}
	}

	// READY drain.
	var ready []string
	k.IterateAttestationsByStatus(ctx, types.AttestationStatus_ATTESTATION_STATUS_READY, func(id string) bool {
		ready = append(ready, id)
		return false
	})
	for _, id := range ready {
		if err := k.settleAttestation(ctx, id, citedRewardEscrow, canonicalHardening); err != nil {
			k.Logger(sdkCtx).Error("ready-settle failed", "attestation_id", id, "err", err)
		}
	}

	// Witness-reward escrows whose challenge window closed.
	k.sweepWitnessRewards(ctx, citedRewardEscrow, canonicalHardening)

	return nil
}
