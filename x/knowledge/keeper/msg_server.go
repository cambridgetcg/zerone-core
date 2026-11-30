package keeper

import (
	"context"
	"fmt"
	"math/big"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/zerone-chain/zerone/x/knowledge/types"
)

type msgServer struct {
	keeper Keeper
	types.UnimplementedMsgServer
}

// NewMsgServerImpl returns a types.MsgServer backed by the given Keeper.
func NewMsgServerImpl(keeper Keeper) types.MsgServer {
	return &msgServer{keeper: keeper}
}

// ─── Core PoT handlers ──────────────────────────────────────────────────────

func (m *msgServer) SubmitClaim(ctx context.Context, msg *types.MsgSubmitClaim) (*types.MsgSubmitClaimResponse, error) {
	if msg == nil {
		return nil, fmt.Errorf("claim is required")
	}
	enabled, err := m.keeper.RecordIntegrityEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if !enabled {
		if msg.MethodId != "" || msg.ReasoningTrace != "" {
			return nil, fmt.Errorf("claim method and reasoning require record-integrity activation")
		}
		return m.submitClaim(ctx, msg, false)
	}
	cache, commit := sdk.UnwrapSDKContext(ctx).CacheContext()
	response, err := m.submitClaim(cache, msg, true)
	if err != nil {
		return nil, err
	}
	commit()
	return response, nil
}

func (m *msgServer) submitClaim(ctx context.Context, msg *types.MsgSubmitClaim, recordIntegrityEnabled bool) (*types.MsgSubmitClaimResponse, error) {
	reviewPolicy, err := m.keeper.reviewPolicyAtAdmission(ctx)
	if err != nil {
		return nil, err
	}
	if reviewPolicy == 1 && msg.Sponsored {
		return nil, fmt.Errorf("automatic bootstrap sponsorship is retired; submit a self-funded review")
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())
	// With claim integrity on, an index entry blocks only while the record it
	// names is live or standing (plan §5.4), and the canonical form is v2,
	// derived from the structure alone (plan Task 9).
	integrity, err := m.keeper.ClaimIntegrityEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if recordIntegrityEnabled {
		if err := m.keeper.validateClaimRecordInput(ctx, msg, integrity); err != nil {
			return nil, err
		}
	}
	// With claim integrity on, a claim carries no CONTRADICTS relation
	// (disputes go through MsgSubmitContradiction), and only an attribution
	// may carry the attribution template (review G2: SEC-2, F5, SEC-4).
	if integrity {
		if err := refuseClaimContradictsRelation(msg.Relations); err != nil {
			return nil, err
		}
		var attribution *types.ClaimStructure
		if msg.ClaimType == types.ClaimType_CLAIM_TYPE_RELATION {
			attribution = msg.Structure
		}
		if err := refuseReservedAttributionText("claim text", msg.Domain, msg.FactContent, attribution); err != nil {
			return nil, err
		}
	}

	params, err := m.keeper.GetParams(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get params: %w", err)
	}

	// Validate text length
	textLen := uint64(len(msg.FactContent))
	if textLen < params.MinClaimTextLength {
		return nil, fmt.Errorf("claim text too short: %d < %d", textLen, params.MinClaimTextLength)
	}
	if textLen > params.MaxClaimTextLength {
		return nil, fmt.Errorf("claim text too long: %d > %d", textLen, params.MaxClaimTextLength)
	}

	// Validate domain exists
	if msg.Domain != "" {
		if _, found := m.keeper.GetDomain(ctx, msg.Domain); !found {
			return nil, fmt.Errorf("domain %s does not exist", msg.Domain)
		}
	}

	// partnership_id retired with x/partnerships (slim cut): the wire slot is
	// kept for compatibility but claims may no longer assert an unverifiable
	// partnership. Collaborative splits live on the agenttool layer.
	if msg.PartnershipId != "" {
		return nil, types.ErrInvalidPartnership.Wrap("partnerships retired: collaborative reward splits live on the agenttool layer")
	}

	// Validate review fee
	stakeAmt, ok := new(big.Int).SetString(msg.Stake, 10)
	if !ok || stakeAmt.Sign() <= 0 {
		return nil, fmt.Errorf("invalid review fee amount: %s", msg.Stake)
	}
	if recordIntegrityEnabled && !stakeAmt.IsUint64() {
		return nil, fmt.Errorf("review fee exceeds supported uint64 accounting range")
	}
	effectiveMinFee := m.keeper.GetEffectiveMinReviewFee(ctx)
	minFee, _ := new(big.Int).SetString(effectiveMinFee, 10)
	if minFee != nil && stakeAmt.Cmp(minFee) < 0 {
		// Teach, don't just reject: the effective minimum is the base param
		// scaled by network pacing, which is invisible in `q knowledge params`.
		// Deliberately READ-FREE: this branch must not add gas-metered state
		// reads vs the old binary (failed-tx GasUsed enters LastResultsHash),
		// so the explanation uses only values already in hand.
		explain := "see: zeroned q knowledge effective-fees"
		if effectiveMinFee != params.MinReviewFee {
			explain = fmt.Sprintf("base param %suzrn raised by network pacing — the network is throttling new claims; %s",
				params.MinReviewFee, explain)
		}
		return nil, fmt.Errorf("review fee %suzrn below minimum %suzrn (effective; %s)", msg.Stake, effectiveMinFee, explain)
	}

	// Validate typed relations — target facts must exist
	for _, rel := range msg.Relations {
		if rel.Relation == types.RelationType_RELATION_TYPE_UNSPECIFIED {
			return nil, fmt.Errorf("relation type must be specified")
		}
		target, found := m.keeper.GetFact(ctx, rel.TargetFactId)
		if !found {
			return nil, fmt.Errorf("relation target fact %s not found", rel.TargetFactId)
		}
		if err := errIfConjectureCitation(target); err != nil {
			return nil, err
		}
	}

	// Same wall for untyped references. computeProvenance reads References
	// and Relations alike, so a conjecture reachable through either one is a
	// conjecture in the proof chain.
	for _, ref := range msg.References {
		if ref == "" {
			continue
		}
		if target, found := m.keeper.GetFact(ctx, ref); found {
			if err := errIfConjectureCitation(target); err != nil {
				return nil, err
			}
		}
	}

	// Validate structure if provided
	if msg.Structure != nil {
		if msg.Structure.Subject == "" {
			return nil, fmt.Errorf("claim structure: subject is required when structure is provided")
		}
		if msg.Structure.Predicate == "" {
			return nil, fmt.Errorf("claim structure: predicate is required when structure is provided")
		}
		if len(msg.Structure.Tags) > 10 {
			return nil, fmt.Errorf("claim structure: max 10 tags allowed")
		}
		for _, tag := range msg.Structure.Tags {
			if len(tag) > 50 {
				return nil, fmt.Errorf("claim structure: tag too long (max 50 chars): %s", tag)
			}
		}
	}

	// Auto-derive or normalize canonical form. With claim integrity on it is
	// always the v2 form of the structure: validateClaimRecordInput has refused
	// a declared form that differs from it or has no structure to derive from.
	canonicalForm := msg.CanonicalForm
	if integrity {
		canonicalForm = ""
		if msg.Structure != nil {
			canonicalForm = types.BuildCanonicalFormV2(msg.ClaimType, msg.Structure, msg.Domain)
		}
	} else if canonicalForm == "" && msg.Structure != nil {
		canonicalForm = types.BuildCanonicalForm(msg.ClaimType, msg.Structure, msg.Domain)
	}
	var canonicalHash string
	if canonicalForm != "" {
		if !integrity {
			canonicalForm = types.NormalizeCanonicalForm(canonicalForm)
		}
		canonicalHash = types.HashCanonicalForm(canonicalForm)

		// Dedup against canonical hash (stronger than content_hash)
		if integrity {
			blocker, err := m.keeper.blockingDuplicate(ctx, types.CanonicalHashKey(canonicalHash))
			if err != nil {
				return nil, err
			}
			if blocker != nil {
				return nil, fmt.Errorf("canonical duplicate: matches existing claim %s", blocker)
			}
		} else if existingID, exists := m.keeper.GetClaimByCanonicalHash(ctx, canonicalHash); exists {
			return nil, fmt.Errorf("canonical duplicate: matches existing claim %s", existingID)
		}
	}

	// Check content hash dedup
	contentHash := ComputeClaimContentHash(msg.FactContent, msg.Domain)
	if integrity {
		blocker, err := m.keeper.blockingDuplicate(ctx, types.ContentHashKey(contentHash))
		if err != nil {
			return nil, err
		}
		if blocker != nil {
			return nil, fmt.Errorf("duplicate claim: content hash matches existing claim %s", blocker)
		}
	} else if existingID, exists := m.keeper.GetClaimByContentHash(ctx, contentHash); exists {
		return nil, fmt.Errorf("duplicate claim: content hash matches existing claim %s", existingID)
	}

	// Subject-based dedup warning (structured claims only)
	if msg.Structure != nil && msg.Structure.Subject != "" {
		if existingFactID := m.keeper.FindFactBySubjectPredicate(ctx, msg.Domain, msg.Structure.Subject, msg.Structure.Predicate); existingFactID != "" {
			sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
				"zerone.knowledge.duplicate_subject_warning",
				sdk.NewAttribute("existing_fact_id", existingFactID),
				sdk.NewAttribute("subject", msg.Structure.Subject),
			))
		}
	}

	// Adaptive cooldown check (R29-6)
	effectiveCooldown := m.keeper.GetEffectiveCooldown(ctx, msg.Domain)
	if effectiveCooldown > 0 {
		lastClaimHeight := m.keeper.GetLastClaimHeight(ctx, msg.Submitter)
		if lastClaimHeight > 0 && height-lastClaimHeight < effectiveCooldown {
			return nil, fmt.Errorf("claim cooldown active: %d blocks remaining (effective cooldown: %d)",
				effectiveCooldown-(height-lastClaimHeight), effectiveCooldown)
		}
	}

	// Collect non-refundable review fee and distribute immediately via revenue split.
	sponsored := msg.Sponsored
	feeAmount := stakeAmt.Uint64()

	if m.keeper.bankKeeper != nil {
		feeCoins := sdk.NewCoins(sdk.NewCoin("uzrn", sdkmath.NewIntFromBigInt(stakeAmt)))

		if sponsored {
			// ─── Bootstrap fund sponsored path (R19-7) ──────────────────────
			if err := m.keeper.validateAndPayFromBootstrapFund(ctx, msg.Submitter, stakeAmt, feeCoins, params); err != nil {
				return nil, err
			}
		} else {
			// ─── Normal path: submitter pays fee directly ───────────────────
			submitterAddr, err := sdk.AccAddressFromBech32(msg.Submitter)
			if err != nil {
				return nil, fmt.Errorf("invalid submitter address: %w", err)
			}
			if err := m.keeper.bankKeeper.SendCoinsFromAccountToModule(ctx, submitterAddr, types.ModuleName, feeCoins); err != nil {
				return nil, fmt.Errorf("failed to collect review fee: %w", err)
			}
		}

		// Distribute fee via revenue split (same path regardless of who paid)
		if err := m.keeper.distributeReviewFee(ctx, feeAmount); err != nil {
			if recordIntegrityEnabled {
				return nil, fmt.Errorf("failed to distribute review fee: %w", err)
			}
			m.keeper.Logger(ctx).Error("failed to distribute review fee", "error", err)
		}
	}

	// Generate claim ID
	claimID := GenerateClaimID(msg.Submitter, contentHash, height)

	// Default unspecified to assertion (backward compat)
	claimType := msg.ClaimType
	if claimType == types.ClaimType_CLAIM_TYPE_UNSPECIFIED {
		claimType = types.ClaimType_CLAIM_TYPE_ASSERTION
	}

	claim := &types.Claim{
		ReviewPolicyVersion: reviewPolicy,
		Id:                  claimID,
		FactContent:         msg.FactContent,
		Domain:              msg.Domain,
		Category:            msg.Category,
		Submitter:           msg.Submitter,
		SubmittedAtBlock:    height,
		Status:              types.ClaimStatus_CLAIM_STATUS_PENDING,
		References:          msg.References,
		Stake:               msg.Stake,
		PartnershipId:       msg.PartnershipId,
		ContentHash:         contentHash,
		ClaimType:           claimType,
		Relations:           msg.Relations,
		Structure:           msg.Structure,
		CanonicalForm:       canonicalForm,
		CanonicalHash:       canonicalHash,
	}
	if recordIntegrityEnabled {
		claim.MethodId = msg.MethodId
		claim.ReasoningTrace = msg.ReasoningTrace
	}

	if err := m.keeper.setClaimFundingTerms(ctx, claim, types.ClaimFundingKind_CLAIM_FUNDING_KIND_REVIEW_FEE); err != nil {
		return nil, err
	}
	if err := m.keeper.SetClaim(ctx, claim); err != nil {
		return nil, err
	}

	// Record last claim height for adaptive cooldown (R29-6)
	m.keeper.SetLastClaimHeight(ctx, msg.Submitter, height)

	// Contradiction detection: auto-mark target facts as CONTESTED. With claim
	// integrity on, admission changes no fact: a claim carrying CONTRADICTS was
	// refused above (review G2), and one admitted before activation contests
	// its targets only once accepted (plan §5.2, Task 12; contestAcceptedTargets).
	if !integrity {
		for _, rel := range msg.Relations {
			if rel.Relation == types.RelationType_RELATION_TYPE_CONTRADICTS {
				targetFact, found := m.keeper.GetFact(ctx, rel.TargetFactId)
				if found && (targetFact.Status == types.FactStatus_FACT_STATUS_VERIFIED ||
					targetFact.Status == types.FactStatus_FACT_STATUS_ACTIVE) {
					targetFact.Status = types.FactStatus_FACT_STATUS_CONTESTED
					_ = m.keeper.SetFact(ctx, targetFact)
				}
			}
		}
	}

	// Create verification round
	if _, err := m.keeper.CreateVerificationRound(ctx, claim); err != nil {
		return nil, fmt.Errorf("failed to create verification round: %w", err)
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.submit_claim",
			sdk.NewAttribute("claim_id", claimID),
			sdk.NewAttribute("submitter", msg.Submitter),
			sdk.NewAttribute("domain", msg.Domain),
			sdk.NewAttribute("review_fee", msg.Stake),
			sdk.NewAttribute("content_hash", contentHash),
			sdk.NewAttribute("claim_type", claimType.String()),
			sdk.NewAttribute("sponsored", fmt.Sprintf("%t", sponsored)),
		),
	)
	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.review_fee_distributed",
			sdk.NewAttribute("claim_id", claimID),
			sdk.NewAttribute("fee_amount", msg.Stake),
			sdk.NewAttribute("verifier_pool", fmt.Sprintf("%d", verifierPoolFromFee(feeAmount))),
			sdk.NewAttribute("protocol", fmt.Sprintf("%d", safeMulDiv(feeAmount, reviewFeeProtocolBps, 1_000_000))),
			sdk.NewAttribute("development", fmt.Sprintf("%d", safeMulDiv(feeAmount, reviewFeeDevelopmentBps, 1_000_000))),
			sdk.NewAttribute("research", fmt.Sprintf("%d", feeAmount-verifierPoolFromFee(feeAmount)-safeMulDiv(feeAmount, reviewFeeProtocolBps, 1_000_000)-safeMulDiv(feeAmount, reviewFeeDevelopmentBps, 1_000_000))),
		),
	)

	// K-alpha: the submitter now holds an open pending pair — fee paid,
	// verdict owed. ORDINAL: the pair is a counter ("not yet adjudicated"),
	// never summed into recognized totals. It settles with a pending_settle
	// edge on every terminal close: CompleteRound for aggregated verdicts,
	// inconclusive included (K-2), and AdvanceRoundPhases when the round
	// expires with too few reveals — the one terminal close outside
	// CompleteRound.
	emitKarmaEdgeState(sdkCtx, "pending_open", karmaEdgeStateOrdinal, msg.Submitter, "", claimID, msg.Domain)

	if sponsored {
		addressCount := m.keeper.GetBootstrapClaimCount(ctx, msg.Submitter)
		fundBalance := m.keeper.GetBootstrapFundBalance(ctx)
		sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
			"zerone.knowledge.bootstrap_sponsored",
			sdk.NewAttribute("claim_id", claimID),
			sdk.NewAttribute("submitter", msg.Submitter),
			sdk.NewAttribute("fee_amount", msg.Stake),
			sdk.NewAttribute("fund_balance_after", fundBalance.Amount.String()),
			sdk.NewAttribute("address_claims_used", fmt.Sprintf("%d", addressCount)),
		))
	}

	return &types.MsgSubmitClaimResponse{ClaimId: claimID}, nil
}

