# Why six February 2026 features exist

These six features had an implementation plan and no design document. The plans were step-by-step coding
instructions for an agent and were removed on 26 December 2026. Their goal and architecture are kept here,
as written at the time, with a link to each full plan in history. This is a record, not current behaviour:
read the module source and its tests for that.

## R17-2: x/gov Extensions — Variable N-of-M Multisig + Phase Tracking

Goal: Extend x/gov to support phase-aware variable multisig for research fund proposals, distinct voter tracking, and live exit condition monitoring.

Architecture: The existing 2-of-2 research spend voting extends to N-of-M (2-of-3 → 3-of-5 → LIP) based on `ResearchFundGovernanceState.CurrentPhase`. Community seat votes are tracked in a separate KV store keyed by `{proposalID}\x00{voter}`. Distinct LIP voters are tracked in an append-only KV store. Cross-module queries (staking, emergency, bank) provide live metrics for exit condition checking.

[Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-24-R17-2-gov-extensions.md)

## R20-6 Agent Demand Signal

Goal: Add agent demand signal tracking, auto-generated knowledge bounties, and demand-weighted energy income to the knowledge module.

Architecture: Agents report query demand via `MsgReportDemand`. Unfulfilled demand accumulates; at epoch boundaries, if a domain/subject pair exceeds the bounty threshold, a `KnowledgeBounty` is auto-created from the protocol treasury. When a new fact matches a bounty's subject, the submitter claims the reward. High-demand subjects boost energy income via a demand multiplier.

[Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-25-R20-6-agent-demand-signal.md)

## R26-5 Auto-Resolution for Research and Bounties

Goal: Enable automatic resolution of research submissions and bounty fulfillment via EndBlocker, eliminating the governance-only bottleneck.

Architecture: Two new keeper methods (`AutoResolveResearch`, `AutoFulfillBounties`) extract the proven accept/reject/slash/payout logic from `msg_server.go` and run in EndBlocker each block. Proto changes add `claimed_at` to Bounty and `bounty_fulfillment_period_blocks` to Params.

[Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-27-R26-5-research-resolution.md)

## R29-2 — Epistemic Temperature

Goal: Add per-domain epistemic temperature that couples the conformity/vindication systems (yin) with confidence growth/caps (yang), so that unchallenged consensus slows confidence growth and successful dissent earns faster growth.

Architecture: Store a `DomainEpistemicState` per domain (JSON at prefix `0x53`). At each fitness epoch, update temperature based on conformity streaks (cooling) and vindication events (heating), with natural decay toward neutral. Temperature modulates confidence caps via the existing `ClampConfidence` method and growth rates via a new `AdvanceConfidence` method that runs at `ConfidenceGrowthEpoch` intervals.

[Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-28-R29-2-epistemic-temperature.md)

## R29-4 Correction Confidence

Goal: Add correction outcome tracking and confidence scoring so the alignment module earns or loses autonomous correction authority based on demonstrated competence.

Architecture: New `CorrectionOutcome` type stored at `correction_outcome/{height}/{dimension}`. Outcomes evaluated in EndBlocker at each observation point by comparing pre/post-correction dimension scores. Confidence score (success rate over sliding window) modulates `MaxAutoApplyMagnitudeBps` and `ObservationIntervalBlocks` dynamically. New gRPC query and CLI command expose the confidence state.

[Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-28-R29-4-correction-confidence.md)

## R29-6 Adaptive Pacing (動靜)

Goal: Wire alignment health signals across all modules so the system breathes as one — degraded health slows creation and speeds analysis; healthy restores normal pace.

Architecture: The alignment module exposes a `GetGlobalPacingMultiplier(ctx) (creationBps, analysisBps)` method. Four consuming modules (knowledge, capture_defense, partnerships, discovery) hold a `PacingKeeper` interface reference and adjust their interval-based processing accordingly. Global pacing sets the floor; domain-specific conditions (R29-1 carrying capacity) can only tighten further. All pacing via BPS (1,000,000 = 100%).

[Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-28-R29-6-adaptive-pacing.md)
