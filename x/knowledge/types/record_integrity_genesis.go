package types

import "fmt"

// ValidateGenesisRounds checks both retained primary-round classes. Legacy
// records remain scheme 0; enabling a native/imported genesis does not upgrade
// their payload, review confidence or historical payment representation.
func ValidateGenesisRounds(gs *GenesisState) error {
	if gs.ClaimIntegrityEnabled && !gs.FundSettlementEnabled {
		return fmt.Errorf("claim integrity requires fund settlement")
	}
	if gs.FundSettlementEnabled && !gs.ClaimRecordsEnabled {
		return fmt.Errorf("fund settlement requires claim records")
	}
	if gs.ClaimRecordsEnabled && !gs.ReviewNeutralityEnabled {
		return fmt.Errorf("claim records requires review neutrality")
	}
	if gs.ReviewNeutralityEnabled && !gs.RecordIntegrityEnabled {
		return fmt.Errorf("review neutrality requires record integrity")
	}
	claims := make(map[string]*Claim, len(gs.PendingClaims))
	for _, claim := range gs.PendingClaims {
		if claim == nil || claim.Id == "" {
			return fmt.Errorf("genesis claim requires nonempty identity")
		}
		if _, exists := claims[claim.Id]; exists {
			return fmt.Errorf("duplicate claim ID: %s", claim.Id)
		}
		if err := ValidateReviewPolicyVersion(claim.ReviewPolicyVersion, gs.ReviewNeutralityEnabled); err != nil {
			return err
		}
		if err := ValidateClaimFundingTerms(claim, gs.FundSettlementEnabled); err != nil {
			return err
		}
		claims[claim.Id] = claim
	}
	seen := make(map[string]*VerificationRound, len(gs.ActiveRounds)+len(gs.CompletedRounds))
	counts := make(map[string]int)
	for _, group := range []struct {
		rounds   []*VerificationRound
		terminal bool
	}{{gs.ActiveRounds, false}, {gs.CompletedRounds, true}} {
		for _, round := range group.rounds {
			if err := ValidateVerificationRoundRecordWithGraduation(round, gs.RecordIntegrityEnabled, true); err != nil {
				return err
			}
			if seen[round.Id] != nil {
				return fmt.Errorf("duplicate verification round ID: %s", round.Id)
			}
			if err := ValidateReviewPolicyVersion(round.ReviewPolicyVersion, gs.ReviewNeutralityEnabled); err != nil {
				return err
			}
			seen[round.Id] = round
			counts[round.ClaimId]++
			terminal := round.Phase == VerificationPhase_VERIFICATION_PHASE_COMPLETE || round.Phase == VerificationPhase_VERIFICATION_PHASE_EXPIRED
			if terminal != group.terminal {
				return fmt.Errorf("genesis round %s is in wrong active/completed collection", round.Id)
			}
			if claim := claims[round.ClaimId]; claim != nil && claim.ReviewPolicyVersion != round.ReviewPolicyVersion {
				return fmt.Errorf("genesis claim/round review policy mismatch")
			}
			if claims[round.ClaimId] == nil {
				return fmt.Errorf("genesis round %s references missing claim %s", round.Id, round.ClaimId)
			}
			if err := ValidateClaimFundingRoundWithGraduation(claims[round.ClaimId], round, true); err != nil {
				return err
			}
		}
	}
	// Old exports omitted terminal rounds. An absent legacy reverse reference
	// remains unknown history; never synthesize that missing record. If the round
	// is supplied, its primary claim identity must agree with the claim pointer.
	for _, claim := range claims {
		round := seen[claim.VerificationRoundId]
		if claim.FundingTerms != nil && (claim.VerificationRoundId == "" || round == nil || counts[claim.Id] != 1) {
			return fmt.Errorf("funded genesis claim requires exactly one selected retained round")
		}
		if counts[claim.Id] > 1 && round == nil {
			return fmt.Errorf("multiple genesis rounds require an explicit selected round for claim %s", claim.Id)
		}
		if claim.VerificationRoundId == "" || round == nil {
			continue
		}
		if round.ClaimId != claim.Id {
			return fmt.Errorf("genesis claim/round reference mismatch")
		}
	}
	return nil
}