func (m *msgServer) SubmitCommitment(ctx context.Context, msg *types.MsgSubmitCommitment) (*types.MsgSubmitCommitmentResponse, error) {
	if msg == nil {
		return nil, fmt.Errorf("commitment is required")
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())

	round, found := m.keeper.GetVerificationRound(ctx, msg.RoundId)
	if !found {
		return nil, fmt.Errorf("verification round %s not found", msg.RoundId)
	}
	reviewPolicy, err := m.keeper.reviewPolicyForRound(ctx, round)
	if err != nil {
		return nil, err
	}
	if round.CommitmentScheme == types.CommitmentSchemeReviewV2 && len(msg.ProtoReflect().GetUnknown()) != 0 {
		return nil, fmt.Errorf("unsupported commitment message fields")
	}

	// Validate phase
	if round.Phase != types.VerificationPhase_VERIFICATION_PHASE_COMMIT {
		return nil, fmt.Errorf("round %s is not in COMMIT phase (current: %s)", msg.RoundId, round.Phase)
	}

	// Check deadline
	if height > round.CommitDeadline {
		return nil, fmt.Errorf("commit phase has ended at block %d", round.CommitDeadline)
	}

	// Commit-seat backstop (K-alpha): StoreCommitmentInRound appends without
	// bound, so a per-round ceiling keeps state growth and every downstream
	// per-round loop bounded. The ceiling is a constant far above any quorum
	// — deliberately NOT the design §2.6 tight MaxVerifiers cap, which
	// cannot ship before C-2's seat bonds: seats are free to hold (the
	// 100-ZRN gate below is a recyclable balance snapshot), so a tight cap
	// would let MaxVerifiers addresses fill every seat the block a round
	// opens, never reveal, and expire every claim INCONCLUSIVE — total
	// exclusion that does not exist today. See CommitSeatHardCap in
	// types/validate.go. The vote-extension writer is bounded separately by
	// VRF selection over the validator set (app/abci.go) and is not gated
	// here. A const costs no Params decode on this hot path.
	if len(round.Commits) >= types.CommitSeatHardCap {
		return nil, types.ErrRoundSeatsFull.Wrapf(
			"round %s has %d of %d commit seats filled", msg.RoundId, len(round.Commits), types.CommitSeatHardCap)
	}

	// Verifier minimum balance gate (stopgap until full qualification module)
	if m.keeper.bankKeeper != nil {
		verifierAddr, err := sdk.AccAddressFromBech32(msg.Verifier)
		if err != nil {
			return nil, fmt.Errorf("invalid verifier address: %w", err)
		}
		bal := m.keeper.bankKeeper.GetBalance(ctx, verifierAddr, "uzrn")
		minBalance := sdkmath.NewInt(100_000_000) // 100 ZRN
		if bal.Amount.LT(minBalance) {
			return nil, fmt.Errorf("verifier does not meet minimum balance requirement")
		}
	}

	// Legacy qualification standing remains relevant only to legacy reviews.
	// Policy 1 keeps admission and balance limits, without claiming that prior
	// agreement with panels establishes reviewer authority.
	if reviewPolicy == 0 && m.keeper.domainQualificationKeeper != nil {
		claim, found := m.keeper.GetClaim(ctx, round.ClaimId)
		if !found {
			return nil, fmt.Errorf("claim %s not found for round %s", round.ClaimId, msg.RoundId)
		}
		if claim.Domain != "" {
			qualified, err := m.keeper.domainQualificationKeeper.IsQualified(ctx, msg.Verifier, claim.Domain)
			if err != nil {
				return nil, fmt.Errorf("qualification check failed: %w", err)
			}
			if !qualified {
				// Check if fallback applies: if no qualified validators exist for this domain,
				// allow unqualified ones through
				qualifiedVals, _ := m.keeper.domainQualificationKeeper.GetQualifiedValidators(ctx, claim.Domain)
				effectiveMin := uint64(m.keeper.GetEffectiveMinVerifiers(ctx, claim.Domain))
				if uint64(len(qualifiedVals)) >= effectiveMin {
					return nil, types.ErrUnqualifiedVerifier.Wrapf(
						"validator %s is not qualified for domain %s", msg.Verifier, claim.Domain)
				}
				// Insufficient qualified validators — allow through with warning
				m.keeper.Logger(ctx).Warn("allowing unqualified verifier due to insufficient qualified validators",
					"verifier", msg.Verifier, "domain", claim.Domain,
					"qualified_count", len(qualifiedVals), "effective_min_verifiers", effectiveMin)
			}
		}
	}

	// Delegate storage to the unified helper so the tx path and the vote-extension
	// path share equivocation detection and SelectedVerifiers tracking.
	if err := m.keeper.StoreCommitmentInRound(ctx, msg.RoundId, &types.CommitEntry{
		Verifier:         msg.Verifier,
		CommitHash:       msg.CommitHash,
		CommittedAtBlock: height,
	}); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.submit_commitment",
			sdk.NewAttribute("round_id", msg.RoundId),
			sdk.NewAttribute("verifier", msg.Verifier),
			sdk.NewAttribute("committed_at_block", fmt.Sprintf("%d", height)),
		),
	)

	return &types.MsgSubmitCommitmentResponse{}, nil
}

