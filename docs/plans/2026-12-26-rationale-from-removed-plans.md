# What ten removed plans were for

Written on 26 December 2026. Thirty coding plans were removed that day. They were step-by-step instructions
for an agent. Ten of them had no separate design document, so their goal and architecture are kept here, as
written at the time, with a link to each full plan in history. They describe the design of their date, not
current behaviour: read the module source and its tests for that.

Comments in the source cite round numbers such as R29-3 or R31-2. The [round prompts](https://github.com/cambridgetcg/zerone-core/tree/2ac64a394df7a885d080d742897e3fccd182c2e1/prompts) and
the [removed plans](https://github.com/cambridgetcg/zerone-core/tree/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans) hold their text.

## R17-2: x/gov Extensions — Variable N-of-M Multisig + Phase Tracking

Dated 2026-02-24. [Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-24-R17-2-gov-extensions.md)

Goal: Extend x/gov to support phase-aware variable multisig for research fund proposals, distinct voter tracking, and live exit condition monitoring.

Architecture: The existing 2-of-2 research spend voting extends to N-of-M (2-of-3 → 3-of-5 → LIP) based on `ResearchFundGovernanceState.CurrentPhase`. Community seat votes are tracked in a separate KV store keyed by `{proposalID}\x00{voter}`. Distinct LIP voters are tracked in an append-only KV store. Cross-module queries (staking, emergency, bank) provide live metrics for exit condition checking.

## R20-6 Agent Demand Signal

Dated 2026-02-25. [Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-25-R20-6-agent-demand-signal.md)

Goal: Add agent demand signal tracking, auto-generated knowledge bounties, and demand-weighted energy income to the knowledge module.

Architecture: Agents report query demand via `MsgReportDemand`. Unfulfilled demand accumulates; at epoch boundaries, if a domain/subject pair exceeds the bounty threshold, a `KnowledgeBounty` is auto-created from the protocol treasury. When a new fact matches a bounty's subject, the submitter claims the reward. High-demand subjects boost energy income via a demand multiplier.

## R26-5 Auto-Resolution for Research and Bounties

Dated 2026-02-27. [Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-27-R26-5-research-resolution.md)

Goal: Enable automatic resolution of research submissions and bounty fulfillment via EndBlocker, eliminating the governance-only bottleneck.

Architecture: Two new keeper methods (`AutoResolveResearch`, `AutoFulfillBounties`) extract the proven accept/reject/slash/payout logic from `msg_server.go` and run in EndBlocker each block. Proto changes add `claimed_at` to Bounty and `bounty_fulfillment_period_blocks` to Params.

## R29-2 — Epistemic Temperature

Dated 2026-02-28. [Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-28-R29-2-epistemic-temperature.md)

Goal: Add per-domain epistemic temperature that couples the conformity/vindication systems (yin) with confidence growth/caps (yang), so that unchallenged consensus slows confidence growth and successful dissent earns faster growth.

Architecture: Store a `DomainEpistemicState` per domain (JSON at prefix `0x53`). At each fitness epoch, update temperature based on conformity streaks (cooling) and vindication events (heating), with natural decay toward neutral. Temperature modulates confidence caps via the existing `ClampConfidence` method and growth rates via a new `AdvanceConfidence` method that runs at `ConfidenceGrowthEpoch` intervals.

## R29-4 Correction Confidence

Dated 2026-02-28. [Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-28-R29-4-correction-confidence.md)

Goal: Add correction outcome tracking and confidence scoring so the alignment module earns or loses autonomous correction authority based on demonstrated competence.

Architecture: New `CorrectionOutcome` type stored at `correction_outcome/{height}/{dimension}`. Outcomes evaluated in EndBlocker at each observation point by comparing pre/post-correction dimension scores. Confidence score (success rate over sliding window) modulates `MaxAutoApplyMagnitudeBps` and `ObservationIntervalBlocks` dynamically. New gRPC query and CLI command expose the confidence state.

## R29-6 Adaptive Pacing (動靜)

Dated 2026-02-28. [Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-02-28-R29-6-adaptive-pacing.md)

Goal: Wire alignment health signals across all modules so the system breathes as one — degraded health slows creation and speeds analysis; healthy restores normal pace.

Architecture: The alignment module exposes a `GetGlobalPacingMultiplier(ctx) (creationBps, analysisBps)` method. Four consuming modules (knowledge, capture_defense, partnerships, discovery) hold a `PacingKeeper` interface reference and adjust their interval-based processing accordingly. Global pacing sets the floor; domain-specific conditions (R29-1 carrying capacity) can only tighten further. All pacing via BPS (1,000,000 = 100%).

## ToK Foundation

Dated 2026-05-09. [Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-05-09-tok-foundation-plan.md)

Goal: Bind TC1, TC2, TC3, TC5 of `docs/TOK_SUBSTRATE.md` by delivering the ToK extraction foundation: `ToKSelector` grammar, `BundleToK` headline endpoint, snapshot-root commitment, native graph serialisation, position/voice layer updates, and four invariant tests.

Architecture: Mirrors the Wave 7 `TrainingManifest` pattern in `x/knowledge/keeper/training_manifest.go` — a three-stage pipeline (`SelectToKIds` → `ComputeToKSnapshotRoot` → `AssembleToKBundle`) where the snapshot root is computed from sorted node IDs + sorted edge IDs with domain-tagged Merkle, and verification is trust-minimised by re-derivability from IDs alone. The selector union is added to `proto/zerone/knowledge/v1/`; keeper logic extends `x/knowledge/keeper/`; the trainer-facing endpoint is `BundleToK(selector)` exposed via gRPC and CLI. Existing `DescendantTree`/`ProofTree` graph traversal in `grpc_query.go` is reused, not duplicated.

## Sponsorship MVP — Patron-Funded Work Bounties

Dated 2026-05-10. [Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-05-10-sponsorship-mvp.md)

Goal: New `x/sponsorship` module. A sponsor escrows ZRN against a typed bounty (domain + per-artifact price + target count + window). Verified facts in that domain submitted during the window trigger payouts from escrow to the fact submitter. Sponsor can cancel and reclaim remaining. No new mint pathway — sponsorship circulates existing supply, verification is the gate.

Architecture: Three types — `BountyOrder` (sponsor's commitment + remaining escrow), `BountyFulfillment` (per-payout record), and a module account holding escrowed funds. Three messages — `MsgCreateBountyOrder` (escrow lock), `MsgFulfillBounty` (verification-gated payout), `MsgCancelBountyOrder` (refund). Knowledge keeper is consulted read-only to check fact validity. Bank keeper handles escrow lock and payout. Single-mint-entry invariant preserved (no `MintWithCap` calls in this module).

## ToK Cascade Bundling

Dated 2026-05-10. [Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-05-10-tok-cascade-bundling-plan.md)

Goal: Bind TC4 of `docs/TOK_SUBSTRATE.md` ("the graph carries its disprovals") by delivering cascade-bundling on top of Plan 1: a `CascadeReplay` selector, persistent `StatusTransition` and `CascadeEvent` records, a V2 snapshot root that commits to the disproval-graph alongside the support-graph, and two invariant tests that prevent disproven facts from ever being curated out of the substrate.

Architecture: Plan 1 ships the *support-graph* — descendants/ancestors via `SUPPORTS|REQUIRES|REFINES|GENERALIZES|CITES` edges, deliberately filtering out `CONTRADICTS|SUPERSEDES` so the support cone stays clean. Plan 2 layers the *disproval-graph* on top: a parallel selector (`CascadeReplay`) that walks `CONTRADICTS|SUPERSEDES` edges from a disproven root, materialises the cascade events that fired when the disproof landed, and ships vindication records + supersession chains for every node in the bundle. The two graphs are bundled together in one `ToKBundle` whose snapshot root commits to both — a trainer that asks for `RootedSubtree` gets the support-graph; a trainer that asks for `CascadeReplay` gets the disproval-graph; both are pinned by re-derivable Merkle roots.

## Useful Work Elevation — Stage 1: LIP-Gated Late Bootstrap Entries

Dated 2026-05-10. [Full plan](https://github.com/cambridgetcg/zerone-core/blob/2ac64a394df7a885d080d742897e3fccd182c2e1/docs/plans/2026-05-10-useful-work-elevation-stage-1.md)

Goal: Allow late-arriving legitimate participants to receive bootstrap seeds via governance-gated `MsgAddBootstrapEntry`, eliminating whitelist-immutability without compromising "no insider position" doctrine. Also fix a precondition bug: bootstrap pots created at genesis are currently expired by `ProcessPotExpiry` at the start of block 1, before any tx in block 1 can claim — they're structurally unclaimable in production.

Architecture: Two surface changes to `x/claiming_pot`: 1. `ProcessPotExpiry` skips pots with the `bootstrap-` ID prefix. Bootstrap pots are participation seeds and never auto-expire (they transition to `DEPLETED` only via successful claim). This fixes the existing genesis bug and also gives late-add bootstrap pots an indefinite claim window. 2. New authority-gated `MsgAddBootstrapEntry` accepts a list of bech32 addresses, creates one bootstrap pot per address (using `MakeBootstrapPotForAgent` with the current block height), and is idempotent — re-running with the same address skips rather than double-creating. Authority is the governance account (same authority surface as `MsgCreatePot`).
