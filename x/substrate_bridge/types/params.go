package types

import (
	"fmt"

	sdkmath "cosmossdk.io/math"
)

const (
	// MaxSafeWindowBlocks bounds block-window parameters well below uint64
	// wraparound (~8 years at 2.5s blocks) so height + window cannot overflow.
	MaxSafeWindowBlocks uint64 = 100_000_000

	// MaxSafePendingClaimsPerAttestation bounds max_pending_claims_per_attestation
	// so count * 10000 fits in uint32 without wraparound in settlement ratio math
	// (math.MaxUint32 / 10000 = 429496).
	MaxSafePendingClaimsPerAttestation uint32 = 429_496
)

func DefaultParams() *Params {
	return &Params{
		MaxPendingClaimsPerAttestation:    100_000,
		PerPendingClaimBondUzrn:           "222",
		AttestationMinBondUzrn:            "222000",
		MaxPendingWindowBlocks:            6_220_800, // ~6 months at 2.5s blocks
		PendingClaimRejectionThresholdBps: 5000,
		MinVerifiedRatioForSettleBps:      1000,
		LineageShareBps:                   3000,
		DecayBpsPerHop:                    3000,
		MaxPropagationDepth:               5,
		MinPropagationUzrn:                "1000",
		SelfCitationCapBps:                5000,
		// ~1 day at 2.521s blocks — matches x/knowledge ChallengeDurationBlocks.
		WitnessRewardChallengeWindowBlocks: 34_272,
	}
}

func (p *Params) Validate() error {
	if p == nil {
		return fmt.Errorf("params must not be nil")
	}
	if p.MaxPendingClaimsPerAttestation == 0 {
		return fmt.Errorf("max_pending_claims_per_attestation must be > 0")
	}
	if p.PendingClaimRejectionThresholdBps == 0 || p.PendingClaimRejectionThresholdBps > 10000 {
		return fmt.Errorf("pending_claim_rejection_threshold_bps must be in (0, 10000]")
	}
	if p.MinVerifiedRatioForSettleBps > 10000 {
		return fmt.Errorf("min_verified_ratio_for_settle_bps must be in [0, 10000]")
	}
	if p.LineageShareBps > 10000 {
		return fmt.Errorf("lineage_share_bps must be in [0, 10000]")
	}
	if p.DecayBpsPerHop > 10000 {
		return fmt.Errorf("decay_bps_per_hop must be in [0, 10000]")
	}
	if p.MaxPropagationDepth == 0 || p.MaxPropagationDepth > 20 {
		return fmt.Errorf("max_propagation_depth must be in [1, 20]")
	}
	if p.SelfCitationCapBps > 10000 {
		return fmt.Errorf("self_citation_cap_bps must be in [0, 10000]")
	}
	return nil
}

// ValidateStrict enforces the v3 default-off parameter bounds on top of
// Validate: canonical non-negative decimal integer amounts, safe pending-claim
// ceiling, and overflow-safe block windows. Legacy Validate stays unchanged
// when the canonical bridge hardening marker (0x92) is off.
func (p *Params) ValidateStrict() error {
	if err := p.Validate(); err != nil {
		return err
	}
	if p.MaxPendingClaimsPerAttestation > MaxSafePendingClaimsPerAttestation {
		return fmt.Errorf("max_pending_claims_per_attestation must be <= %d", MaxSafePendingClaimsPerAttestation)
	}
	if p.MaxPendingWindowBlocks == 0 || p.MaxPendingWindowBlocks > MaxSafeWindowBlocks {
		return fmt.Errorf("max_pending_window_blocks must be in (0, %d]", MaxSafeWindowBlocks)
	}
	if p.WitnessRewardChallengeWindowBlocks > MaxSafeWindowBlocks {
		return fmt.Errorf("witness_reward_challenge_window_blocks must be <= %d", MaxSafeWindowBlocks)
	}
	if err := validateCanonicalNonNegDecInt("attestation_min_bond_uzrn", p.AttestationMinBondUzrn); err != nil {
		return err
	}
	if err := validateCanonicalNonNegDecInt("per_pending_claim_bond_uzrn", p.PerPendingClaimBondUzrn); err != nil {
		return err
	}
	if err := validateCanonicalNonNegDecInt("min_propagation_uzrn", p.MinPropagationUzrn); err != nil {
		return err
	}
	return nil
}

func validateCanonicalNonNegDecInt(name, raw string) error {
	if raw == "" {
		return fmt.Errorf("%s must not be empty", name)
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return fmt.Errorf("%s must be a canonical non-negative base-10 integer", name)
		}
	}
	v, ok := sdkmath.NewIntFromString(raw)
	if !ok || v.IsNegative() || v.String() != raw {
		return fmt.Errorf("%s must be a canonical non-negative base-10 integer within sdk.Int range", name)
	}
	return nil
}