func (m *msgServer) SubmitReveal(ctx context.Context, msg *types.MsgSubmitReveal) (*types.MsgSubmitRevealResponse, error) {
	if msg == nil {
		return nil, fmt.Errorf("reveal is required")
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())

	round, found := m.keeper.GetVerificationRound(ctx, msg.RoundId)
	if !found {
		return nil, fmt.Errorf("verification round %s not found", msg.RoundId)
	}
	if round.CommitmentScheme == types.CommitmentSchemeReviewV2 {
		if len(msg.ProtoReflect().GetUnknown()) != 0 {
			return nil, fmt.Errorf("unsupported reveal message fields")
		}
		if msg.Attestation != nil {
			if err := m.keeper.validateDeclaredMethod(ctx, msg.Attestation.MethodId); err != nil {
				return nil, err
			}
		}
	}

	// Validate phase
	if round.Phase != types.VerificationPhase_VERIFICATION_PHASE_REVEAL {
		return nil, fmt.Errorf("round %s is not in REVEAL phase (current: %s)", msg.RoundId, round.Phase)
	}

	// Check deadline
	if height > round.RevealDeadline {
		return nil, fmt.Errorf("reveal phase has ended at block %d", round.RevealDeadline)
	}

	// Validate vote value before delegating (tx-level friendliness).
	if msg.Vote != "accept" && msg.Vote != "reject" && msg.Vote != "malformed" {
		return nil, fmt.Errorf("invalid vote: must be 'accept', 'reject', or 'malformed'")
	}

	// Delegate to the unified helper which uses ComputeCommitmentHash
	// (round_id + vote + confidence + salt) — matches the vote-extension path.
	if err := m.keeper.StoreRevealInRound(ctx, msg.RoundId, &types.RevealEntry{
		Verifier:        msg.Verifier,
		Vote:            msg.Vote,
		Salt:            msg.Salt,
		RevealedAtBlock: height,
		Attestation:     msg.Attestation,
	}, msg.Confidence); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.submit_reveal",
			sdk.NewAttribute("round_id", msg.RoundId),
			sdk.NewAttribute("verifier", msg.Verifier),
			sdk.NewAttribute("vote", msg.Vote),
			sdk.NewAttribute("revealed_at_block", fmt.Sprintf("%d", height)),
		),
	)

	return &types.MsgSubmitRevealResponse{}, nil
}

func (m *msgServer) AddFact(ctx context.Context, msg *types.MsgAddFact) (*types.MsgAddFactResponse, error) {
	// Authority-only: governance fact injection
	if msg.Authority != m.keeper.GetAuthority() {
		return nil, fmt.Errorf("unauthorized: expected %s, got %s", m.keeper.GetAuthority(), msg.Authority)
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())

	factID := GenerateFactID(msg.Content, height)

	params, err := m.keeper.GetParams(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get params: %w", err)
	}

	// AddFact bypasses the verifier-panel trust chain. The Wave 16
	// guardian-veto window protects this path from single-key abuse:
	// when a guardian set is configured AND a veto window is active,
	// the proposed fact is queued instead of materializing immediately.
	// During the window any guardian can call MsgVetoFactInjection to
	// cancel. After the window the BeginBlocker materializes the fact
	// (existing behavior). Without configuration, the immediate path
	// remains for genesis seeding / corrective injection on a still-
	// trusted authority.
	if m.keeper.AddFactVetoEnabled(ctx) {
		executeAt := height + params.AddFactVetoWindowBlocks
		pending := &types.PendingFactInjection{
			Id:              factID,
			Content:         msg.Content,
			Domain:          msg.Domain,
			Category:        msg.Category,
			Confidence:      msg.Confidence,
			References:      msg.References,
			Proposer:        msg.Authority,
			ProposedAtBlock: height,
			ExecuteAtBlock:  executeAt,
		}
		if err := m.keeper.SetPendingFactInjection(ctx, pending); err != nil {
			return nil, err
		}
		m.keeper.RecordPrivilegedAction(ctx,
			types.PrivilegedActionType_PRIVILEGED_ACTION_TYPE_FACT_AUTHORITY_INJECT,
			msg.Authority,
			factID,
			"",
			fmt.Sprintf("PROPOSED domain=%s category=%s veto_until=%d", msg.Domain, msg.Category, executeAt),
		)
		sdkCtx.EventManager().EmitEvent(
			sdk.NewEvent("zerone.knowledge.add_fact_proposed",
				sdk.NewAttribute("pending_id", factID),
				sdk.NewAttribute("authority", msg.Authority),
				sdk.NewAttribute("domain", msg.Domain),
				sdk.NewAttribute("category", msg.Category),
				sdk.NewAttribute("execute_at_block", fmt.Sprintf("%d", executeAt)),
			),
		)
		return &types.MsgAddFactResponse{FactId: factID}, nil
	}

	// ── Immediate path (no guardian veto configured) ──
	fact := &types.Fact{
		Id:                factID,
		Content:           msg.Content,
		Domain:            msg.Domain,
		Category:          msg.Category,
		Confidence:        m.keeper.ClampConfidence(ctx, msg.Confidence, msg.Domain),
		Submitter:         msg.Authority,
		SubmittedAtBlock:  height,
		VerifiedAtBlock:   height,
		LastVerifiedBlock: height,
		References:        msg.References,
		Status:            types.FactStatus_FACT_STATUS_VERIFIED,
		// Initialize metabolism fields
		Energy:            params.MetabolismInitialEnergy,
		EnergyCap:         params.MetabolismEnergyCap,
		EnergyLastUpdated: height,
	}

	// Apply domain carrying capacity birth pressure (R29-1)
	fact.Energy = m.keeper.ApplyBirthPressure(ctx, msg.Domain, fact.Energy)

	if err := m.keeper.SetFact(ctx, fact); err != nil {
		return nil, err
	}

	// Update domain stats for carrying capacity (R29-1)
	m.keeper.IncrementDomainFactCount(ctx, fact.Domain, true, fact.Energy)

	// Privileged-action log captures every authority-gated injection so
	// compromised-authority abuse is queryable rather than buried in the
	// generic block event stream.
	m.keeper.RecordPrivilegedAction(ctx,
		types.PrivilegedActionType_PRIVILEGED_ACTION_TYPE_FACT_AUTHORITY_INJECT,
		msg.Authority,
		factID,
		"",
		fmt.Sprintf("domain=%s category=%s", msg.Domain, msg.Category),
	)

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.add_fact",
			sdk.NewAttribute("fact_id", factID),
			sdk.NewAttribute("authority", msg.Authority),
			sdk.NewAttribute("domain", msg.Domain),
			sdk.NewAttribute("category", msg.Category),
			sdk.NewAttribute("status", types.FactStatus_FACT_STATUS_VERIFIED.String()),
		),
	)

	return &types.MsgAddFactResponse{FactId: factID}, nil
}

// VetoFactInjection — Wave 16 multi-sig defense. A registered guardian
// cancels a pending authority-injected fact during the veto window.
// Removes the entry from the pending queue; the fact never materializes.
// The privileged-action log records the veto for audit.
func (m *msgServer) VetoFactInjection(ctx context.Context, msg *types.MsgVetoFactInjection) (*types.MsgVetoFactInjectionResponse, error) {
	if msg == nil || msg.PendingId == "" {
		return nil, fmt.Errorf("pending_id required")
	}
	if !m.keeper.IsGuardian(ctx, msg.Guardian) {
		return nil, fmt.Errorf("unauthorized: %s is not a registered guardian", msg.Guardian)
	}
	pending, ok := m.keeper.GetPendingFactInjection(ctx, msg.PendingId)
	if !ok {
		return nil, fmt.Errorf("no pending fact injection with id %s", msg.PendingId)
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())
	if height >= pending.ExecuteAtBlock {
		return nil, fmt.Errorf("veto window closed: pending %s materializes at block %d (now %d) (commitment 6: the veto window is the chain's promise that authority injection is reviewable; once closed the promise has run its course)",
			msg.PendingId, pending.ExecuteAtBlock, height)
	}
	if err := m.keeper.DeletePendingFactInjection(ctx, msg.PendingId); err != nil {
		return nil, err
	}
	m.keeper.RecordPrivilegedAction(ctx,
		types.PrivilegedActionType_PRIVILEGED_ACTION_TYPE_FACT_AUTHORITY_INJECT,
		msg.Guardian,
		pending.Id,
		"",
		fmt.Sprintf("VETOED proposer=%s reason=%s", pending.Proposer, msg.Reason),
	)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"zerone.knowledge.fact_injection_vetoed",
		sdk.NewAttribute("pending_id", pending.Id),
		sdk.NewAttribute("guardian", msg.Guardian),
		sdk.NewAttribute("proposer", pending.Proposer),
		sdk.NewAttribute("reason", msg.Reason),
	))
	return &types.MsgVetoFactInjectionResponse{}, nil
}

// ─── Param update handlers ──────────────────────────────────────────────────

func (m *msgServer) UpdateParams(ctx context.Context, msg *types.MsgUpdateParams) (*types.MsgUpdateParamsResponse, error) {
	if msg.Authority != m.keeper.GetAuthority() {
		return nil, fmt.Errorf("unauthorized: expected %s, got %s", m.keeper.GetAuthority(), msg.Authority)
	}
	if msg.Params == nil {
		return nil, fmt.Errorf("params must not be nil")
	}
	if err := msg.Params.Validate(); err != nil {
		return nil, fmt.Errorf("invalid params: %w", err)
	}
	current, err := m.keeper.GetParams(ctx)
	if err != nil {
		return nil, fmt.Errorf("load current params: %w", err)
	}
	if err := types.ValidateRuntimeParamChange(current, msg.Params); err != nil {
		return nil, fmt.Errorf("invalid runtime param change: %w", err)
	}
	if err := m.keeper.SetParams(ctx, msg.Params); err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.update_params",
			sdk.NewAttribute("authority", msg.Authority),
		),
	)

	return &types.MsgUpdateParamsResponse{}, nil
}

func (m *msgServer) UpdateExtendedParams(ctx context.Context, msg *types.MsgUpdateExtendedParams) (*types.MsgUpdateExtendedParamsResponse, error) {
	if msg.Authority != m.keeper.GetAuthority() {
		return nil, fmt.Errorf("unauthorized: expected %s, got %s", m.keeper.GetAuthority(), msg.Authority)
	}
	// Store extended params as raw JSON blob
	store := m.keeper.storeService.OpenKVStore(ctx)
	if err := store.Set(types.ExtendedParamsKey, []byte(msg.ParamsJson)); err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.update_extended_params",
			sdk.NewAttribute("authority", msg.Authority),
		),
	)

	return &types.MsgUpdateExtendedParamsResponse{}, nil
}

// ─── Challenge/contradiction handlers ────────────────────────────────────────

func (m *msgServer) ChallengeFact(ctx context.Context, msg *types.MsgChallengeFact) (*types.MsgChallengeFactResponse, error) {
	if msg == nil {
		return nil, fmt.Errorf("challenge is required")
	}
	// The dormant-fact contest marker is read once here, before any write;
	// a fault is returned, never read as off (dormant_fact_contest.go).
	dormant, err := m.keeper.DormantFactContestEnabled(ctx)
	if err != nil {
		return nil, err
	}
	enabled, err := m.keeper.RecordIntegrityEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if !enabled {
		if msg.MethodId != "" {
			return nil, fmt.Errorf("challenge method requires record-integrity activation")
		}
		return m.challengeFact(ctx, msg, false, dormant)
	}
	cache, commit := sdk.UnwrapSDKContext(ctx).CacheContext()
	response, err := m.challengeFact(cache, msg, true, dormant)
	if err != nil {
		return nil, err
	}
	commit()
	return response, nil
}

func (m *msgServer) challengeFact(ctx context.Context, msg *types.MsgChallengeFact, enabled, dormant bool) (*types.MsgChallengeFactResponse, error) {
	reviewPolicy, err := m.keeper.reviewPolicyAtAdmission(ctx)
	if err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())
	if enabled {
		if len(msg.ProtoReflect().GetUnknown()) != 0 {
			return nil, fmt.Errorf("unsupported challenge fields")
		}
		if err := m.keeper.validateChallengeRecordInput(ctx, msg.Reason, msg.EvidenceIds, msg.MethodId); err != nil {
			return nil, err
		}
	}

	fact, found := m.keeper.GetFact(ctx, msg.FactId)
	if !found {
		return nil, fmt.Errorf("fact %s not found", msg.FactId)
	}

	// Fact must be in a challengeable state. With claim integrity on, a
	// CONTESTED fact is challengeable too, so a panel decides it (plan §5.2,
	// Task 13). The marker is read only off the VERIFIED/ACTIVE path. With
	// the dormant-fact contest on and a review-neutral claim, a non-conjecture
	// that lost standing through disuse (AT_RISK, EXPIRED, PRUNED) is
	// challengeable as well: starvation is not falsification. Its challenge
	// does not move it (dormant_fact_contest.go).
	applies := dormantContestApplies(dormant, reviewPolicy)
	dormantTarget := dormantChallengeTarget(fact, applies)
	if fact.Status != types.FactStatus_FACT_STATUS_VERIFIED &&
		fact.Status != types.FactStatus_FACT_STATUS_ACTIVE &&
		!dormantTarget {
		integrity, err := m.keeper.ClaimIntegrityEnabled(ctx)
		if err != nil {
			return nil, err
		}
		if applies && (!integrity || fact.Status != types.FactStatus_FACT_STATUS_CONTESTED) {
			return nil, errDormantContestNotChallengeable(fact, integrity)
		}
		if !integrity {
			return nil, fmt.Errorf("fact %s is not in a challengeable state (status: %s) (commitment 4: only verified or active facts accept probes; degraded facts are already moving)", msg.FactId, fact.Status)
		}
		if fact.Status != types.FactStatus_FACT_STATUS_CONTESTED {
			return nil, fmt.Errorf("fact %s is not in a challengeable state (status: %s) (commitment 4: only verified, active or contested facts accept probes; degraded facts are already moving)", msg.FactId, fact.Status)
		}
	}

	// Risk-scaled stake check (T12): higher-confidence facts require more stake
	// to challenge, proportional to params.ChallengeConfidenceScalingBps.
	params, err := m.keeper.GetParams(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load params: %w", err)
	}
	stakeAmt, ok := new(big.Int).SetString(msg.Stake, 10)
	if !ok || stakeAmt.Sign() <= 0 {
		return nil, fmt.Errorf("invalid stake amount: %s", msg.Stake)
	}
	if reviewPolicy == 1 && !stakeAmt.IsUint64() {
		return nil, fmt.Errorf("challenge collateral exceeds uint64 accounting range")
	}
	effectiveMinStake := EffectiveMinChallengeStake(params, fact.Confidence)
	if stakeAmt.Cmp(effectiveMinStake) < 0 {
		return nil, fmt.Errorf("challenge stake %s below effective minimum %s (fact confidence %d) (commitment 4: probe cost scales with confidence — high-confidence facts must be the cheapest to test relative to what is at stake)",
			msg.Stake, effectiveMinStake.String(), fact.Confidence)
	}

	// Where the dormant-fact contest applies a target is not always held, so
	// a repeat by the same challenger in this block would reuse this claim
	// identity. Refuse it before any coins move (dormant_fact_contest.go).
	if applies {
		if err := m.keeper.refuseRepeatedChallenge(ctx, GenerateClaimID(msg.Challenger, msg.FactId, height)); err != nil {
			return nil, err
		}
	}

	// Lock challenge stake
	if m.keeper.bankKeeper != nil {
		challengerAddr, err := sdk.AccAddressFromBech32(msg.Challenger)
		if err != nil {
			return nil, fmt.Errorf("invalid challenger address: %w", err)
		}
		coins := sdk.NewCoins(sdk.NewCoin("uzrn", sdkmath.NewIntFromBigInt(stakeAmt)))
		if err := m.keeper.bankKeeper.SendCoinsFromAccountToModule(ctx, challengerAddr, types.ModuleName, coins); err != nil {
			return nil, fmt.Errorf("failed to lock challenge stake: %w", err)
		}
	}

	// The challenge claim ID is known before the CHALLENGED write so that,
	// with claim integrity on, the transition names it as its cause.
	challengeClaimID := GenerateClaimID(msg.Challenger, msg.FactId, height)

	// Mark fact as challenged. A dormant target is not moved: the contest is
	// attention, not existence (dormant_fact_contest.go).
	if !dormantTarget {
		fact.Status = types.FactStatus_FACT_STATUS_CHALLENGED
		causeCtx, err := m.keeper.claimIntegrityTransitionCause(ctx, fact.Id, causeChallengeOpened, challengeClaimID)
		if err != nil {
			return nil, err
		}
		if err := m.keeper.SetFact(causeCtx, fact); err != nil {
			return nil, err
		}
	}

	// Create a challenge claim and round
	challengeClaim := &types.Claim{
		ReviewPolicyVersion: reviewPolicy,
		Id:                  challengeClaimID,
		FactContent:         fmt.Sprintf("Challenge of fact %s: %s", msg.FactId, msg.Reason),
		Domain:              fact.Domain,
		Category:            fact.Category,
		Submitter:           msg.Challenger,
		SubmittedAtBlock:    height,
		Status:              types.ClaimStatus_CLAIM_STATUS_PENDING,
		Stake:               msg.Stake,
		ProvisionalFactId:   msg.FactId, // Track challenged fact for resolution
	}
	if enabled {
		challengeClaim.ArgumentText = msg.Reason
		challengeClaim.MethodId = msg.MethodId
		challengeClaim.EvidenceIds = append([]string(nil), msg.EvidenceIds...)
	}
	if err := m.keeper.setClaimFundingTerms(ctx, challengeClaim, types.ClaimFundingKind_CLAIM_FUNDING_KIND_CHALLENGE_DEPOSIT); err != nil {
		return nil, err
	}
	if err := m.keeper.SetClaim(ctx, challengeClaim); err != nil {
		return nil, err
	}

	round, err := m.keeper.CreateVerificationRound(ctx, challengeClaim)
	if err != nil {
		return nil, err
	}

	// K-alpha: the challenger's stake moved and a verdict is owed — the
	// pending pair opens here exactly as at SubmitClaim, so the
	// pending_settle this round later emits has a matching open and the
	// pair balances in any event fold (review fix: settle-without-open).
	emitKarmaEdgeState(sdkCtx, "pending_open", karmaEdgeStateOrdinal, msg.Challenger, "", challengeClaimID, fact.Domain)

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.challenge_fact",
			sdk.NewAttribute("fact_id", msg.FactId),
			sdk.NewAttribute("challenger", msg.Challenger),
			sdk.NewAttribute("round_id", round.Id),
			sdk.NewAttribute("stake", msg.Stake),
			sdk.NewAttribute("reason", msg.Reason),
		),
	)

	return &types.MsgChallengeFactResponse{RoundId: round.Id}, nil
}

func (m *msgServer) ChallengeProvisionalFact(ctx context.Context, msg *types.MsgChallengeProvisionalFact) (*types.MsgChallengeProvisionalFactResponse, error) {
	if msg == nil {
		return nil, fmt.Errorf("provisional challenge is required")
	}
	// Read once, before any write; a fault is returned (see ChallengeFact).
	dormant, err := m.keeper.DormantFactContestEnabled(ctx)
	if err != nil {
		return nil, err
	}
	enabled, err := m.keeper.RecordIntegrityEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if !enabled {
		if msg.MethodId != "" {
			return nil, fmt.Errorf("challenge method requires record-integrity activation")
		}
		return m.challengeProvisionalFact(ctx, msg, false, dormant)
	}
	cache, commit := sdk.UnwrapSDKContext(ctx).CacheContext()
	response, err := m.challengeProvisionalFact(cache, msg, true, dormant)
	if err != nil {
		return nil, err
	}
	commit()
	return response, nil
}

func (m *msgServer) challengeProvisionalFact(ctx context.Context, msg *types.MsgChallengeProvisionalFact, enabled, dormant bool) (*types.MsgChallengeProvisionalFactResponse, error) {
	reviewPolicy, err := m.keeper.reviewPolicyAtAdmission(ctx)
	if err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())
	if enabled {
		if len(msg.ProtoReflect().GetUnknown()) != 0 {
			return nil, fmt.Errorf("unsupported provisional challenge fields")
		}
		if err := m.keeper.validateChallengeRecordInput(ctx, msg.Reason, msg.EvidenceIds, msg.MethodId); err != nil {
			return nil, err
		}
		if err := types.ValidateRecordText("counter claim", msg.CounterClaim, types.MaxClaimReasoningBytes, false); err != nil {
			return nil, err
		}
	}

	fact, found := m.keeper.GetFact(ctx, msg.FactId)
	if !found {
		return nil, fmt.Errorf("fact %s not found", msg.FactId)
	}
	if enabled && msg.ClaimId != "" && msg.ClaimId != fact.ClaimId {
		return nil, fmt.Errorf("provisional challenge claim_id does not match target fact")
	}

	// Key the refutation door on WHAT THE FACT IS, not on the status it
	// happens to hold. A PROVISIONAL-only gate meant the door shut the moment
	// metabolic decay reached AT_RISK (~41 epochs, nobody acting) or a first
	// challenge moved it to CHALLENGED — so the mechanism's single paid act
	// expired on a timer.
	if !IsConjecture(fact) && fact.Status != types.FactStatus_FACT_STATUS_PROVISIONAL {
		return nil, fmt.Errorf("fact %s is not provisional (status: %s)", msg.FactId, fact.Status)
	}
	// With the dormant-fact contest on and a review-neutral claim, a PRUNED
	// conjecture is still open: metabolism retired it, nobody answered it.
	applies := dormantContestApplies(dormant, reviewPolicy)
	if conjectureResolved(fact, applies) {
		return nil, fmt.Errorf("fact %s is already resolved (status: %s) — nothing left to refute", msg.FactId, fact.Status)
	}
	if fact.Status == types.FactStatus_FACT_STATUS_CHALLENGED {
		return nil, fmt.Errorf("fact %s already has an open refutation round", msg.FactId)
	}
	// Refuting must never be cheaper than asking. Without a floor, 1 uzrn
	// bought the CHALLENGED status transition and everything that followed
	// from it. A conjecture sits at confidence 0, so the confidence-scaled
	// EffectiveMinChallengeStake would floor out; use the unscaled param.
	if cp, err := m.keeper.GetParams(ctx); err == nil && cp.MinChallengeStake != "" {
		minStake, ok := new(big.Int).SetString(cp.MinChallengeStake, 10)
		stakeVal, ok2 := new(big.Int).SetString(msg.Stake, 10)
		if ok && ok2 && stakeVal.Cmp(minStake) < 0 {
			return nil, fmt.Errorf("challenge stake %suzrn below minimum %suzrn", msg.Stake, cp.MinChallengeStake)
		}
	}

	// A repeat by the same challenger in this block would reuse this claim
	// identity where the contest applies (see ChallengeFact).
	if applies {
		if err := m.keeper.refuseRepeatedChallenge(ctx, GenerateClaimID(msg.Challenger, msg.FactId, height)); err != nil {
			return nil, err
		}
	}

	// Lock stake
	if m.keeper.bankKeeper != nil {
		stakeAmt, ok := new(big.Int).SetString(msg.Stake, 10)
		if !ok || stakeAmt.Sign() <= 0 {
			return nil, fmt.Errorf("invalid stake amount: %s", msg.Stake)
		}
		if reviewPolicy == 1 && !stakeAmt.IsUint64() {
			return nil, fmt.Errorf("challenge collateral exceeds uint64 accounting range")
		}

		challengerAddr, err := sdk.AccAddressFromBech32(msg.Challenger)
		if err != nil {
			return nil, err
		}
		coins := sdk.NewCoins(sdk.NewCoin("uzrn", sdkmath.NewIntFromBigInt(stakeAmt)))
		if err := m.keeper.bankKeeper.SendCoinsFromAccountToModule(ctx, challengerAddr, types.ModuleName, coins); err != nil {
			return nil, fmt.Errorf("failed to lock challenge stake: %w", err)
		}
	}

	challengeClaimID := GenerateClaimID(msg.Challenger, msg.FactId, height)
	// A lapsed (AT_RISK, EXPIRED, PRUNED) conjecture is not moved where the
	// dormant-fact contest applies (dormant_fact_contest.go).
	if !applies || !isDormantStatus(fact.Status) {
		fact.Status = types.FactStatus_FACT_STATUS_CHALLENGED
		causeCtx, err := m.keeper.claimIntegrityTransitionCause(ctx, fact.Id, causeChallengeOpened, challengeClaimID)
		if err != nil {
			return nil, err
		}
		if err := m.keeper.SetFact(causeCtx, fact); err != nil && enabled {
			return nil, err
		}
	}

	challengeClaim := &types.Claim{
		ReviewPolicyVersion: reviewPolicy,
		Id:                  challengeClaimID,
		FactContent:         fmt.Sprintf("Provisional challenge of fact %s: %s", msg.FactId, msg.Reason),
		Domain:              fact.Domain,
		Category:            fact.Category,
		Submitter:           msg.Challenger,
		SubmittedAtBlock:    height,
		Status:              types.ClaimStatus_CLAIM_STATUS_PENDING,
		Stake:               msg.Stake,
		ProvisionalFactId:   msg.FactId, // Track challenged fact for resolution
	}
	if enabled {
		challengeClaim.ArgumentText = msg.Reason
		challengeClaim.MethodId = msg.MethodId
		challengeClaim.EvidenceIds = append([]string(nil), msg.EvidenceIds...)
		challengeClaim.CounterClaim = msg.CounterClaim
		challengeClaim.ChallengedClaimId = msg.ClaimId
	}
	if err := m.keeper.setClaimFundingTerms(ctx, challengeClaim, types.ClaimFundingKind_CLAIM_FUNDING_KIND_CHALLENGE_DEPOSIT); err != nil {
		return nil, err
	}
	if err := m.keeper.SetClaim(ctx, challengeClaim); err != nil && enabled {
		return nil, err
	}
	round, err := m.keeper.CreateVerificationRound(ctx, challengeClaim)
	if err != nil {
		return nil, err
	}

	// K-alpha: stake moved, verdict owed — open the pending pair (see
	// ChallengeFact).
	emitKarmaEdgeState(sdkCtx, "pending_open", karmaEdgeStateOrdinal, msg.Challenger, "", challengeClaimID, fact.Domain)

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.challenge_provisional_fact",
			sdk.NewAttribute("fact_id", msg.FactId),
			sdk.NewAttribute("challenger", msg.Challenger),
			sdk.NewAttribute("challenge_id", round.Id),
			sdk.NewAttribute("stake", msg.Stake),
			sdk.NewAttribute("reason", msg.Reason),
		),
	)

	return &types.MsgChallengeProvisionalFactResponse{ChallengeId: round.Id}, nil
}

func (m *msgServer) SubmitContradiction(ctx context.Context, msg *types.MsgSubmitContradiction) (*types.MsgSubmitContradictionResponse, error) {
	if msg == nil {
		return nil, fmt.Errorf("contradiction is required")
	}
	// Read once, before any write; a fault is returned (see ChallengeFact).
	dormant, err := m.keeper.DormantFactContestEnabled(ctx)
	if err != nil {
		return nil, err
	}
	enabled, err := m.keeper.ClaimRecordsEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return m.submitContradiction(ctx, msg, false, dormant)
	}
	if len(msg.ProtoReflect().GetUnknown()) != 0 {
		return nil, fmt.Errorf("unsupported contradiction fields")
	}
	if err := types.ValidateRecordText("contradiction reason", msg.Reason, types.MaxReviewReasonBytes, false); err != nil {
		return nil, err
	}
	if err := types.ValidateEvidenceReferences(msg.EvidenceIds); err != nil {
		return nil, err
	}
	cache, commit := sdk.UnwrapSDKContext(ctx).CacheContext()
	response, err := m.submitContradiction(cache, msg, true, dormant)
	if err != nil {
		return nil, err
	}
	commit()
	return response, nil
}

func (m *msgServer) submitContradiction(ctx context.Context, msg *types.MsgSubmitContradiction, retainRecord, dormant bool) (*types.MsgSubmitContradictionResponse, error) {
	reviewPolicy, err := m.keeper.reviewPolicyAtAdmission(ctx)
	if err != nil {
		return nil, err
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())

	// Validate target fact exists
	var targetFact *types.Fact
	var found bool
	if retainRecord {
		targetFact, found, err = m.keeper.getFactChecked(ctx, msg.FactId)
		if err != nil {
			return nil, err
		}
	} else {
		targetFact, found = m.keeper.GetFact(ctx, msg.FactId)
	}
	if !found {
		return nil, fmt.Errorf("target fact %s not found", msg.FactId)
	}
	// A conjecture asserts nothing, so nothing can contradict it. Without
	// this gate a contradiction moved it to CONTESTED for 1 uzrn, and the
	// reversal path then restored it as a believed fact.
	if IsConjecture(targetFact) {
		return nil, types.ErrInvalidClaim.Wrapf(
			"fact %s is a conjecture and cannot be contradicted — it makes no assertion to contradict; refute it with `tx knowledge challenge-provisional`", msg.FactId)
	}
	// Keep the existing identity scheme. Once exact input retention is enabled,
	// another same-height submission must not replace this primary record or
	// lock collateral a second time under the same claim identity.
	domain := msg.Domain
	if domain == "" {
		domain = targetFact.Domain
	}
	contentHash := ComputeClaimContentHash(msg.CounterClaim, domain)
	counterClaimID := GenerateClaimID(msg.Submitter, contentHash, height)
	if retainRecord {
		prior, err := m.keeper.storeService.OpenKVStore(ctx).Get(types.ClaimKey(counterClaimID))
		if err != nil {
			return nil, fmt.Errorf("read prior contradiction claim: %w", err)
		}
		if prior != nil {
			return nil, fmt.Errorf("contradiction claim identity already exists")
		}
	}
	integrity, err := m.keeper.ClaimIntegrityEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if integrity {
		if err := m.claimIntegrityContradictionAdmission(ctx, msg, targetFact, domain, contentHash, dormant); err != nil {
			return nil, err
		}
	}

	// Lock stake
	if m.keeper.bankKeeper != nil {
		stakeAmt, ok := new(big.Int).SetString(msg.Stake, 10)
		if !ok || stakeAmt.Sign() <= 0 {
			return nil, fmt.Errorf("invalid stake amount: %s", msg.Stake)
		}
		if reviewPolicy == 1 && !stakeAmt.IsUint64() {
			return nil, fmt.Errorf("challenge collateral exceeds uint64 accounting range")
		}
		submitterAddr, err := sdk.AccAddressFromBech32(msg.Submitter)
		if err != nil {
			return nil, err
		}
		coins := sdk.NewCoins(sdk.NewCoin("uzrn", sdkmath.NewIntFromBigInt(stakeAmt)))
		if err := m.keeper.bankKeeper.SendCoinsFromAccountToModule(ctx, submitterAddr, types.ModuleName, coins); err != nil {
			return nil, fmt.Errorf("failed to lock contradiction stake: %w", err)
		}
	}

	// Create counter-claim
	claim := &types.Claim{
		ReviewPolicyVersion: reviewPolicy,
		Id:                  counterClaimID,
		FactContent:         msg.CounterClaim,
		Domain:              domain,
		Category:            msg.Category,
		Submitter:           msg.Submitter,
		SubmittedAtBlock:    height,
		Status:              types.ClaimStatus_CLAIM_STATUS_PENDING,
		Stake:               msg.Stake,
		ContentHash:         contentHash,
		// Record the CONTRADICTS edge on the counter-claim (mirrors SubmitClaim).
		// Without it, reverseContradictionsFromClaim — the only path that clears
		// CONTESTED — has nothing to iterate, so a starved or rejected
		// contradiction would leave the target locked CONTESTED forever.
		Relations: []*types.ClaimRelation{{
			Relation:     types.RelationType_RELATION_TYPE_CONTRADICTS,
			TargetFactId: msg.FactId,
		}},
	}
	if retainRecord {
		claim.ArgumentText = msg.Reason
		claim.EvidenceIds = append([]string(nil), msg.EvidenceIds...)
	}
	if err := m.keeper.setClaimFundingTerms(ctx, claim, types.ClaimFundingKind_CLAIM_FUNDING_KIND_CHALLENGE_DEPOSIT); err != nil {
		return nil, err
	}
	if err := m.keeper.SetClaim(ctx, claim); err != nil {
		return nil, err
	}

	if _, err := m.keeper.CreateVerificationRound(ctx, claim); err != nil {
		return nil, err
	}

	// K-alpha: stake moved, verdict owed — open the pending pair (see
	// ChallengeFact).
	emitKarmaEdgeState(sdkCtx, "pending_open", karmaEdgeStateOrdinal, msg.Submitter, "", counterClaimID, domain)

	// Mark target fact as contested — only an established (VERIFIED/ACTIVE) fact
	// can be contested (mirrors SubmitClaim), so an unestablished target is not
	// flipped. When the round resolves REJECT/MALFORMED/INCONCLUSIVE (including
	// a starved panel), reverseContradictionsFromClaim restores it via the
	// relation recorded above. With claim integrity on, admission changes no
	// fact: the target is contested only once this counter-claim is accepted
	// (plan §5.2, Task 12; contestAcceptedTargets).
	if !integrity && (targetFact.Status == types.FactStatus_FACT_STATUS_VERIFIED ||
		targetFact.Status == types.FactStatus_FACT_STATUS_ACTIVE) {
		targetFact.Status = types.FactStatus_FACT_STATUS_CONTESTED
		if err := m.keeper.SetFact(ctx, targetFact); err != nil && retainRecord {
			return nil, err
		}
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.submit_contradiction",
			sdk.NewAttribute("fact_id", msg.FactId),
			sdk.NewAttribute("submitter", msg.Submitter),
			sdk.NewAttribute("counter_claim_id", counterClaimID),
			sdk.NewAttribute("domain", domain),
			sdk.NewAttribute("stake", msg.Stake),
		),
	)

	return &types.MsgSubmitContradictionResponse{CounterFactId: counterClaimID}, nil
}

// claimIntegrityContradictionAdmission holds a contradiction to what
// disputing its target costs (knowledge v12, plan Task 10; P3a, P1ext). It
// runs only with claim integrity on, before any collateral moves:
//  1. the target must stand, or with the dormant-fact contest on be EXPIRED
//     or PRUNED (contradictionTargetAdmissible); a conjecture was refused
//     above;
//  2. the stake must meet the minimum for challenging the target
//     (ChallengeFact's rule), so a 1-uzrn dispute is not admitted;
//  3. the counter-claim text must not repeat a live or standing record's text
//     in its domain (§5.4), so a contradiction cannot take a live claim's
//     0x09 entry.
//
// Before these, neither the effective domain (msg.Domain, or the target's
// when it is empty, which is what contentHash uses) nor the counter-claim
// text may carry the attribution template (review G2 SEC-4).
func (m *msgServer) claimIntegrityContradictionAdmission(ctx context.Context, msg *types.MsgSubmitContradiction, target *types.Fact, domain, contentHash string, dormant bool) error {
	if err := refuseReservedAttributionText("counter-claim text", domain, msg.CounterClaim, nil); err != nil {
		return err
	}
	if dormant && !contradictionTargetAdmissible(target.Status, dormant) {
		return fmt.Errorf("fact %s cannot be contradicted (status: %s); only a verified, active, contested, challenged, at-risk, expired or pruned fact can be contradicted",
			msg.FactId, target.Status)
	}
	if !contradictionTargetAdmissible(target.Status, dormant) {
		return fmt.Errorf("fact %s is not standing (status: %s); only a verified, active, contested, challenged or at-risk fact can be contradicted",
			msg.FactId, target.Status)
	}

	params, err := m.keeper.GetParams(ctx)
	if err != nil {
		return fmt.Errorf("failed to load params: %w", err)
	}
	stakeAmt, ok := new(big.Int).SetString(msg.Stake, 10)
	if !ok || stakeAmt.Sign() <= 0 {
		return fmt.Errorf("invalid stake amount: %s", msg.Stake)
	}
	if minimum := EffectiveMinChallengeStake(params, target.Confidence); stakeAmt.Cmp(minimum) < 0 {
		return fmt.Errorf("contradiction stake %s below effective minimum %s (fact confidence %d; a contradiction disputes the fact, so it costs at least what challenging it costs)",
			msg.Stake, minimum.String(), target.Confidence)
	}

	blocker, err := m.keeper.blockingDuplicate(ctx, types.ContentHashKey(contentHash))
	if err != nil {
		return err
	}
	if blocker != nil {
		return fmt.Errorf("duplicate claim: content hash matches existing claim %s", blocker)
	}
	return nil
}

// ─── Domain handlers ─────────────────────────────────────────────────────────

func (m *msgServer) ProposeDomain(ctx context.Context, msg *types.MsgProposeDomain) (*types.MsgProposeDomainResponse, error) {
	domainHardening, err := m.keeper.CanonicalDomainHardeningEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if domainHardening {
		if err := ValidateCanonicalDomainName(msg.Name); err != nil {
			return nil, err
		}
		if err := validateCanonicalKnowledgeAddress("proposer", msg.Proposer); err != nil {
			return nil, err
		}
	}
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())

	// Check domain doesn't already exist
	if _, found := m.keeper.GetDomain(ctx, msg.Name); found {
		return nil, fmt.Errorf("domain %s already exists", msg.Name)
	}

	// Lock proposal stake
	if m.keeper.bankKeeper != nil && msg.Stake != "" {
		stakeAmt, ok := new(big.Int).SetString(msg.Stake, 10)
		if ok && stakeAmt.Sign() > 0 {
			proposerAddr, err := sdk.AccAddressFromBech32(msg.Proposer)
			if err != nil {
				return nil, err
			}
			coins := sdk.NewCoins(sdk.NewCoin("uzrn", sdkmath.NewIntFromBigInt(stakeAmt)))
			if err := m.keeper.bankKeeper.SendCoinsFromAccountToModule(ctx, proposerAddr, types.ModuleName, coins); err != nil {
				return nil, fmt.Errorf("failed to lock proposal stake: %w", err)
			}
		}
	}

	domain := &types.Domain{
		Name:           msg.Name,
		Description:    msg.Description,
		Status:         types.DomainStatus_DOMAIN_STATUS_PROPOSED,
		CreatedAtBlock: height,
		Proposer:       msg.Proposer,
		Stratum:        msg.Stratum,
	}

	if err := m.keeper.SetDomain(ctx, domain); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"zerone.knowledge.domain_proposed",
		sdk.NewAttribute("name", msg.Name),
		sdk.NewAttribute("proposer", msg.Proposer),
	))

	return &types.MsgProposeDomainResponse{ProposalId: msg.Name}, nil
}

func (m *msgServer) EndorseDomainProposal(ctx context.Context, msg *types.MsgEndorseDomainProposal) (*types.MsgEndorseDomainProposalResponse, error) {
	domainHardening, err := m.keeper.CanonicalDomainHardeningEnabled(ctx)
	if err != nil {
		return nil, err
	}
	if domainHardening {
		if err := validateCanonicalKnowledgeAddress("endorser", msg.Endorser); err != nil {
			return nil, err
		}
	}
	domain, found := m.keeper.GetDomain(ctx, msg.ProposalId)
	if !found {
		return nil, fmt.Errorf("domain proposal %s not found", msg.ProposalId)
	}

	if domain.Status != types.DomainStatus_DOMAIN_STATUS_PROPOSED {
		return nil, fmt.Errorf("domain %s is not in PROPOSED status", msg.ProposalId)
	}

	// Check for duplicate endorsement
	for _, e := range domain.Endorsers {
		sameEndorser := e == msg.Endorser
		if domainHardening {
			sameEndorser = knowledgeCanonicalBech32Equal(e, msg.Endorser)
		}
		if sameEndorser {
			return nil, fmt.Errorf("already endorsed by %s", msg.Endorser)
		}
	}

	domain.Endorsers = append(domain.Endorsers, msg.Endorser)

	// Auto-activate if threshold met (3 endorsers)
	if len(domain.Endorsers) >= 3 {
		domain.Status = types.DomainStatus_DOMAIN_STATUS_ACTIVE
	}

	if err := m.keeper.SetDomain(ctx, domain); err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.endorse_domain_proposal",
			sdk.NewAttribute("proposal_id", msg.ProposalId),
			sdk.NewAttribute("endorser", msg.Endorser),
			sdk.NewAttribute("endorser_count", fmt.Sprintf("%d", len(domain.Endorsers))),
			sdk.NewAttribute("status", domain.Status.String()),
		),
	)

	return &types.MsgEndorseDomainProposalResponse{}, nil
}

func (m *msgServer) ChallengeDomainProposal(ctx context.Context, msg *types.MsgChallengeDomainProposal) (*types.MsgChallengeDomainProposalResponse, error) {
	domain, found := m.keeper.GetDomain(ctx, msg.ProposalId)
	if !found {
		return nil, fmt.Errorf("domain proposal %s not found", msg.ProposalId)
	}

	if domain.Status != types.DomainStatus_DOMAIN_STATUS_PROPOSED {
		return nil, fmt.Errorf("domain %s is not in PROPOSED status", msg.ProposalId)
	}

	// For now, emit event — full challenge resolution deferred
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"zerone.knowledge.domain_proposal_challenged",
		sdk.NewAttribute("domain", msg.ProposalId),
		sdk.NewAttribute("challenger", msg.Challenger),
		sdk.NewAttribute("reason", msg.Reason),
	))

	return &types.MsgChallengeDomainProposalResponse{}, nil
}

func (m *msgServer) RegisterStratum(ctx context.Context, msg *types.MsgRegisterStratum) (*types.MsgRegisterStratumResponse, error) {
	if msg.Authority != m.keeper.GetAuthority() {
		return nil, fmt.Errorf("unauthorized: expected %s, got %s", m.keeper.GetAuthority(), msg.Authority)
	}
	// Stratum registration is deferred to ontology integration.
	// For now, emit event only.
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"zerone.knowledge.stratum_registered",
		sdk.NewAttribute("name", msg.Name),
		sdk.NewAttribute("confidence_ceiling", fmt.Sprintf("%d", msg.ConfidenceCeiling)),
	))
	return &types.MsgRegisterStratumResponse{}, nil
}

// ─── Economic handlers ───────────────────────────────────────────────────────

func (m *msgServer) PatronizeFact(ctx context.Context, msg *types.MsgPatronizeFact) (*types.MsgPatronizeFactResponse, error) {
	fact, found := m.keeper.GetFact(ctx, msg.FactId)
	if !found {
		return nil, fmt.Errorf("fact %s not found", msg.FactId)
	}
	// Patronage buys metabolic energy, and energy converts to status. A
	// conjecture may not be patronised for the same reason it may not be
	// sponsored: paying for a question's survival is buying standing that no
	// verification produced.
	if IsConjecture(fact) {
		return nil, types.ErrInvalidClaim.Wrapf(
			"fact %s is a conjecture and cannot be patronised — a question earns nothing by being funded; fund its refutation instead", msg.FactId)
	}

	// Lock patronage amount
	if m.keeper.bankKeeper != nil {
		amtBig, ok := new(big.Int).SetString(msg.Amount, 10)
		if !ok || amtBig.Sign() <= 0 {
			return nil, fmt.Errorf("invalid patronage amount: %s", msg.Amount)
		}
		patronAddr, err := sdk.AccAddressFromBech32(msg.Patron)
		if err != nil {
			return nil, err
		}
		coins := sdk.NewCoins(sdk.NewCoin("uzrn", sdkmath.NewIntFromBigInt(amtBig)))
		if err := m.keeper.bankKeeper.SendCoinsFromAccountToModule(ctx, patronAddr, types.ModuleName, coins); err != nil {
			return nil, fmt.Errorf("failed to lock patronage: %w", err)
		}
	}

	// Update fact patronage
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())
	fact.PatronageAmount = msg.Amount
	fact.PatronageExpiryBlock = height + msg.DurationBlocks

	// Apply immediate energy boost (saves fact internally)
	m.keeper.ApplyPatronageEnergyBoost(ctx, fact, msg.DurationBlocks, msg.Patron)

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.patronize_fact",
			sdk.NewAttribute("fact_id", msg.FactId),
			sdk.NewAttribute("patron", msg.Patron),
			sdk.NewAttribute("amount", msg.Amount),
			sdk.NewAttribute("duration_blocks", fmt.Sprintf("%d", msg.DurationBlocks)),
			sdk.NewAttribute("expiry_block", fmt.Sprintf("%d", fact.PatronageExpiryBlock)),
		),
	)

	return &types.MsgPatronizeFactResponse{}, nil
}

func (m *msgServer) ProposeResearchFund(ctx context.Context, msg *types.MsgProposeResearchFund) (*types.MsgProposeResearchFundResponse, error) {
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())

	proposalID := GenerateClaimID(msg.Proposer, msg.Title, height)

	// Store proposal in ExtendedParams key space (using research proposal prefix)
	store := m.keeper.storeService.OpenKVStore(ctx)
	proposalKey := append(append([]byte{}, types.ResearchProposalPrefix...), []byte(proposalID)...)
	proposalData := fmt.Sprintf(`{"id":"%s","proposer":"%s","title":"%s","amount":"%s","recipient":"%s","voting_end":%d,"status":"active"}`,
		proposalID, msg.Proposer, msg.Title, msg.Amount, msg.Recipient, height+msg.VotingPeriodBlocks)
	if err := store.Set(proposalKey, []byte(proposalData)); err != nil {
		return nil, err
	}

	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.propose_research_fund",
			sdk.NewAttribute("proposal_id", proposalID),
			sdk.NewAttribute("proposer", msg.Proposer),
			sdk.NewAttribute("title", msg.Title),
			sdk.NewAttribute("amount", msg.Amount),
			sdk.NewAttribute("recipient", msg.Recipient),
			sdk.NewAttribute("voting_end_block", fmt.Sprintf("%d", height+msg.VotingPeriodBlocks)),
		),
	)

	return &types.MsgProposeResearchFundResponse{ProposalId: proposalID}, nil
}

func (m *msgServer) VoteResearchProposal(ctx context.Context, msg *types.MsgVoteResearchProposal) (*types.MsgVoteResearchProposalResponse, error) {
	// Store vote
	store := m.keeper.storeService.OpenKVStore(ctx)
	voteKey := append(append([]byte{}, types.ResearchVotePrefix...), []byte(msg.ProposalId+"/"+msg.Voter)...)
	voteVal := "no"
	if msg.Vote {
		voteVal = "yes"
	}
	if err := store.Set(voteKey, []byte(voteVal)); err != nil {
		return nil, err
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(
		sdk.NewEvent("zerone.knowledge.vote_research_proposal",
			sdk.NewAttribute("proposal_id", msg.ProposalId),
			sdk.NewAttribute("voter", msg.Voter),
			sdk.NewAttribute("vote", voteVal),
		),
	)

	return &types.MsgVoteResearchProposalResponse{}, nil
}

func (m *msgServer) ExecuteResearchProposal(ctx context.Context, msg *types.MsgExecuteResearchProposal) (*types.MsgExecuteResearchProposalResponse, error) {
	if msg.Authority != m.keeper.GetAuthority() {
		return nil, fmt.Errorf("unauthorized: expected %s, got %s", m.keeper.GetAuthority(), msg.Authority)
	}

	// Full tally and execution deferred to governance integration.
	// For now, emit event.
	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"zerone.knowledge.research_proposal_executed",
		sdk.NewAttribute("proposal_id", msg.ProposalId),
	))

	return &types.MsgExecuteResearchProposalResponse{}, nil
}

// ─── Common knowledge registry governance ─────────────────────────────────────

func (m msgServer) AddCommonKnowledge(ctx context.Context, msg *types.MsgAddCommonKnowledge) (*types.MsgAddCommonKnowledgeResponse, error) {
	if msg.Authority != m.keeper.GetAuthority() {
		return nil, fmt.Errorf("unauthorized: expected %s, got %s", m.keeper.GetAuthority(), msg.Authority)
	}

	if msg.Domain == "" {
		return nil, fmt.Errorf("domain is required")
	}
	if msg.Subject == "" {
		return nil, fmt.Errorf("subject is required")
	}
	if msg.PenaltyBps > 1_000_000 {
		return nil, fmt.Errorf("penalty_bps must be <= 1,000,000")
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	id := commonKnowledgeID(msg.Domain, msg.Subject)

	entry := &types.CommonKnowledgeEntry{
		Id:          id,
		Domain:      msg.Domain,
		Subject:     msg.Subject,
		Description: msg.Description,
		PenaltyBps:  msg.PenaltyBps,
		AddedBlock:  uint64(sdkCtx.BlockHeight()),
	}

	if err := m.keeper.SetCommonKnowledgeEntry(ctx, entry); err != nil {
		return nil, fmt.Errorf("failed to set common knowledge entry: %w", err)
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"zerone.knowledge.common_knowledge_added",
		sdk.NewAttribute("id", id),
		sdk.NewAttribute("domain", msg.Domain),
		sdk.NewAttribute("subject", msg.Subject),
		sdk.NewAttribute("penalty_bps", fmt.Sprintf("%d", msg.PenaltyBps)),
	))

	return &types.MsgAddCommonKnowledgeResponse{Id: id}, nil
}

func (m msgServer) RemoveCommonKnowledge(ctx context.Context, msg *types.MsgRemoveCommonKnowledge) (*types.MsgRemoveCommonKnowledgeResponse, error) {
	if msg.Authority != m.keeper.GetAuthority() {
		return nil, fmt.Errorf("unauthorized: expected %s, got %s", m.keeper.GetAuthority(), msg.Authority)
	}

	if msg.Id == "" {
		return nil, fmt.Errorf("id is required")
	}

	// Find entry by ID to get domain/subject for store key
	entry, found := m.keeper.FindCommonKnowledgeByID(ctx, msg.Id)
	if !found {
		return nil, fmt.Errorf("common knowledge entry not found: %s", msg.Id)
	}

	if err := m.keeper.DeleteCommonKnowledgeEntry(ctx, entry.Domain, entry.Subject); err != nil {
		return nil, fmt.Errorf("failed to delete common knowledge entry: %w", err)
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"zerone.knowledge.common_knowledge_removed",
		sdk.NewAttribute("id", msg.Id),
		sdk.NewAttribute("domain", entry.Domain),
		sdk.NewAttribute("subject", entry.Subject),
	))

	return &types.MsgRemoveCommonKnowledgeResponse{}, nil
}

// ─── Agent demand handlers ───────────────────────────────────────────────────

func (m *msgServer) ReportDemand(ctx context.Context, msg *types.MsgReportDemand) (*types.MsgReportDemandResponse, error) {
	if !m.keeper.IsAuthorizedDemandReporter(ctx, msg.Reporter) {
		return nil, fmt.Errorf("unauthorized demand reporter: %s", msg.Reporter)
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	height := uint64(sdkCtx.BlockHeight())

	for _, report := range msg.Reports {
		signal, _ := m.keeper.GetOrCreateDemandSignal(ctx, report.Domain, report.Subject)
		signal.QueryCount += report.Queries
		signal.FulfilledCount += report.Fulfilled
		signal.UnfulfilledCount += report.Unfulfilled
		signal.EpochQueryCount += report.Queries
		signal.EpochUnfulfilled += report.Unfulfilled
		signal.LastQueryBlock = height
		if err := m.keeper.SetDemandSignal(ctx, signal); err != nil {
			return nil, fmt.Errorf("failed to store demand signal: %w", err)
		}
	}

	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"zerone.knowledge.demand_reported",
		sdk.NewAttribute("reporter", msg.Reporter),
		sdk.NewAttribute("report_count", fmt.Sprintf("%d", len(msg.Reports))),
	))

	return &types.MsgReportDemandResponse{}, nil
}

// ─── Query satisfaction handlers ────────────────────────────────────────────

func (m *msgServer) RateFact(ctx context.Context, msg *types.MsgRateFact) (*types.MsgRateFactResponse, error) {
	// Validate memo length
	if len(msg.Memo) > 256 {
		return nil, fmt.Errorf("memo exceeds 256 characters")
	}

	// Verify fact exists
	fact, found := m.keeper.GetFact(ctx, msg.FactId)
	if !found {
		return nil, fmt.Errorf("fact not found: %s", msg.FactId)
	}

	// Verify query receipt (proof-of-query)
	if !m.keeper.HasQueryReceipt(ctx, msg.Rater, msg.FactId) {
		return nil, fmt.Errorf("no query receipt: you must query a fact before rating it")
	}

	// Prevent double-rating: consume the receipt
	if err := m.keeper.ConsumeQueryReceipt(ctx, msg.Rater, msg.FactId); err != nil {
		return nil, fmt.Errorf("failed to consume receipt: %w", err)
	}

	// Apply rating
	if msg.Useful {
		fact.SatisfactionUp++
		fact.SatisfactionUpEpoch++
	} else {
		fact.SatisfactionDown++
		fact.SatisfactionDownEpoch++
	}

	if err := m.keeper.SetFact(ctx, fact); err != nil {
		return nil, fmt.Errorf("failed to update fact: %w", err)
	}

	sdkCtx := sdk.UnwrapSDKContext(ctx)
	sdkCtx.EventManager().EmitEvent(sdk.NewEvent(
		"zerone.knowledge.fact_rated",
		sdk.NewAttribute("fact_id", msg.FactId),
		sdk.NewAttribute("rater", msg.Rater),
		sdk.NewAttribute("useful", fmt.Sprintf("%t", msg.Useful)),
	))

	return &types.MsgRateFactResponse{}, nil
}
