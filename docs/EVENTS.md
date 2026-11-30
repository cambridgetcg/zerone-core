# Zerone Event Reference

All state-changing operations on Zerone emit queryable events following the
`zerone.<module>.<action>` naming convention. Every attribute value is a string
(CometBFT requirement). Events are deterministic: identical input produces
identical events.

---

## Table of Contents

- [alignment](#alignment)
- [auth](#auth)
- [capture_challenge](#capture_challenge)
- [capture_defense](#capture_defense)
- [claiming_pot](#claiming_pot)
- [counterexamples](#counterexamples)
- [creed](#creed)
- [emergency](#emergency)
- [gov](#gov)
- [home](#home)
- [ibcratelimit](#ibcratelimit)
- [karma](#karma)
- [knowledge](#knowledge)
- [liquiditypool](#liquiditypool)
- [ontology](#ontology)
- [qualification](#qualification)
- [staking](#staking)
- [substrate_bridge](#substrate_bridge)
- [tokens](#tokens)
- [vesting_rewards](#vesting_rewards)
- [WebSocket Subscriptions](#websocket-subscriptions)
- [Transaction Indexing](#transaction-indexing)
- [Block Explorer Compatibility](#block-explorer-compatibility)

---

## alignment

### zerone.alignment.params_updated
Governance parameter update.
- `authority` -- governance address

### zerone.alignment.activated
Module enabled or disabled.
- `authority` -- governance address
- `enabled` -- `"true"` or `"false"`
- `creed_commitment` -- "11, 12"

### zerone.alignment.observation_recorded
*EndBlock.* Periodic AHI observation completed.
- `height` -- block height
- `composite_score` -- composite alignment score (BPS)
- `category` -- health category (`healthy`, `degraded`, `critical`; with the
  `unobserved_health_enabled` marker, `not_observed` when registry presence is
  unavailable or the custom staking registry is empty, including no active
  validators only when there are also no inactive entries)
- `correction_count` -- number of corrections generated (currently advisory)
- `observation_count` -- cumulative observation count
- `creation_multiplier_bps`, `analysis_multiplier_bps` -- stored pacing
  multipliers. With Q1 selected they describe this observation, not the previous
  category; `not_observed` is neutral (1,000,000 / 1,000,000). Raw scores and
  advisory corrections remain recorded and are not proof of observed health.

With Q1 selected, health below `CriticalThreshold` is critical, and below
`DegradedThreshold` is degraded. At or above `HealthyThreshold` it is healthy.
Between the degraded and healthy thresholds, a previously healthy chain stays
healthy; otherwise it is degraded until recovery (including a first sample).

---

### zerone.alignment.correction_confidence_updated
Correction confidence recalculated for a category after an observation cycle.
- `category` -- alignment category
- `confidence_bps` -- updated confidence in basis points
- `effective_max_magnitude` -- effective max magnitude based on confidence

### zerone.alignment.correction_governance_required
Correction magnitude exceeds auto-apply threshold; governance proposal required.
- `dimension` -- alignment dimension
- `direction` -- correction direction
- `effective_max` -- effective maximum magnitude
- `magnitude` -- proposed magnitude
- `parameter` -- target parameter
- `reason` -- why governance is required
- `creed_commitment` -- "11"

### zerone.alignment.correction_outcome_recorded
Result of a correction recorded for confidence tracking.
- `dimension` -- alignment dimension
- `height` -- block height of observation
- `magnitude` -- correction magnitude applied
- `score_after` -- score after correction
- `score_before` -- score before correction
- `successful` -- `"true"` or `"false"`
- `creed_commitment` -- "11"

### zerone.alignment.network_health_critical
Network health composite dropped to critical level; defensive pacing activated.
With `unobserved_health_enabled`, also emitted on the first genuine observation
of a chain born critical, or on `not_observed` → `critical`. Not repeated while
critical persists. An empty registry alone never emits it on the Q1 path.
- `analysis_multiplier_bps` -- pacing multiplier for analysis in BPS
- `composite` -- composite health score
- `creation_multiplier_bps` -- pacing multiplier for creation in BPS
- `height` -- block height

### zerone.alignment.network_health_degraded
Network health composite transitioned from healthy to degraded. With Q1 selected
this uses `DegradedThreshold`, not the healthy threshold, and reports the new
observation's pacing multipliers.
- `analysis_multiplier_bps` -- pacing multiplier for analysis in BPS
- `composite` -- composite health score
- `creation_multiplier_bps` -- pacing multiplier for creation in BPS
- `height` -- block height

### zerone.alignment.network_health_recovered
Network health composite returned to healthy range.
- `analysis_multiplier_bps` -- pacing multiplier for analysis in BPS
- `composite` -- composite health score
- `creation_multiplier_bps` -- pacing multiplier for creation in BPS
- `height` -- block height

### zerone.alignment.growth_pressure_detected
Verification backlog exceeded 150% of active facts; knowledge quality penalty applied (R31-1 Wood→Earth).
- `pending_ratio_bps` -- pending-to-active claim ratio in BPS
- `quality_penalty_applied` -- `"true"` or `"false"`
- `creed_commitment` -- "4"

### zerone.alignment.correction_advisory
Correction magnitude is below `AdvisoryMagnitudeBps`; recorded as advisory only (L7 banding).
- `dimension` -- alignment dimension
- `parameter` -- target parameter
- `direction` -- correction direction
- `magnitude` -- proposed magnitude
- `advisory_threshold` -- configured advisory ceiling
- `creed_commitment` -- "11"

### zerone.alignment.verification_health_observed
Verification throughput and dispute rate observed by the governance sensor (R31-2 Fire→Earth).
- `throughput_bps` -- verification throughput in BPS
- `dispute_rate_bps` -- dispute rate in BPS
- `creed_commitment` -- "4"

## auth

### zerone.auth.account_registered
New account registered on-chain.
- `address` -- bech32 address
- `did` -- decentralized identifier
- `account_type` -- `human` or `agent`

### zerone.auth.key_rotated
Key rotation performed.
- `sender` -- account address
- `key_type` -- key type rotated
- `version` -- new key version

### zerone.auth.account_frozen
Account frozen by authority.
- `address` -- frozen account
- `frozen_by` -- freezer address
- `reason` -- freeze reason

### zerone.auth.account_unfrozen
Account unfrozen.
- `address` -- unfrozen account
- `unfrozen_by` -- unfreezer address

### zerone.auth.params_updated
Governance parameter update.
- `authority` -- governance address

---

## capture_challenge

### zerone.capture_challenge.challenge_submitted
Capture challenge submitted.
- `challenge_id` -- challenge ID
- `challenger` -- challenger address
- `domain` -- challenged domain
- `stake` -- bond amount
- `evidence_deadline` -- evidence deadline block
- `review_deadline` -- review deadline block

### zerone.capture_challenge.evidence_added
Evidence added to challenge.
- `challenge_id` -- challenge ID
- `challenger` -- challenger address
- `evidence_count` -- total evidence count

### zerone.capture_challenge.challenge_resolved
Challenge resolved with outcome.
- `challenge_id` -- challenge ID
- `outcome` -- resolution outcome
- `reward_amount` -- reward paid
- `slash_amount` -- amount slashed

### zerone.capture_challenge.bounty_pool_funded
Bounty pool funded.
- `domain` -- domain funded
- `sender` -- funder address
- `amount` -- funded amount
- `new_balance` -- pool balance after

---

### zerone.capture_challenge.auto_challenge_submitted
Automatic capture challenge triggered by detection module.
- `challenge_id` -- unique challenge identifier
- `domain` -- flagged domain
- `hhi` -- Herfindahl-Hirschman Index value
- `risk_score` -- capture risk score

### zerone.capture_challenge.capture_confirmed
Capture challenge resolved with capture confirmed.
- `challenge_id` -- unique challenge identifier
- `domain` -- confirmed-captured domain
- `creed_commitment` -- "9"

### zerone.capture_challenge.params_updated
Governance parameter update.
- `authority` -- governance address

### zerone.capture_challenge.expiry_refund_pending
With challenge accounting enabled, an overdue UNDER_REVIEW challenge could not
commit its refund and EXPIRED status atomically. Emitted on the parent context
after discarding the failed attempt, at the review deadline and every 100 blocks
after that deadline while an attempt fails. Refunds are still retried every block;
silence between announcements is not evidence of payment. No event is emitted
for successful expiry or with the activation marker absent. Raw error text is
logged, not included in this deterministic event. Malformed retained records can
also remain pending; `stake` is the stored value, not a validated payment amount.
- `challenge_id` -- retained challenge ID
- `domain` -- challenged domain
- `stake` -- retained stake string in uzrn
- `review_deadline` -- review deadline block

## capture_defense

### zerone.capture_defense.verification_recorded
Verification round recorded.
- `domain` -- verified domain
- `round_id` -- round ID
- `validator_count` -- participating validators
- `block_height` -- block height
- `creed_commitment` -- "9"

### zerone.capture_defense.domain_analyzed
Domain analysis completed.
- `domain` -- analyzed domain
- `risk_score` -- computed risk score
- `hhi` -- Herfindahl-Hirschman Index
- `flagged` -- `"true"` or `"false"`
- `creed_commitment` -- "9"

---

### zerone.capture_defense.domain_formation_bonus_set
Partnership formation bonus applied to a flagged domain to encourage decentralisation.
- `bonus_bps` -- bonus in basis points
- `domain` -- target domain
- `expiry_height` -- block height when bonus expires
- `reason` -- why bonus was set
- `creed_commitment` -- "9"

### zerone.capture_defense.params_updated
Governance parameter update.
- `authority` -- governance address

### zerone.capture_defense.structural_immunity_updated
Domain structural immunity recalculated based on partnership density.
- `adjusted_hhi` -- HHI after immunity adjustment
- `domain` -- target domain
- `formation_bonus_active` -- `"true"` or `"false"`
- `partnership_density` -- partnership count in domain
- `raw_hhi` -- HHI before adjustment
- `creed_commitment` -- "9"

### zerone.capture_defense.activity_threshold_relaxation
Effective HHI threshold raised for a high-activity domain (R31-2 Fire→Metal).
- `domain` -- target domain
- `base_hhi_threshold` -- base HHI threshold
- `effective_hhi_threshold` -- relaxed HHI threshold actually used
- `verification_activity_bps` -- measured activity in BPS
- `creed_commitment` -- "9"

## claiming_pot

### zerone.claiming_pot.pot_created
Claiming pot created.
- `pot_id` -- pot ID
- `name` -- pot name
- `total_amount` -- total claimable amount

### zerone.claiming_pot.pot_claimed
Tokens claimed from a pot. Commitment 20 (issuance follows participation):
every uzrn announced by this event was minted on demand through
`x/vesting_rewards.MintWithCap` when the agent called `MsgClaim` — never
pre-funded. The claiming_pot module account is a transient conduit that
holds the minted coins for the duration of one transaction before
forwarding to the claimant.
- `pot_id` -- pot ID (bootstrap pots use the `bootstrap-` prefix)
- `claimant` -- claimant address
- `amount` -- claimed amount in uzrn
- `creed_commitment` -- "20"

### zerone.claiming_pot.update_pot_params
Governance parameter update.
- `authority` -- governance address

### zerone.claiming_pot.bootstrap_entry_added
Emitted when the gov authority or configured, governance-revocable bootstrap
registrar admits a late participant via `MsgAddBootstrapEntry`. One event per
address newly added (not per request); skipped duplicates emit nothing.
Commitment 20 (extended): admission is bounded and observable, and the
participant set is not closed at genesis.
- `address` -- bech32 address of the newly-admitted agent
- `pot_id` -- `bootstrap-<address>` (the deterministic per-agent pot ID)
- `block` -- block height at which the entry was added
- `creed_commitment` -- "20"

---

## counterexamples

### zerone.counterexamples.proposed
A new counterexample was proposed against an existing fact. Pairs the fact with a wrong claim, an error type, and reasoning — alignment-by-structure material that the chain will pay for if validators affirm. Embodies commitment 15 (counterexamples are part of the corpus): the chain treats wrong-and-why as first-class corpus content, not a footnote.
- `counterexample_id` -- chain-assigned id
- `fact_id` -- the parent fact this counterexample pairs against
- `author` -- bech32 of the proposer (whose bond is at risk)
- `error_type` -- categorical kind of error (e.g. methodology mis-application)
- `creed_commitment` -- "15"

### zerone.counterexamples.validation_recorded
A qualified validator cast a vote (affirm or reject) on a proposed counterexample. One validator, one vote per counterexample. Composite affirm/reject totals are surfaced on `resolved` once the supermajority threshold is met.
- `validation_id` -- chain-assigned id of this individual vote
- `counterexample_id` -- the counterexample being voted on
- `validator` -- bech32 of the validator
- `affirm` -- "true" if the validator affirms the counterexample, "false" if rejecting
- `creed_commitment` -- "15"

### zerone.counterexamples.resolved
A counterexample reached `min_votes` and resolved. Status flips to VALIDATED if the affirm fraction met the supermajority threshold, REJECTED otherwise. A VALIDATED counterexample contributes to its parent fact's TVW multiplier — the chain pays meaningfully more for facts that come with alignment-supporting structure.
- `counterexample_id` -- the resolved counterexample
- `status` -- "COUNTEREXAMPLE_STATUS_VALIDATED" | "COUNTEREXAMPLE_STATUS_REJECTED"
- `validations` -- final affirm count
- `rejections` -- final reject count
- `resolved_at_block` -- block at which resolution committed
- `creed_commitment` -- "15"

---

## creed

### zerone.creed.pinned
A canonical creed version was anchored on chain. It carries the proposed
SHA256 hash, an optional source LIP, and the commitment count. While
`direct_anchor_enabled=true`, a post-genesis gov-authority pin may also have an
empty `source_lip`; emptiness does not prove genesis origin. The event makes
the append-only write observable but does not prove dual-pool approval.
- `version` -- the new canonical version (current+1 at write time)
- `canonical_hash` -- hex-encoded SHA256 of normalized TRUTH_SEEKING.md
- `source_lip` -- LIP id that authorized the amendment (empty for genesis pin)
- `commitment_count` -- number of entries in the per-commitment registry
- `creed_commitment` -- "6,10,19"

### zerone.creed.params_updated
Module parameters updated. When `direct_anchor_enabled` is false, the public
direct handler is sealed and only the internal gov-dispatch path can write.
The published `zerone-1` value is true, and its Creed Amendment category is
not currently configured to advance.
- `authority` -- governance address
- `direct_anchor_enabled` -- "true" | "false"

### zerone.creed.council_member_updated
A Creed Council registry entry was added, updated, or deactivated. This is a
future AI-side vote-routing surface; current ordinary LIP tally does not read
it or enforce separate pool quorum.
- `address` -- bech32 of the seat
- `active` -- "true" | "false"
- `voting_weight_bps` -- 0..1_000_000
- `source_lip` -- LIP id authorizing the change (empty pre-launch / genesis)
- `creed_commitment` -- "19"

---

## emergency

### zerone.emergency.halt_proposed
Application transaction-quarantine ceremony proposed. This does not assert
that CometBFT consensus or block production stopped.
- `ceremony_id` -- ceremony ID
- `proposer` -- proposer address
- `reason` -- halt reason

### zerone.emergency.ceremony_proposal_budget_consumed
An accepted halt, resume, recovery-authorization, or revocation proposal
consumed one unit from the shared per-Guardian and global anti-grief epoch
budgets. Failed transactions do not persist this event or the counter writes.
- `proposer` -- Guardian address whose shared budget was consumed
- `block_height` -- block that accepted the proposal
- `guardian_epoch_count` -- this Guardian's new count in the current epoch
- `global_epoch_count` -- all Guardians' new count in the current epoch

### zerone.emergency.vote_halt
Halt vote cast.
- `ceremony_id` -- ceremony ID
- `voter` -- voter address
- `approve` -- `"true"` or `"false"`

`MsgProposeRevert` and `MsgVoteRevert` are retained only for wire
compatibility and return `ErrUnsafeRevertDisabled`; they emit no
`revert_proposed` or `vote_revert` event.

### zerone.emergency.resume_proposed
An evidence-bound recovery generation was accepted for voting.
- `ceremony_id` -- ceremony ID
- `proposer` -- proposer address
- `halt_ceremony_id` -- active quarantine linkage
- `recovery_generation` -- monotonically increasing generation for this
  `{halt_ceremony_id, proposer}` pair, beginning at `"1"`
- `recovery_manifest_sha256` -- verified, independently anchored
  `RECOVERY_READY` operations-journal head

A later generation is accepted only after the preceding ceremony failed, a
later block has begun, and `recovery_manifest_sha256` has changed. An active or
finalized generation cannot be displaced, and unchanged evidence cannot be
replayed. This bounded O(1) attempt cursor is persisted in consensus state; it
does not emit a separate event.

### zerone.emergency.vote_resume
Resume vote cast.
- `ceremony_id` -- ceremony ID
- `voter` -- voter address
- `approve` -- `"true"` or `"false"`

### zerone.emergency.recovery_authorization_proposed
A Guardian opened a ceremony for one exact expedited SDK-governance recovery
action while application transactions remain quarantined.
- `ceremony_id` -- recovery-authorization ceremony ID
- `halt_ceremony_id` -- active incident/quarantine ID
- `sdk_gov_proposal_id` -- exact next SDK-governance proposal ID
- `generation` -- incident-local authorization generation
- `action_type` -- `software_upgrade`, `cancel_upgrade`, or `revoke`
- `action_sha256` -- domain-separated digest of the exact protobuf action
- `upgrade_plan_sha256` -- digest of the exact target/scheduled plan
- `recovery_manifest_sha256` -- independently reviewed incident evidence head
- `authorized_submitter` -- sole address allowed to submit the SDK proposal

### zerone.emergency.vote_recovery_authorization
A Guardian cast a prevote or affirmative precommit for an exact recovery
authorization.
- `ceremony_id` -- recovery-authorization ceremony ID
- `voter` -- Guardian address
- `approve` -- `"true"` or `"false"`; negative precommits are not admitted

### zerone.emergency.recovery_authorized
Guardian quorum finalized one exact recovery capability. Transaction admission
remains quarantined; this event does not itself schedule or cancel an upgrade.
- `ceremony_id` -- finalized authorization ceremony ID
- `halt_ceremony_id` -- active incident/quarantine ID
- `sdk_gov_proposal_id` -- exact authorized SDK proposal ID
- `generation` -- incident-local authorization generation
- `action_type` -- `software_upgrade` or `cancel_upgrade`
- `action_sha256` -- exact action digest
- `upgrade_plan_sha256` -- exact plan digest
- `recovery_manifest_sha256` -- reviewed incident evidence head
- `superseded_authorization_ceremony_id` -- prior terminal generation, if any
- `authorized_submitter` -- sole permitted SDK proposal submitter
- `transaction_admission` -- `remains_quarantined`

### zerone.emergency.recovery_revoked
Guardian quorum closed a still-live recovery capability. If its SDK proposal
was already submitted, quarantine reconciliation terminalizes it before
execution.
- `ceremony_id` -- revocation ceremony ID
- `revoked_authorization_ceremony_id` -- capability that was closed
- `sdk_gov_proposal_id` -- exact SDK proposal ID
- `action_sha256` -- revoked action digest
- `transaction_admission` -- `recovery_capability_closed`

### zerone.emergency.recovery_authorization_terminal
The exact authorized SDK-governance action reached a terminal outcome, or its
pre-authorized proposal ID was skipped. The capability cannot be reused.
- `authorization_ceremony_id` -- original authorization ceremony ID; absent
  only when the proposal ID was skipped before a proposal record existed
- `sdk_gov_proposal_id` -- exact terminal SDK proposal ID
- `outcome` -- `passed`, `failed`, or `rejected`
- `reason` -- deterministic reconciliation reason

### zerone.emergency.operations_safety_activated
The named upgrade completed the height- and immutable-snapshot-bound emergency
module v1-to-v2 migration.
- `consensus_version` -- `"2"`
- `activation_height` -- named upgrade height
- `h_minus_one_snapshot_sha256` -- complete verified emergency-store snapshot
  digest prepared by the upgrade handler

### zerone.emergency.params_updated
Governance parameter update.
- `authority` -- governance address

### zerone.emergency.ceremony_advanced
Ceremony phase advanced (prevote quorum reached).
- `ceremony_id` -- ceremony ID
- `ceremony_type` -- `halt`, `revert`, `resume`, or
  `recovery_authorization`
- `phase` -- new phase
- `yes_prevote_stake` -- total yes stake

### zerone.emergency.ceremony_finalized
Transaction quarantine or evidence-bound reopening finalized.
- `ceremony_id` -- ceremony ID
- `ceremony_type` -- `halt` or `resume`
- `status` -- resulting chain status
- `block_height` -- finalization block
- `restriction_scope` -- `application_transactions` on halt
- `consensus_continues` -- `"true"` on halt; a capability statement, not
  observed liveness
- `recovery_manifest_sha256` -- present on resume
- `creed_commitment` -- "10"

### zerone.emergency.revert_refused
A legacy finalized height-only revert was refused; transaction quarantine
remains active.
- `ceremony_id` -- ceremony ID
- `target_height` -- unauthenticated legacy target, for audit only
- `status` -- `halted`
- `action` -- forward recovery/social-fork guidance
- `creed_commitment` -- "10"

### zerone.emergency.legacy_revert_normalized
An in-place legacy `revert_voting`/`reverting` state was converted into a
recoverable transaction quarantine without executing rollback.
- `ceremony_id` -- retained legacy incident linkage
- `quarantine_id` -- finalized halt ID when recoverable, otherwise the
  deterministic legacy quarantine marker required by a new resume
- `status` -- `halted`
- `target_height` -- legacy target, for audit only
- `action` -- evidence-bound resume guidance

### zerone.emergency.legacy_quarantine_repaired
An older live quarantined state lacked incident linkage and/or an escalation
start block. BeginBlock repaired the missing metadata without reopening
transaction admission.
- `ceremony_id` -- recovered finalized halt ID or deterministic legacy marker
- `status` -- `halted` or `resume_voting`
- `halt_start_block` -- repaired escalation-clock start

---

## gov

### zerone.gov.custom_transition_hold_activated
The first application-transaction quarantine installed the durable custom
governance review hold.
- `incident_id` -- first incident ID bound to the hold
- `latest_incident_id` -- most recent incident ID
- `incident_count` -- number of incidents folded into the hold
- `incident_lineage_sha256` -- rolling incident-lineage commitment
- `activated_at_block` -- first activation height

### zerone.gov.custom_transition_hold_extended
A later quarantine was folded into the existing durable custom-governance
review hold.
- `incident_id` -- first incident ID retained by the hold
- `latest_incident_id` -- newly folded incident ID
- `incident_count` -- updated incident count
- `incident_lineage_sha256` -- updated rolling lineage commitment
- `activated_at_block` -- original activation height

### zerone.gov.custom_transitions_frozen
Custom governance BeginBlock transitions are frozen during application
quarantine and remain frozen after resume until a future named upgrade
performs complete queue reconciliation. There is no current release message.
- `block_height` -- current block
- `reason` -- `application_transaction_quarantine` or
  `post_quarantine_review_hold`
- `incident_id` -- first incident bound to the hold
- `release_mechanism` -- explicit future named-upgrade requirement

### zerone.gov.lip_submitted
LIP (Living Improvement Proposal) created.
- `lip_id` -- LIP identifier (e.g. `LIP-42`)
- `proposer` -- proposer address
- `category` -- proposal category
- `initial_stake` -- initial stake amount
- `creed_commitment` -- "10, 11"

### zerone.gov.adapter_registration_lip_passed
Adapter-registration LIP passed at quorum; dispatch to substrate_bridge pending Phase-1 wiring.
- `lip_id` -- LIP identifier
- `creed_commitment` -- "20"
- `dispatch_status` -- dispatch state (e.g. `pending_phase1_wiring`)

### zerone.gov.lip_staked
Stake added to LIP.
- `lip_id` -- LIP identifier
- `staker` -- staker address
- `amount` -- staked amount
- `new_stage` -- stage after staking
- `total_staked` -- cumulative stake

### zerone.gov.lip_stage_advanced
LIP manually advanced by proposer.
- `lip_id` -- LIP identifier
- `authority` -- proposer address
- `new_stage` -- new stage
- `creed_commitment` -- "10"

### zerone.gov.vote_cast
Vote cast on LIP in voting stage.
- `lip_id` -- LIP identifier
- `voter` -- voter address
- `option` -- `yes`, `no`, or `abstain`
- `weight` -- stake-weighted vote power
- `creed_commitment` -- "10, 11"

### zerone.gov.lip_withdrawn
LIP withdrawn by proposer.
- `lip_id` -- LIP identifier
- `proposer` -- proposer address
- `creed_commitment` -- "10"

### zerone.gov.params_updated
Governance parameter update.
- `authority` -- governance address

### zerone.gov.lip_stage_transition
*BeginBlock.* Automatic LIP stage transition.
- `lip_id` -- LIP identifier
- `from_stage` -- previous stage
- `to_stage` -- new stage
- `block_height` -- transition block
- `voting_end_block` -- (only when entering voting) voting deadline

### zerone.gov.lip_tallied
*BeginBlock.* LIP voting period ended, tally computed.
- `lip_id` -- LIP identifier
- `outcome` -- `passed` or `failed`
- `yes_stake` -- total yes stake
- `no_stake` -- total no stake
- `abstain_stake` -- total abstain stake
- `unique_voters` -- number of unique voters
- `quorum_met` -- `"true"` or `"false"`

### zerone.gov.lip_execution_failed
*BeginBlock, accounting profile.* An approved LIP's immediate action failed;
its cached target writes/events were discarded and the LIP is `failed`.
- `lip_id` -- LIP identifier
- `category` -- proposal category
- `reason` -- closed, deterministic `execution_error` code

### zerone.gov.research_spend_submitted
Research spend proposal submitted.
- `proposal_id` -- proposal ID
- `proposer` -- proposer address
- `amount` -- requested amount
- `recipient` -- recipient address

### zerone.gov.research_spend_voted
Research spend proposal voted.
- `proposal_id` -- proposal ID
- `voter` -- voter address
- `vote` -- vote option
- `stage` -- proposal stage

### zerone.gov.research_voters_set
Research voter set updated.
- `authority` -- governance address
- `voter1` -- first voter
- `voter2` -- second voter

---

### zerone.gov.community_seat_expired
Community seat term ended.
- `previous_holder` -- outgoing seat holder address
- `seat_index` -- seat position index

### zerone.gov.community_seat_installed
New community seat holder installed.
- `address` -- new seat holder address
- `seat_index` -- seat position index
- `term_end_block` -- block height when term ends

### zerone.gov.community_seat_removed
Community seat holder removed before term end.
- `reason` -- removal reason
- `removed_address` -- removed seat holder address
- `seat_index` -- seat position index

### zerone.gov.community_seat_vacant
Community seat declared vacant.
- `phase` -- current governance phase
- `seat_index` -- seat position index

### zerone.gov.param_change_applied
Governance parameter change successfully applied from LIP.
- `key` -- parameter key
- `lip_id` -- originating LIP identifier
- `module` -- target module
- `value` -- new parameter value

### zerone.gov.param_change_failed
Governance parameter change from LIP failed to apply.
- `key` -- parameter key
- `lip_id` -- originating LIP identifier
- `module` -- target module
- `reason` -- failure reason

### zerone.gov.phase_transition_cancelled
Governance phase transition proposal cancelled.
With halt-reason scoping enabled, due rollbacks recheck the current target and
require gridlock or a valid in-phase `research_fund` halt. Unknown/malformed
evidence alone cannot justify rollback, but never cancels an otherwise justified
rollback. Marker-off processing and the event's attributes are unchanged.
- `lip_id` -- originating LIP identifier
- `reason` -- cancellation reason

### zerone.gov.phase_transition_passed
Governance phase transition approved and scheduled.
- `activation_block` -- block height for activation
- `is_rollback` -- `"true"` or `"false"`
- `lip_id` -- originating LIP identifier
- `target_phase` -- destination governance phase

### zerone.gov.research_fund_phase_rollback
Research fund governance phase rolled back.
- `block` -- current block height
- `cooldown_until` -- block height until which rollback cooldown applies
- `from_phase` -- phase before rollback
- `to_phase` -- phase after rollback

### zerone.gov.research_fund_phase_transition
Research fund governance phase transitioned.
- `block` -- current block height
- `block_height` -- transition block height
- `from_phase` -- previous phase
- `to_phase` -- new phase

### zerone.gov.seat_election_contested_resolved
Contested seat election resolved with a winner.
- `seat_index` -- seat position index
- `winner` -- winning candidate address
- `winner_stake` -- winning candidate stake

### zerone.gov.seat_election_nominated
Candidate nominated for community seat election.
- `candidate` -- nominee address
- `proposal_id` -- election proposal identifier
- `proposer` -- nominator address
- `seat_index` -- seat position index

### zerone.gov.seat_election_runoff_created
Runoff election created between top two candidates.
- `candidate_1` -- first candidate address
- `candidate_2` -- second candidate address
- `runoff_proposal_1` -- first runoff proposal ID
- `runoff_proposal_2` -- second runoff proposal ID
- `seat_index` -- seat position index

### zerone.gov.seat_election_tallied
Seat election votes tallied.
- `no_stake` -- total stake against
- `outcome` -- election result
- `proposal_id` -- election proposal identifier
- `yes_stake` -- total stake in favour

### zerone.gov.seat_election_voted
Vote cast in a seat election.
- `option` -- vote option
- `proposal_id` -- election proposal identifier
- `stake` -- voter stake weight
- `voter` -- voter address

### zerone.gov.seat_election_voting_started
Seat election voting period opened.
- `proposal_id` -- election proposal identifier
- `voting_end_block` -- block height when voting closes

### zerone.gov.seat_nomination_accepted
Seat nomination accepted by candidate.
- `candidate` -- candidate address
- `discussion_end_block` -- block height when discussion period ends
- `proposal_id` -- election proposal identifier

### zerone.gov.seat_nomination_expired
Seat nomination expired without acceptance.
- `candidate` -- candidate address
- `proposal_id` -- election proposal identifier

### zerone.gov.upgrade_scheduled
Historical, pre-retirement event only. Current code must not emit this event
or call `ScheduleUpgrade` from custom `x/gov`.
- `height` -- scheduled upgrade height
- `lip_id` -- originating LIP identifier
- `upgrade_name` -- upgrade plan name

### zerone.gov.custom_upgrade_authority_retired
The coordinated operations-safety upgrade terminalized one or more imported
non-terminal custom upgrade LIPs without calling `ScheduleUpgrade`. This is
one bounded aggregate event, not one event per LIP. Historical records remain
queryable. Activation fails before any retirement mutation if a candidate has
invalid or nonzero aggregate stake, because legacy state has no per-staker
claimant ledger.
- `retired_count` -- number of custom upgrade LIPs terminalized
- `new_stage` -- `failed`
- `stake_reconciliation` --
  `manual: legacy state has no per-staker escrow ledger`
- `canonical_authority` -- `cosmos.gov.v1`

### zerone.gov.proposals_quarantined
*EndBlock.* Application transaction quarantine permanently failed
deadline-due standard SDK governance proposals outside the exact recovery
lane, removed their active/deposit queue entries, and refunded and deleted
their deposits. The sweep covers only the same due range that upstream SDK
governance would otherwise process at the current block time. This includes
proposals admitted before the halt finalized whose deadline falls in the halt
block. Exact expedited proposals containing one `MsgSoftwareUpgrade` or one
`MsgCancelUpgrade` remain eligible for normal SDK tally and execution.

Future-deadline proposals are not scanned or mutated; they remain frozen in
their queues while quarantine blocks their ordinary votes and deposits.
Operators must inventory and review them before reopening admission. Resume
does not erase them. Any already scheduled `x/upgrade` plan must be handled
through the exact recovery upgrade/cancel lane, and retained proposal effects
must be included in the recovery review; upstream governance can process a
retained proposal when its deadline becomes due after resume.

The module emits at most one fixed-shape aggregate event for a nonempty sweep,
not one event per failed proposal.
- `failed_count` -- number of due inactive and active queue entries failed
- `queue_manifest_sha256` -- deterministic lowercase SHA-256 commitment to the
  failed queue domain, deadline, key proposal ID, and value proposal ID entries
- `allowed_lane` -- `expedited_single_upgrade_or_cancel`

### zerone.gov.upgrade_voting_blocked
Compatibility safety event for a legacy custom upgrade LIP that attempted to
enter voting before the coordinated authority-retirement upgrade terminalized
it. New custom upgrade submissions, staking, manual advancement, and plan
attachment already fail closed.
- `lip_id` -- legacy custom LIP identifier
- `reason` -- fail-closed authority error
- `prospective_voting_end_block` -- voting end that was not activated

### zerone.gov.upgrade_schedule_failed
Compatibility safety event if an imported legacy custom upgrade LIP reaches
tally resolution before retirement and the scheduling boundary refuses it.
- `lip_id` -- legacy custom LIP identifier
- `reason` -- fail-closed scheduling error

### zerone.gov.creed_amendment_pin_attached
A candidate `PinnedCreed` payload was attached to a `creed_amendment` LIP. On LIP pass, x/gov will call `x/creed.AnchorPinFromBytes` with this payload (commitment 19: the chain's voice is governance-gated). Voters consent to the payload as it stands at vote-time; mid-flight payload swaps are refused.
- `lip_id` -- LIP this pin attached to
- `canonical_hash` -- hex sha256 of the proposed new TRUTH_SEEKING.md
- `creed_commitment` -- "10,19"

### zerone.gov.creed_amendment_anchored
A passed `creed_amendment` LIP successfully called `x/creed.AnchorPinFromBytes`; the new pin is now canonical. Off-chain observers can compose creed-drift dashboards from this event paired with `zerone.creed.pinned`.
- `lip_id` -- LIP that authorized the amendment
- `canonical_hash` -- hex sha256 of the now-canonical TRUTH_SEEKING.md
- `creed_commitment` -- "10,19"

### zerone.gov.expedited_voting
LIP voting period shortened in response to system health category (R31-2).
- `lip_id` -- LIP identifier
- `target_modules` -- comma-separated target modules
- `health_category` -- system health category at scheduling time
- `base_voting_period` -- base voting period in blocks
- `effective_voting_period` -- expedited voting period in blocks

### zerone.gov.domain_formation_freeze
Authority decree that a domain's formation activity should cool down. Witness-only since the slim cut: enforcement lives on the agenttool layer (x/partnerships retired); the chain keeps the dated, signed record.
- `domain` -- frozen domain
- `duration_blocks` -- freeze duration in blocks
- `expiry_height` -- height at which the freeze expires
- `reason` -- governance-supplied reason

### zerone.gov.adapter_registration_lip_passed
A governance LIP of class `adapter_registration` passed at the correct quorum bar. The LIP is recorded on-chain; dispatch to `x/substrate_bridge` is pending Phase-1 wiring. Commitment 20 (issuance follows participation) — the adapter registration pathway is participation-gated.
- `creed_commitment` -- "20"
- `lip_id` -- the passed LIP identifier
- `dispatch_status` -- "pending_phase1_wiring" — substrate_bridge dispatch not yet wired

## home

### zerone.home.home_created
Agent home created.
- `home_id` -- home identifier
- `owner` -- owner address
- `name` -- home name

### zerone.home.home_updated
Home name or status updated.
- `home_id` -- home identifier
- `owner` -- owner address
- `status` -- new status

### zerone.home.memory_cid_updated
IPFS memory CID updated.
- `home_id` -- home identifier
- `owner` -- owner address
- `cid` -- new IPFS CID

### zerone.home.session_started
Session started for registered key.
- `home_id` -- home identifier
- `session_id` -- session identifier
- `key_hash` -- key hash
- `creed_commitment` -- "7"

### zerone.home.session_ended
Session ended.
- `home_id` -- home identifier
- `session_id` -- session identifier
- `creed_commitment` -- "7"

### zerone.home.key_registered
Key registered to home.
- `home_id` -- home identifier
- `owner` -- owner address
- `key_hash` -- key hash
- `key_type` -- key type
- `role` -- key role

### zerone.home.key_revoked
Key revoked and sessions terminated.
- `home_id` -- home identifier
- `owner` -- owner address
- `key_hash` -- revoked key hash
- `creed_commitment` -- "7"

### zerone.home.guardian_configured
Guardian configuration updated.
- `home_id` -- home identifier
- `owner` -- owner address
- `defense_strategy` -- defense strategy
- `auto_defend` -- auto-defend enabled

### zerone.home.alert_acknowledged
Alert acknowledged by owner or guardian.
- `home_id` -- home identifier
- `alert_id` -- alert identifier
- `signer` -- acknowledger address

### zerone.home.spending_limit_set
Spending limit configured.
- `home_id` -- home identifier
- `owner` -- owner address
- `key_type` -- key type
- `max_amount` -- maximum amount per period
- `period_blocks` -- period length in blocks

---

### zerone.home.params_updated
Governance parameter update.
- `authority` -- governance address

## ibcratelimit

### zerone.ibcratelimit.rate_limit_added
IBC rate limit added.
- `channel_id` -- IBC channel ID
- `denom` -- denomination
- `max_send` -- max send per window
- `max_recv` -- max receive per window
- `window_blocks` -- window length in blocks

### zerone.ibcratelimit.rate_limit_removed
IBC rate limit removed.
- `channel_id` -- IBC channel ID
- `denom` -- denomination

### zerone.ibcratelimit.params_updated
Governance parameter update.
- `authority` -- governance address

---

## karma

### zerone.karma.edge
K-alpha karma recognition edge. The chain acknowledges an act of epistemic
participation (verifying, being cited, corroborating, opening/settling a
pending claim) without pricing it — no magnitude attribute is emitted at
K-alpha; the ledger that prices edges is K-beta. Recognition precedes pricing.
- `beneficiary` -- bech32 address the edge credits
- `kind` -- edge kind (`verify`, `cited`, `corroborate`, `corroborated`, `pending_open`, `pending_settle`, `external`)
- `state` -- `"RECOGNIZED"` for adjudicated recognition (`verify`, `cited`, `corroborate`, `corroborated`); `"ORDINAL"` for counter edges that confer nothing (`pending_open`, `pending_settle`, `external`). ORDINAL is a first-class third state — never sum ORDINAL edges into RECOGNIZED totals (a pending pair means "not yet adjudicated", not recognition)
- `counterparty` -- bech32 address on the other side of the act (may be empty)
- `ref_id` -- the round, fact, or claim id the edge refers to
- `domain` -- knowledge domain (may be empty)
- `register` -- always `"priced-coherence"`: karma records priced coherence and priced reliance, not truth — the circularity confession rides every edge
- `self` -- `"true"` when beneficiary == counterparty (self-dealt recognition; attribute absent otherwise)
- `assessment_basis` -- `valid_review` for policy-1 authenticated review work, including dissent and inconclusive outcomes; `panel_agreement` for policy-0 record-integrity rounds. Neither asserts scientific truth or a completed bank transfer.
- `correct` -- historical pre-record-integrity `verify` edges only, `"true"` when the verifier's vote matched the verdict; omitted when the bit is not cheaply known at the payout site
- `verdict` -- on `pending_settle` edges only, the terminal verdict class (e.g. `VERDICT_ACCEPT`, `VERDICT_INCONCLUSIVE`)

Emission sites and printed gaps:
- `pending_open` fires at every round-creating message — `SubmitClaim`,
  `ChallengeFact`, `ChallengeProvisionalFact`, `SubmitContradiction` — and
  `pending_settle` fires on every terminal close: `CompleteRound` for
  aggregated verdicts (INCONCLUSIVE included) **and** the round-expiry path
  in `AdvanceRoundPhases` when a round dies with too few reveals. The pair
  balances in any event fold.
- `verify` edges follow the paid set (K-4). An INCONCLUSIVE round emits
  `pending_settle` with `verdict=VERDICT_INCONCLUSIVE` and **no** `verify`
  edges — the chain refuses to grade anyone against a verdict it failed to
  reach (K-2). Verifier participation stays visible via `reveal_count` on
  `zerone.knowledge.round_phase_changed` and `reveals` on
  `zerone.knowledge.round_expired`.
- `graded` is **not** emitted at K-alpha: stamping the fail-open-seat bit
  requires per-commit state that only the K-beta ledger adds. Until then a
  fail-open unqualified seat's `verify` edge is indistinguishable from a
  qualified one — a known, printed gap (K-9), not an implied measurement.
- The `corroborate`/`corroborated` pair is two-address farmable (an author
  can file a losing challenge against their own fact from a second address;
  `self` cannot see it). Harmless while edges are unpriced; K-beta pricing
  must apply the counterparty-independence probe and pair cap (design §2.5)
  before this pair carries any magnitude.

---

## knowledge

### zerone.knowledge.submit_claim
Knowledge claim submitted for verification.
- `claim_id` -- claim identifier
- `submitter` -- submitter address
- `domain` -- knowledge domain
- `stake` -- bonded stake
- `content_hash` -- claim content hash

### zerone.knowledge.submit_commitment
Verifier commitment submitted (commit-reveal).
- `round_id` -- verification round ID
- `verifier` -- verifier address
- `committed_at_block` -- commitment block

### zerone.knowledge.submit_reveal
Verifier reveal submitted.
- `round_id` -- verification round ID
- `verifier` -- verifier address
- `vote` -- revealed vote
- `revealed_at_block` -- reveal block

### zerone.knowledge.add_fact
Fact added directly by authority.
- `fact_id` -- fact identifier
- `authority` -- authority address
- `domain` -- knowledge domain
- `category` -- fact category
- `status` -- fact status

### zerone.knowledge.update_params
Governance parameter update.
- `authority` -- governance address

### zerone.knowledge.update_extended_params
Extended parameter update.
- `authority` -- governance address

### zerone.knowledge.challenge_fact
Verified fact challenged, new verification round created. With claim integrity (knowledge v12) a CONTESTED fact can also be challenged, at the same confidence-scaled minimum stake, so a panel decides it.
- `fact_id` -- fact identifier
- `challenger` -- challenger address
- `round_id` -- new verification round ID
- `stake` -- challenge stake
- `reason` -- challenge reason

### zerone.knowledge.challenge_provisional_fact
Provisional fact challenged.
- `fact_id` -- fact identifier
- `challenger` -- challenger address
- `challenge_id` -- challenge identifier
- `stake` -- challenge stake
- `reason` -- challenge reason

### zerone.knowledge.submit_contradiction
Contradiction submitted against a fact.
- `fact_id` -- contradicted fact ID
- `submitter` -- submitter address
- `counter_claim_id` -- counter-claim ID
- `domain` -- knowledge domain
- `stake` -- bonded stake

### zerone.knowledge.domain_proposed
New knowledge domain proposed.
- `name` -- domain name
- `proposer` -- proposer address

### zerone.knowledge.endorse_domain_proposal
Domain proposal endorsed.
- `proposal_id` -- proposal ID
- `endorser` -- endorser address
- `endorser_count` -- total endorsements
- `status` -- proposal status

### zerone.knowledge.domain_proposal_challenged
Domain proposal challenged.
- `domain` -- challenged domain
- `challenger` -- challenger address
- `reason` -- challenge reason

### zerone.knowledge.stratum_registered
Knowledge stratum registered.
- `name` -- stratum name
- `confidence_ceiling` -- maximum confidence (BPS)

### zerone.knowledge.patronize_fact
Fact patronized (funding for continued availability).
- `fact_id` -- fact identifier
- `patron` -- patron address
- `amount` -- patronage amount
- `duration_blocks` -- patronage duration
- `expiry_block` -- patronage expiry block

### zerone.knowledge.propose_research_fund
Research fund proposal created.
- `proposal_id` -- proposal ID
- `proposer` -- proposer address
- `title` -- proposal title
- `amount` -- requested amount
- `recipient` -- recipient address
- `voting_end_block` -- voting deadline

### zerone.knowledge.vote_research_proposal
Vote cast on research fund proposal.
- `proposal_id` -- proposal ID
- `voter` -- voter address
- `vote` -- vote option

### zerone.knowledge.research_proposal_executed
Research fund proposal executed.
- `proposal_id` -- proposal ID

### zerone.knowledge.verification_round_created
*BeginBlock.* New verification round created.
- `round_id` -- round identifier
- `claim_id` -- claim being verified
- `phase` -- initial phase (`COMMIT`)

### zerone.knowledge.verification_round_completed
*BeginBlock.* Verification round completed with verdict.
- `round_id` -- round identifier
- `claim_id` -- verified claim ID
- `verdict` -- round verdict

### zerone.knowledge.fact_created
*BeginBlock.* New fact created from verified claim.
- `fact_id` -- fact identifier
- `claim_id` -- source claim ID
- `domain` -- knowledge domain
- `confidence` -- confidence score (BPS)

### zerone.knowledge.round_phase_changed
*BeginBlock.* Verification round phase transitioned.
- `round_id` -- round identifier
- `phase` -- new phase (`REVEAL` or `AGGREGATION`)
- `reveal_count` -- (AGGREGATION only) number of reveals

### zerone.knowledge.round_expired
*BeginBlock.* Verification round expired with insufficient reveals.
- `round_id` -- round identifier
- `reveals` -- number of reveals received

---

### zerone.knowledge.bootstrap_sponsored
Knowledge review fee sponsored from the bootstrap fund. Consensus transaction
gas and fee requirements still apply.
- `address_claims_used` -- number of claims used by this address
- `claim_id` -- sponsored claim identifier
- `fee_amount` -- fee deducted from bootstrap fund
- `fund_balance_after` -- bootstrap fund balance after sponsorship
- `submitter` -- claim submitter address

### zerone.knowledge.bounty_claimed
Knowledge bounty successfully claimed by a fact submission.
- `bounty_id` -- bounty identifier
- `domain` -- knowledge domain
- `fact_id` -- fulfilling fact identifier
- `reward_amount` -- reward paid
- `subject` -- bounty subject
- `submitter` -- claimant address

### zerone.knowledge.bounty_created
New knowledge bounty posted for a domain.
- `bounty_id` -- bounty identifier
- `demand_count` -- number of demand reports aggregated
- `domain` -- knowledge domain
- `reward_amount` -- reward offered
- `subject` -- bounty subject

### zerone.knowledge.bounty_expired
Knowledge bounty expired without fulfilment.
- `bounty_id` -- bounty identifier
- `domain` -- knowledge domain
- `returned_amount` -- reward returned to creator
- `subject` -- bounty subject

### zerone.knowledge.common_knowledge_added
Common knowledge entry registered for a domain.
- `domain` -- knowledge domain
- `id` -- common knowledge entry identifier
- `penalty_bps` -- novelty penalty in basis points for matching claims
- `subject` -- common knowledge subject

### zerone.knowledge.common_knowledge_removed
Common knowledge entry removed from a domain.
- `domain` -- knowledge domain
- `id` -- common knowledge entry identifier
- `subject` -- common knowledge subject

### zerone.knowledge.conformity_alert
Epistemic diversity alert: domain showing excessive conformity.
- `avg_entropy` -- average entropy score
- `consecutive_epochs` -- number of consecutive low-diversity epochs
- `domain` -- knowledge domain
- `threshold` -- conformity alert threshold

### zerone.knowledge.demand_reported
User reported demand for knowledge in a topic.
- `report_count` -- total reports from this reporter
- `reporter` -- reporter address

### zerone.knowledge.domain_pressure_changed
Carrying capacity pressure updated for a domain.
- `active_count` -- number of active facts
- `capacity` -- domain carrying capacity
- `category` -- pressure category
- `domain` -- knowledge domain
- `pressure_bps` -- pressure in basis points

### zerone.knowledge.duplicate_subject_warning
Claim subject matches an existing fact.
- `existing_fact_id` -- identifier of the existing fact
- `subject` -- duplicate subject text

### zerone.knowledge.epistemic_temperature_changed
Domain epistemic temperature recalculated.
- `category` -- temperature category (hot/neutral/cold)
- `conformity_streak` -- consecutive conformity epochs
- `domain` -- knowledge domain
- `recent_vindications` -- recent vindication count
- `temperature_bps` -- temperature in basis points

### zerone.knowledge.fact_disproven
Established fact disproven via vindication.
- `challenge_claim_id` -- claim ID that disproved the fact
- `disproven_by` -- address that submitted disproving claim
- `fact_id` -- disproven fact identifier
- `creed_commitment` -- "3"

### zerone.knowledge.fact_rated
User rated a fact as useful or not.
- `fact_id` -- rated fact identifier
- `rater` -- rater address
- `useful` -- `"true"` or `"false"`

### zerone.knowledge.fact_relation_created
Semantic relation created between two facts.
- `relation` -- relation type
- `source` -- source fact identifier
- `target` -- target fact identifier

### zerone.knowledge.fact_status_changed
Fact lifecycle status changed (e.g. active to dormant).
- `energy` -- current metabolism energy
- `epoch` -- metabolism epoch
- `fact_id` -- fact identifier
- `new_status` -- new lifecycle status
- `old_status` -- previous lifecycle status
- `reason` -- reason for status change

### zerone.knowledge.fitness_updated
Fact fitness score recalculated.
- `epoch` -- metabolism epoch
- `fact_id` -- fact identifier
- `fitness_label` -- fitness category label
- `fitness_score` -- numeric fitness score
- `query_count_epoch` -- queries received this epoch

### zerone.knowledge.lineage_cascade
Disproven parent fact triggered cascade to child facts.
- `child_at_risk` -- `"true"` or `"false"`
- `child_energy` -- child fact current energy
- `parent_disproven` -- disproven parent fact identifier

### zerone.knowledge.lineage_created
Fact lineage relationship established (child inherits from parent).
- `child_fact_id` -- child fact identifier
- `inherited_fitness` -- fitness inherited from parent
- `lineage_depth` -- depth in lineage tree
- `parent_fact_id` -- parent fact identifier

### zerone.knowledge.lineage_royalty
Royalty payment distributed up the lineage tree.
- `ancestor_fact_id` -- ancestor fact identifier
- `ancestor_submitter` -- ancestor submitter address
- `child_fact_id` -- child fact identifier
- `depth` -- lineage depth from child
- `royalty_amount` -- royalty amount paid

### zerone.knowledge.niche_challenger
New fact challenges the current niche leader.
- `current_leader` -- current niche leader fact ID
- `domain` -- knowledge domain
- `new_fact` -- challenging fact ID
- `niche` -- niche key

### zerone.knowledge.niche_displacement
Niche leader displaced by a fitter fact.
- `displaced_fact` -- displaced leader fact ID
- `domain` -- knowledge domain
- `new_leader` -- new niche leader fact ID
- `niche_key` -- niche identifier

### zerone.knowledge.niche_pruned
Low-fitness fact pruned from niche.
- `fitness` -- fact fitness score at pruning
- `niche_key` -- niche identifier
- `niche_leader_id` -- niche leader fact ID
- `pruned_fact_id` -- pruned fact identifier

### zerone.knowledge.novelty_scored
Claim novelty assessment completed.
- `common_knowledge_match` -- `"true"` or `"false"` — matches common knowledge
- `fact_id` -- assessed fact identifier
- `novelty_score` -- computed novelty score

### zerone.knowledge.qualification_fallback
Insufficient qualified verifiers for a domain; fallback used.
- `domain` -- knowledge domain
- `effective_min_verifiers` -- effective minimum (base `MinVerifiers` + 1, adjusted for capture-challenge overrides)
- `qualified_count` -- number of qualified verifiers found

### zerone.knowledge.review_fee_distributed
Claim review fee split across protocol components.
- `claim_id` -- claim identifier
- `development` -- development fund share
- `fee_amount` -- total fee
- `protocol` -- protocol share
- `research` -- research fund share
- `verifier_pool` -- verifier pool share

### zerone.knowledge.verifier_rewards_accrued
After `knowledge-record-integrity-v1` activation, a terminal review stores its
frozen verifier payment plan. This event records the obligation; payment may
remain pending when the module lacks funds. The primary round carries the exact
amounts and later paid height. Policy-1 rounds include every valid timely reveal,
without agreement-based eligibility or withholding. Missing quorum can still
produce an inconclusive terminal round with a payable review plan.

- `round_id` -- verification round
- `payment_status` -- `pending`

### zerone.knowledge.claim_refund_accrued
After `knowledge-fund-settlement-v1`, a newly funded terminal claim records the
payer's exact positive refund. It includes the refundable challenge deposit and,
when no valid reviews were revealed, the unused review budget. This event records
an obligation; it does not establish that a transfer succeeded.

- `claim_id` -- funded claim identifier
- `round_id` -- verification round
- `recipient` -- original payer
- `amount_uzrn` -- frozen refundable amount
- `payment_status` -- `pending`

### zerone.knowledge.claim_refunded
The recorded refund and any reviewer payments have committed together through
SDK bank transfers. Failure on any leg leaves the entire batch pending and emits
no paid events. A retry cannot recompute the amounts or pay a completed plan twice.

- `claim_id` -- funded claim identifier
- `round_id` -- verification round
- `recipient` -- original payer
- `amount_uzrn` -- actual refund transferred
- `payment_status` -- `paid`
- `paid_at_block` -- successful atomic settlement height

### zerone.knowledge.verifier_rewarded
After record-integrity activation, each event belongs to a successfully settled
atomic verifier batch from the 55% review-fee pool. Every verifier transfer and
the development-fund withholding transfer succeed together. New funded claims
include their refund in that same atomic batch. A failed batch emits
no paid event and remains pending for retry. `amount_uzrn + withheld_uzrn` equals
the verifier's unmodulated pool share.

Legacy events have no `payment_status` or `paid_at_block`. Their amount represents
the calculated obligation, and the event alone does not prove transfer success.

- `verifier` -- rewarded verifier address
- `round_id` -- verification round
- `amount_uzrn` -- uzrn paid after independence modulation when `payment_status=paid`; calculated amount in legacy events
- `withheld_uzrn` -- uzrn withheld by the modulation (`0` if none; withheld value flows to the development fund)
- `payment_status` -- `paid` after record-integrity activation; absent in legacy events
- `paid_at_block` -- successful batch settlement height; absent in legacy events

### zerone.knowledge.role_elasticity_updated
Human/agent role elasticity recalculated for a domain.
- `agent_accuracy_bps` -- agent verification accuracy in BPS
- `agent_bonus_bps` -- agent vote weight bonus in BPS
- `domain` -- knowledge domain
- `human_accuracy_bps` -- human verification accuracy in BPS
- `human_bonus_bps` -- human vote weight bonus in BPS

### zerone.knowledge.vindication_executed
Vindication process completed; majority slashed, minority rewarded.
- `bonus_pool` -- total bonus pool distributed
- `disproven_by` -- address that disproved the fact
- `fact_id` -- vindicated fact identifier
- `majority_slashed` -- total stake slashed from majority
- `minority_count` -- number of minority verifiers rewarded

### zerone.knowledge.vindication_expired
Vindication window expired without resolution.
- `entry_count` -- number of entries in vindication queue
- `fact_id` -- fact identifier
- `creed_commitment` -- "10"

### zerone.knowledge.capacity_penalty_applied
Domain carrying capacity reduced by capture-defense penalty (R31-1 Metal→Wood).
- `domain` -- affected domain
- `base_capacity` -- pre-penalty capacity
- `effective_capacity` -- post-penalty capacity
- `capture_penalty_bps` -- capture penalty in BPS (HHI)
- `reason` -- always `capture_flagged`

### zerone.knowledge.stratum_capacity_applied
Stratum-depth multiplier applied to a domain's carrying capacity (R31-4).
- `domain` -- affected domain
- `stratum_depth` -- ontology depth
- `capacity_multiplier_bps` -- multiplier applied in BPS
- `effective_capacity` -- capacity after multiplier

### zerone.knowledge.mentorship_dividend_applied
Domain energy and capacity boosted by a mentorship graduation (R31-5 Water→Wood).
- `domain` -- target domain
- `mentor` -- mentor address
- `mentee` -- mentee address
- `energy_added` -- energy added to domain
- `total_energy` -- domain total energy after dividend
- `graduations` -- cumulative graduation count

### zerone.knowledge.contradiction_reversed
Target fact restored from CONTESTED to VERIFIED (PROVISIONAL for a conjecture) after the contradicting claim failed. Before claim integrity (knowledge v12): when no other live contradiction remains. With claim integrity on: when no contest reason remains (no standing accepted counter-fact, EXPIRED included, and no dependency refuted at or after the height at which the fact's last surviving challenge opened); other pending contradictions are not reasons, and the transition records `contradiction_reversed` with this claim ID. When that check cannot finish, the fact stays CONTESTED and `contest_check_incomplete` is emitted instead. With claim integrity on it is also emitted when an accepted counter-fact is disproven and no contest reason remains for a fact its CONTRADICTS edge held; that transition records `counterfact_disproven` with the counter-fact ID, and the event carries `reverted_by_fact` instead of `reverted_by_claim`.
- `fact_id` -- fact whose status was restored
- `reverted_by_claim` -- rejected/malformed/inconclusive claim whose side-effect was reversed (absent when `reverted_by_fact` is set)
- `reverted_by_fact` -- claim integrity: the counter-fact whose disproval released the fact

### zerone.knowledge.contradiction_accepted
Claim integrity (knowledge v12): a claim carrying a CONTRADICTS relation was accepted, and its VERIFIED or ACTIVE target moved to CONTESTED. With claim integrity on, `MsgSubmitContradiction` is the only message that admits such a claim; a `MsgSubmitClaim` carrying CONTRADICTS is refused at admission, so one reaches this event only if it was admitted before activation. The target is contested only when the edge stored from the counter-fact to it is CONTRADICTS, the edge that later holds it CONTESTED; a claim that names the same target twice stores one edge, the last relation written. Admission alone changes no fact. The counter-fact stays VERIFIED. The target's transition records `contradiction_accepted` with the counter-claim ID.
- `fact_id` -- target fact now CONTESTED
- `counter_claim_id` -- the accepted contradicting claim
- `counter_fact_id` -- the fact created from it, which carries the CONTRADICTS edge

### zerone.knowledge.contest_check_incomplete
Claim integrity (knowledge v12): the check for whether a CONTESTED fact may be released found no reason and could not finish, so the fact stays CONTESTED. A reason found by either rule (refuted dependency, read first; standing counter-fact) is conclusive and emits nothing, even after items that could not be read. Causes: an unreadable or malformed relation, fact, claim or transition record (the fact's own claim included: a fact accepted from a claim has its dependencies read from that claim), a relation naming a missing fact, a survival whose challenge claim is missing or inconsistent, or the scan bound (100,000 records / 64 MiB per check, counting incoming relations of every type). A relation entry under the fact's index prefix whose record names another fact (such as the edge of an augmentation whose ID extends the fact's) is skipped, not a cause; the prefix scan of a fact with no claim still counts it toward the bound. The same check decides how a challenge that does not refute a fact ends; if it cannot finish, the fact returns to CONTESTED, whatever its standing before the challenge. So a fact with more incoming relations than one check may read stays CONTESTED once a challenge of it ends (a disclosed limitation). When a disproven counter-fact's own relations cannot be listed, the event names the counter-fact and none of its targets is released; the disproval stands.
- `fact_id` -- fact whose check could not finish (or the disproven counter-fact whose relations could not be listed)
- `reason` -- why the check could not finish: up to eight failed reads per rule, a count of the rest, and the bound if a scan stopped there

### zerone.knowledge.confidence_clamped_to_floor
On fact creation, the new fact's confidence was capped to its `dependency_confidence_floor` (ToK Wave 2). Emitted when a proof chain inherits a weaker ceiling than its own verification would give it.
With the consensus-repairs-v2 zero-confidence-floor marker (0x93), resolved supporting citations that contribute zero also clamp and emit this event with `dependency_floor_bps=0`. Missing/unresolved or contradiction-only citations do not create a floor. Marker off retains the historical positive-floor-only event behavior. This is prospective; existing facts are not rewritten.
- `fact_id` -- newly created fact
- `dependency_floor_bps` -- inherited floor in BPS
- `axiom_distance` -- minimum hops to a genesis axiom

### zerone.knowledge.falsification_cascade
A direct descendant of a disproven fact was flipped from VERIFIED/ACTIVE/AT_RISK to CONTESTED (ToK Wave 5). Emitted once per affected descendant.
- `descendant_fact_id` -- fact whose status was set to CONTESTED
- `disproven_fact_id` -- the fact that was disproven
- `challenge_claim_id` -- the challenge claim that triggered disproof
- `edge_relation` -- which support-bearing edge linked them (e.g. `RELATION_TYPE_REQUIRES`)
- `creed_commitment` -- "3"

### zerone.knowledge.corroboration_incremented
Popperian survival counter incremented: a fact withstood a falsification attempt (Phase 2). The fact's `corroboration_count` is epistemically meaningful in a way `confidence` is not — it names the tests the claim has already passed.
- `fact_id` -- fact that survived the challenge
- `challenge_claim_id` -- the (rejected) challenge claim
- `new_count` -- corroboration_count after increment
- `block_height` -- height at which the challenge was resolved
- `creed_commitment` -- "3"

### zerone.knowledge.challenge_inconclusive_restored
A challenge closed without a decisive scientific result. Historical starvation used the EXPIRED path; after review-neutrality activation, INCONCLUSIVE and MALFORMED completions use the same restoration event. The target leaves CHALLENGED without survival, energy or calibration credit, while another active challenge keeps it locked. Established facts regain their type-appropriate status and conjectures remain PROVISIONAL. With claim integrity (knowledge v12) an established fact returns to CONTESTED instead while a contest reason remains (a standing accepted counter-fact, or a dependency refuted at or after the height at which its last surviving challenge opened), or when that check cannot finish (`contest_check_incomplete`), and the transition records `challenge_inconclusive` with the challenge claim ID. Checked failures roll back completion; the active-review scan uses the existing 100,000-record / 64 MiB inventory bounds.
- `fact_id` -- fact restored from CHALLENGED to its type-appropriate standing
- `challenge_claim_id` -- the nondecisive challenge claim

### zerone.knowledge.conjecture_posted
An unsettled proposition entered verification. A conjecture asserts nothing: if the round returns ACCEPT it becomes a fact at `FACT_STATUS_PROVISIONAL` with confidence 0, cites nothing, cannot be cited, is excluded from the training corpus, and pays its proposer nothing on any path. The panel is asked whether the conjecture is **well-posed and falsifiable**, never whether it is true — `panel_question` carries that distinction to verifiers, who would otherwise adjudicate the wrong question. The only paid act against a live conjecture is `MsgChallengeProvisionalFact`.
- `claim_id` -- the conjecture claim
- `round_id` -- verification round opened for it
- `proposer` -- who asked
- `domain` -- domain the question belongs to
- `review_fee` -- non-refundable fee paid at submission, same schedule as any claim
- `falsification_predicate` -- the observation that would kill the conjecture
- `panel_question` -- always `well_posed_and_falsifiable`; names the question the panel must answer
- `creed_commitment` -- "3"

### zerone.knowledge.add_fact_proposed
Wave 16 guardian-veto path. Authority called MsgAddFact while a guardian set is configured and the veto window is positive — instead of materializing the fact immediately, the proposal is queued. Guardians have until `execute_at_block` to call MsgVetoFactInjection. Without veto, the BeginBlocker emits `pending_fact_materialized` when the window closes.
- `pending_id` -- id of the queued PendingFactInjection
- `authority` -- the proposing authority
- `domain`, `category` -- mirrors the proposed fact
- `execute_at_block` -- block at which the proposal materializes if not vetoed

### zerone.knowledge.fact_injection_vetoed
A registered guardian invoked MsgVetoFactInjection during the veto window. The pending fact is removed from the queue; the privileged-action log records the cancellation. The chain no longer relies on a single key being honest for the only path that bypasses the verifier panel.
- `pending_id` -- the cancelled PendingFactInjection id
- `guardian` -- guardian address that cast the veto (must appear in `Params.guardian_addresses`)
- `proposer` -- the original authority that proposed the injection
- `reason` -- audit comment

### zerone.knowledge.pending_fact_materialized
BeginBlocker emitted when a queued fact-injection's veto window expires without a veto. The actual Fact record is written at this point with `status=VERIFIED` (matching the immediate-AddFact path semantics).
- `fact_id` -- id of the now-existing fact
- `proposer` -- the originating authority
- `domain`, `category` -- fact metadata
- `proposed_at_block`, `materialized_at_block` -- proposal vs materialization heights

### zerone.knowledge.invitation_bonus_paid
Emitted when the probe bounty pool pays the flat `InvitationBonusAmount` to a prober who answered a chain-issued stress-test invitation. Fires on any verdict — the chain pays for showing up, not only for winning. Invitation was "current" (fact's `ProbeInvitedAtBlock > 0` and `LastCorroboratedBlock ≤ ProbeInvitedAtBlock`). Converts invitations from demand signals into standing offers.
- `claim_id` -- the challenge claim that answered the invitation
- `challenger` -- challenger address (bonus recipient)
- `fact_id` -- target fact whose invitation was answered
- `amount` -- uzrn paid from the pool (may be less than `InvitationBonusAmount` if the pool is underfunded)
- `creed_commitment` -- "5, 12"

### zerone.knowledge.invitation_bonus_unfunded
Emitted when a current invitation should have paid `InvitationBonusAmount` but
the probe bounty pool paid nothing. Without this event the non-payment is a
silent lie: state says "invited", the prober answered, and the payout promise
quietly failed. Observers of `invitation_bonus_paid` should watch this event
as its truthful negative.
- `claim_id` -- the challenge claim that answered the invitation
- `fact_id` -- target fact whose invitation was answered
- `amount_uzrn` -- the bonus that was due but not paid

### zerone.knowledge.probe_bounty_minted
Historical event: automatic probe issuance stops at review-neutrality activation.
Emitted each block that the Wave 15 BeginBlocker mints uzrn into the dedicated probe bounty pool (`knowledge_probe_bounty_pool` module account). The pool funds successful-probe bonuses via `PayProbeBountyFromPool` — decoupling epistemic-auditing budget from general governance. Minting throttles when the pool reaches `ProbeBountyMaxPoolSize`; the event carries the actual minted amount (may be less than `ProbeBountyMintPerBlock` when the cap clamps issuance).
- `amount` -- uzrn minted this block
- `block` -- block height

### zerone.knowledge.probe_invited
Emitted by the Wave 15 stress-test invitation heartbeat. Each block the chain scans for high-confidence facts that have gone idle longer than `ProbeInvitationIdleThresholdBlocks` and nominates them for external probing. The chain manufactures demand for its own epistemic audit — truth stands firm under challenge because of its nature, and the architecture now actively invites challenge rather than waiting for it.
- `fact_id` -- the fact being nominated for stress-testing
- `domain` -- fact domain (enables domain-scoped prober subscription)
- `confidence` -- current confidence (BPS)
- `corroboration_count` -- survived attacks so far
- `idle_since_block` -- block height of the last probe (or acceptance if never probed)
- `invited_at_block` -- current block height
- `creed_commitment` -- "5"

### zerone.knowledge.challenge_settled
Emitted when a challenge claim's stake is settled after the verification round completes. The verifier reward pool (55%) is distributed separately via `verifier_reward`; this event covers the remaining 45% of the challenger's stake.

Wave 14c inverted the challenge economics to stress-test truth instead of shielding it. Wave 14d added a probe-participation reward so even failed probes earn something — encouraging continuous audit of high-confidence claims.

- `claim_id` -- the challenge claim id
- `challenger` -- challenger address
- `outcome` -- "accepted" (challenge succeeded, fact disproven) or "rejected" (challenge failed)
- `refund` -- uzrn returned to the challenger (accepted path only)
- `reward_bps` -- amplified success bonus; scales with the disproven fact's confidence, peaking at (base + 200%) for max-confidence disproofs (accepted path only)
- `participation_refund` -- 15% of the stake returned to the challenger on failed probes; the chain thanks every audit attempt, not only successful disproofs (rejected path only)
- `to_treasury` -- remainder routed to protocol treasury on failed probes (rejected path only)
- `creed_commitment` -- "4"

### zerone.knowledge.survival_reward_released
Emitted when a fact's escrowed submitter reward is issued because the fact *survived* — either by winning an adversarial challenge or by outlasting its challenge window unchallenged (swept by the knowledge BeginBlocker). Under the survival-gate, nothing mints at acceptance; the submitter reward is escrowed and released only once the fact has withstood falsification, so issuance attaches to survived truth rather than to mere acceptance. The released amount routes through the original accept-time path (knowledge vesting).
- `fact_id` -- the fact whose escrowed reward was released
- `recipient` -- the submitter address receiving the reward
- `amount` -- uzrn released

### zerone.knowledge.survival_reward_cancelled
Emitted when a fact's escrowed submitter reward is cancelled because the fact was disproven before its challenge window closed. Because nothing was minted at acceptance, the clawback is free: the escrow entry is simply deleted and no ZRN ever entered circulation for a claim that did not survive.
- `fact_id` -- the disproven fact whose escrowed reward was cancelled
- `recipient` -- the submitter address that will not be paid

### zerone.knowledge.agent_calibration_updated
Submitter's track record changed — Phase 5 feedback loop. Emitted after round outcomes, corroborations earned, and disprovals. Closes the loop between training-pipeline output and on-chain evaluation.
When calibration smoothing (0x92) is selected, `calibration_score_bps` uses the disproval penalty `DisprovenCount*BPS/(Accepted+1)`. The score remains a panel-history heuristic, not truth. Marker off preserves the historical formula and event bytes; review-neutrality retirement still suppresses these producers. The carrier's score-only recomputation does not replay these events or rewrite fact snapshots.
- `address` -- submitter address
- `account_type` -- "agent" / "human" / "hybrid"
- `total_submissions` -- lifetime submission count
- `accepted` -- lifetime accepted count
- `disproven_count` -- facts disproved post-acceptance
- `corroborations_earned` -- sum across submitter's facts
- `calibration_score_bps` -- computed score in BPS

### zerone.knowledge.model_card_registered
New ModelCard stored (Route B). A trained model has been registered against its TrainingPipeline, naming its deployment agent account and initial eval scores.
- `model_id` -- stable model identifier
- `pipeline_id` -- TrainingPipeline that produced this model
- `route` -- "openweight_fine_tune" | "from_scratch" | "distilled"
- `deployment_address` -- agent account the model runs as
- `owner_address` -- model owner

### zerone.knowledge.model_card_updated
ModelCard re-written (Route B) — eval updates or metadata amendment. Attributes mirror model_card_registered.
- `model_id`, `pipeline_id`, `route`, `deployment_address`, `owner_address`

### zerone.knowledge.model_card_retired
ModelCard flipped to inactive (Route B). Emitted when a model is formally retired from active deployment.
- `model_id`, `pipeline_id`, `route`, `deployment_address`, `owner_address`

### zerone.knowledge.training_pipeline_registered
New training pipeline declared on-chain (Route B Wave 2b). An operator has pinned a corpus snapshot, tokenizer version, and recipe hash for a new training run.
- `pipeline_id`, `operator`, `corpus_snapshot_height`, `tokenizer_version`, `recipe_hash`

### zerone.knowledge.training_pipeline_updated
Training pipeline status or completion amended by its operator (Route B Wave 2b).
- `pipeline_id`, `operator`, `new_status`

### zerone.knowledge.tokenizer_spec_amended
Governance amended the on-chain tokenizer contract (Route B Wave 3a). The caller-supplied version field is ignored; the handler auto-assigns monotonic `new_version = current+1` and pins `ratified_at_block`.
- `new_version` -- auto-assigned version (current+1)
- `canonical_serialisation_version` -- canonical serialisation version of the new spec
- `authority` -- governance authority address that submitted the amendment

### zerone.knowledge.contributions_attributed
Model owner declared the fact IDs consumed by training, creating the reverse fact→model index. New policy-1 records are declarations without computed valuation: `computed_tvw` is zero, calibration snapshots are absent, and any `total_weight` is owner-declared. Historical policy-0 records used corroboration/calibration heuristics.
With calibration smoothing (0x92), newly computed policy-0 TVW honors a present zero calibration snapshot (`Fact.has_calibration_snapshot`), while unknown legacy zeros retain the neutral fallback. Existing contribution records and policy-1 behavior are unchanged; this does not enable disbursement.
- `model_id` -- ModelCard being attributed
- `attributed_by` -- owner (must equal ModelCard.owner_address)
- `fact_count` -- deduplicated fact count actually recorded
- `total_weight` -- owner-declared under policy 1; historical sum or override under policy 0
- `computed_tvw` -- zero under policy 1; historical heuristic under policy 0
- `attribution_policy_version` -- `1` for declaration-only records; absent on historical events
- `rejected_commitments` -- normative commitment IDs excluded from this attribution

### zerone.knowledge.training_attestation_posted
Pipeline operator attested training completion with off-chain telemetry (Route B Wave 3c).
- `pipeline_id` -- TrainingPipeline id
- `attester` -- operator address (must equal pipeline operator)
- `flops_estimate` -- best-effort FLOPs count
- `wallclock_seconds` -- wallclock training time
- `eval_hash` -- sha256 of the evaluation bundle

### zerone.knowledge.augmentation_bounty_created
Historical admission event: new bounties stop at review-neutrality activation; existing escrow remains settleable.
Sponsor opened a bounty for variant reformulations of a target fact (Route B Wave 3e). Up to `max_variants` accepted variants can be paid out.
- `bounty_id` -- stable id
- `sponsor` -- sponsor address
- `target_fact_id` -- the fact whose variants are wanted
- `reward_per_variant` -- payout per accepted variant (uzrn)
- `max_variants` -- hard cap before the bounty auto-deactivates

### zerone.knowledge.augmentation_submitted
A variant was submitted against an augmentation bounty or as a volunteer (Route B Wave 3e). `bounty_id` is empty for volunteer variants.
- `augmentation_id` -- stable id
- `original_fact_id` -- the fact being reformulated
- `bounty_id` -- bounty id (empty for volunteer)
- `submitter` -- submitter address

### zerone.knowledge.augmentation_accepted
Variant accepted (Route B Wave 3e; Wave 4 realignment). Under Wave 4 the acceptance path for bounty augmentations is the finalized verifier-panel verdict (EQUIVALENT or SUPERIOR); this event still fires but the acceptor may be a system-level marker. Volunteer augmentations continue to route through the original fact submitter.
- `augmentation_id`
- `original_fact_id`
- `bounty_id` -- empty for volunteer acceptance
- `acceptor` -- sponsor or original fact submitter

### zerone.knowledge.augmentation_vote_cast
A verifier cast a verdict on a reformulation round (Route B Wave 4d). Sponsor and submitter are rejected with an error and never appear here. `finalized=true` means this vote pushed the panel past the consensus threshold.
- `augmentation_id`
- `verifier` -- voting verifier address
- `vote` -- one of PENDING / EQUIVALENT / SUPERIOR / INFERIOR / DRIFT
- `finalized` -- boolean: did this vote finalize the verdict?

### zerone.knowledge.reformulation_held
With `ReformulationVindicationOrderingEnabled` selected (knowledge key `0x90`),
a pending augmentation has an invalid retained ballot or a positive top-weight
tie after the minimum panel count. No enum preference breaks a tie, including
a tie below the consensus threshold. The record and its ballots are retained.
No hold key or entitlement is created. Any remaining escrow is pooled per
bounty: expiry refunds, sibling payouts and sponsor forfeitures cannot spend
that bounty while a hold remains. Other bounties are not held by this record.
New voting weight can break a tie; invalid retained ballots require a separately
governed resolution. Already finalized verdicts/payments/graph records are not
reconciled, and deleted vindication obligations are not recreated.

Emitted only when a successful vote starts a hold. A continuing hold does not
re-emit on another vote, a sibling's deferred finalization, or any BeginBlock.
The carrier must record pre-existing holds (including invalid retained ballots)
in its one-time census before enabling the marker; a rejected transaction is
not a durable event source. Volunteers have an empty bounty ID. These holds
also apply to NEW exact ties after activation, not just inherited records:
one tied variant can freeze its whole pooled bounty until new voting weight
breaks the tie. This prospective policy remains a carrier review decision.
Tie-breaking ballots are retained even while a sibling holds the bounty;
passing finalization waits for another vote after that peer hold resolves.
This prevents mutually blocking ties without releasing held escrow. If the
bounty expires before that vote, expiry returns its remaining escrow to the
sponsor, and a verdict that then finalizes as passing is archived without
payout (`acceptance_note` "bounty expired before finalize"), as a late vote
after expiry is. Without the marker such a payout came from the pooled training
fund, which backs other bounties. The query's
`held` describes the named record, not every sibling sharing its bounty.

- `augmentation_id`
- `original_fact_id`
- `bounty_id`
- `reason` -- `invalid_retained_vote` or `tied_top_weight`

Read-only operator query: `zeroned query knowledge reformulation-hold <id>`.
It reads the existing marker, augmentation, params and pooled escrow at one
snapshot height (or `--height`), emits JSON, and refuses unreadable/malformed
state. `held` is false before activation; `prospective_reason` supports a
pre-activation census. The displayed bounty escrow is not a per-record balance.
`CensusReformulationHolds` is the keeper's checked, read-only full scan. The
consensus-repairs-v1 carrier runs a bounded app-level equivalent of it
(`CensusConsensusRepairsV1`) before enabling the marker, within its budget.
It also checks that bounty-linked augmentations have their existing `0x65`
index entry. Routine payout/veto/finalization checks use only that bounty's
index; expiry checks only bounties due for expiration.

### zerone.knowledge.reformulation_hold_released
With the marker selected, a successful vote ended the named record's hold.
This does not promise a payout or that all siblings' holds have ended. It is
emitted once per transition, with the same `augmentation_id`, `original_fact_id`,
`bounty_id`, and prior `reason` attributes as `reformulation_held`.

### zerone.knowledge.reformulation_processing_refused
A due bounty's hold index or referenced augmentation could not be read. No
refund/deactivation for that bounty is performed; other lifecycle work keeps
its existing error handling. This refusal can repeat until separately resolved.
Marker faults are different: `activation.ErrMarkerFault` propagates from the
message/BeginBlock entry point before writes, without a log-and-skip event or
automatic marker repair. Vindication transfer failures retain their old handling.
- `operation` -- `bounty_expiry`
- `reason` -- `hold_index_unreadable`

### zerone.knowledge.augmentation_verdict_finalized
The verifier panel reached consensus on a reformulation (Route B Wave 4d). For EQUIVALENT/SUPERIOR the handler releases escrow to the submitter and writes a REFORMULATES relation (with the claim-integrity marker on, not for an ID in the fact ID space; see `augmentation_edge_withheld`); for DRIFT/INFERIOR the variant is archived for the drift corpus. Never fired by the sponsor or submitter directly.
- `augmentation_id`
- `original_fact_id`
- `verdict` -- final panel verdict
- `payout` -- uzrn paid (0 for DRIFT/INFERIOR/vetoed)

### zerone.knowledge.augmentation_edge_withheld
Claim integrity (knowledge v12): a passing augmentation verdict (EQUIVALENT or SUPERIOR) wrote no REFORMULATES relation, because the augmentation's ID would land in the fact ID space: it contains `/` (relation keys are `<source>/<target>`, so it would sit under another ID's index prefix), is longer than 128 bytes, or is the ID of a stored fact (its edge would overwrite that fact's own edge to the same target). The verdict, payout and acceptance are applied unchanged. Emitted only with the claim-integrity marker on; with it off the relation is written as before.
- `augmentation_id`
- `original_fact_id` -- the fact the variant reformulates
- `reason` -- `augmentation id contains '/'`, `augmentation id is longer than 128 bytes`, or `augmentation id is the id of a fact`

### zerone.knowledge.augmentation_edge_restored
Claim integrity (knowledge v12): a fact edge that an augmentation whose ID equals the fact's ID replaced before activation was written again, forward and reverse entry, exactly as the fact's creation from its claim wrote it (type, inference, strength and method from the claim's last relation naming the target; creator the claim's submitter; created at the fact's `verified_at_block`). Emitted once per restored pair by the `knowledge-claim-integrity-v1` migration, which x/upgrade runs in PreBlock at the upgrade height, so the event appears among that block's FinalizeBlock events. An import whose genesis selects claim integrity (a relaunch from an export) restores the same pairs and emits the event too, but `BaseApp.InitChain` discards it (CometBFT 0.38's `ResponseInitChain` has no events): for an import the node log is the record, one info line `claim integrity: augmentation-replaced fact edges` with `origin=genesis` and the counts, then one line per pair with these attributes. The migration logs the same with `origin=upgrade`. Nothing else is written: no status, history or index changes. See `docs/specs/knowledge-claim-integrity-v1.md` §1.2, §1.5.
- `fact_id` -- the fact whose own edge was restored
- `target_id` -- the edge's target, the augmentation's original fact
- `augmentation_id` -- the augmentation that replaced it (equal to `fact_id`)

### zerone.knowledge.augmentation_edge_unrestorable
Claim integrity (knowledge v12): the same migration or import found the REFORMULATES edge of a passing augmentation, whose ID is the ID of a fact, at that fact's pair, but cannot rebuild the edge it replaced exactly. The stored edge is left as it is. Emitted once per such pair each time the restoration runs (it is left, so a later import reports it again). Visible as `augmentation_edge_restored` is: among the upgrade block's FinalizeBlock events, and for an import only in the node log. A fact that cannot be traced to a claim is reported only when its `verified_at_block` is at or below the verdict's height (spec §1.5).
- `fact_id`
- `target_id`
- `augmentation_id` -- equal to `fact_id`
- `reason` -- `fact has no claim` (genesis, doctrine or authority-injected facts: whether the fact had an edge to the target is not recorded), `claim <id> of the fact is missing`, `fact id does not derive from its claim and verification height`, `reverse entry is not the augmentation's edge`, or `relation method_id is set but the claim's round does not prove record integrity at the fact's creation`

### zerone.knowledge.augmentation_sponsor_vetoed
Sponsor vetoed a passing verdict, forfeiting the payout amount to the research fund (Route B Wave 4d). The only sponsor-held lever — deliberately costly so it cannot silently block legitimate variants.
- `augmentation_id`
- `sponsor`
- `forfeited_amount` -- uzrn sent to the research fund
- `reason` -- free-form rationale

### zerone.knowledge.training_revenue_clawed
Emitted by `ClawbackOnDisproval` (Route B Wave 4b), which stamps `revenue_clawback_block` on the fact so that it earns no training value. No production code calls that function, so a running chain does not emit this event; disproof zeroes training value through the DISPROVEN status instead. No coins move.
- `fact_id`
- `submitter`
- `cleared_recent` -- the fact's `training_revenue_earned_recent` field as stored; no production code writes it

### zerone.knowledge.contribution_challenge_opened
A fact submitter disputed a ContributionRecord and locked a bond in the training fund (Route B Wave 4e). `dispute_type` is "missing" (omitted attribution) or "fraudulent" (listed-but-unused fact).
- `challenge_id`
- `model_id`
- `challenger`
- `dispute_type`
- `bond` -- uzrn locked

### zerone.knowledge.contribution_challenge_resolved
Governance authority resolved an attribution challenge (Route B Wave 4e). A future wave will route this through a verifier panel rather than authority; the event shape is stable.
- `challenge_id`
- `status` -- "upheld" | "rejected"
- `payout` -- uzrn sent to winner (challenger on uphold; 0 on reject)
- `resolver` -- authority address

### zerone.knowledge.training_fund_disbursed
Retained historical/future event shape for a post-hoc training-fund reward.
Current consensus release-disables `ClaimTrainingFundDisbursement`, so a fresh
network does not emit this event through the public claim API.
- `disbursement_id`
- `model_id`
- `claimant` -- pipeline operator
- `released` -- uzrn paid immediately
- `vesting` -- uzrn held in escrow
- `vesting_end_block` -- height at which vesting completes

### zerone.knowledge.trace_schema_amended
Governance amended the MethodologyApplicationTrace serialisation contract (Route B Wave 5). Version auto-increments; caller-supplied version is ignored. The JSON Schema hash is computed by the handler when absent.
- `new_version` -- auto-assigned (current+1)
- `json_schema_hash` -- SHA-256 of the canonical JSON Schema bytes
- `authority` -- governance authority address

### zerone.knowledge.training_manifest_created
Pipeline operator materialised a DRAFT manifest by applying a CorpusSelector to current chain state (Route B Wave 7). The included ID sets are sorted and ready for Merkle commitment but the root is not yet locked.
- `manifest_id`
- `pipeline_id`
- `creator` -- pipeline operator
- `total_included` -- sum across FACTS / TRACES / PAIRS / DRIFT / NORMATIVE sets
- `tokenizer_version` -- pinned at creation
- `trace_schema_version` -- pinned at creation

### zerone.knowledge.training_manifest_finalized
Manifest Merkle root computed and committed (Route B Wave 7). Manifest transitions DRAFT → FINALIZED and becomes immutable. Clients can re-derive the root offline from the manifest's sorted ID lists.
- `manifest_id`
- `merkle_root` -- hex-encoded SHA-256 commitment
- `total_included`

### zerone.knowledge.training_manifest_attested
A FINALIZED manifest was bound to a TrainingAttestation, linking "what ran" (FLOPs + wallclock + eval hash) with "what it consumed" (Merkle-committed ID sets). Promotes the manifest to ATTESTED (Route B Wave 7).
- `manifest_id`
- `attestation_id` -- pipeline_id the attestation was keyed under
- `creator` -- pipeline operator

### zerone.knowledge.augmentation_bounty_expired
Automatic heartbeat event (Route B Wave 8). A bounty whose `expires_at_block` has passed is deactivated; the unused escrow returns to the sponsor minus the `augmentation_expiry_fee_bps` garnishment. Fires from `ProcessRouteBLifecycle` every block.
- `bounty_id`
- `sponsor`
- `refunded` -- uzrn returned to the sponsor (net of fee)
- `fee_bps` -- fee rate applied

### zerone.knowledge.training_fund_vesting_released
Automatic heartbeat event (Route B Wave 8). A disbursement whose `vesting_end_block` has arrived has its vesting portion transferred to the claimant. Idempotent: the vesting_amount is zeroed post-release so subsequent blocks don't double-credit.
- `disbursement_id`
- `model_id`
- `claimant`
- `amount` -- uzrn released from vesting escrow

### zerone.knowledge.training_manifest_superseded
Automatic heartbeat event (Route B Wave 8). An older FINALIZED manifest for a pipeline is marked SUPERSEDED when a newer FINALIZED/ATTESTED manifest exists for the same pipeline. ATTESTED manifests are never superseded.
- `manifest_id` -- the manifest being superseded
- `pipeline_id`
- `superseded_by` -- the newer manifest's id

### zerone.knowledge.incident_opened
A formal bug report was opened on-chain (Route B Wave 11). Authority-gated; stamps severity + SLA target at open time. Triage begins; no remediation yet.
- `incident_id`
- `severity` -- P0 / P1 / P2 / P3
- `title` -- one-line summary
- `sla_target_block` -- block height by which the incident should be resolved (frozen at open time)

### zerone.knowledge.incident_remediation_recorded
A remediation action was attached to an incident (Route B Wave 11). First remediation transitions the incident OPEN → MITIGATING. Subsequent remediations accrue; the lineage is append-only.
- `incident_id`
- `remediation_type` -- PARAM_AMENDMENT / NAMED_UPGRADE / EMERGENCY_HALT / EMERGENCY_RESUME / STATE_CORRECTION / SCHEMA_AMENDMENT / DOCUMENTATION
- `reference` -- mechanism-specific identifier (upgrade_name, ceremony_id, param_path, schema_version, …)
- `total_remediations` -- count after this append

### zerone.knowledge.incident_resolved
An incident transitions MITIGATING → RESOLVED (Route B Wave 11). Requires ≥1 recorded remediation; stamps post-mortem URI; records whether the SLA was met.
- `incident_id`
- `post_mortem_uri` -- IPFS or HTTPS link to post-mortem
- `sla_met` -- bool: `resolved_at_block ≤ sla_target_block`

### zerone.knowledge.incident_closed
A RESOLVED incident is permanently archived (Route B Wave 11). Terminal state; drops out of the operator dashboard but remains queryable by id.
- `incident_id`

### zerone.knowledge.module_paused
A named module's circuit breaker engaged (Route B Wave 12). Write-path handlers in that module reject until the breaker is cleared. Read-path queries remain available. Authority-gated; typically bound to an incident_id.
- `module_name`
- `reason` -- free-form; references incident_id when applicable
- `incident_id` -- empty when the pause isn't incident-driven
- `auto_unpause_at_block` -- 0 means manual unpause only
- `creed_commitment` -- "4, 10"

### zerone.knowledge.module_unpaused
The circuit breaker for a named module cleared (Route B Wave 12). Writes resume. Authority-gated.
- `module_name`
- `note` -- free-form; typically references completion of the fix

### zerone.knowledge.manifest_merkle_corrected
An authority-gated surgical correction recomputed and rewrote a finalized manifest's Merkle root after external-exploit corruption (Route B Wave 13). Incident-bound; requires an OPEN or MITIGATING incident at call time.
- `manifest_id`
- `incident_id` -- the audit trail binding
- `prior_root` -- what was stored before the correction
- `recomputed_root` -- the canonical root the handler derived
- `was_corrupted` -- bool: `prior_root != recomputed_root`. `false` means no-op.
- `authority` -- governance address that applied the correction

### zerone.knowledge.privileged_action_recorded
An authority-gated handler wrote an entry to the privileged-action audit log (Route B Wave 14). Fired in parallel with the action's own domain event. External monitors poll the `PrivilegedActions` query to detect anomalous bursts or unexpected invokers.
- `seq` -- monotonic sequence number
- `type` -- one of MODULE_PAUSE / MODULE_UNPAUSE / MANIFEST_CORRECT / INCIDENT_OPEN / INCIDENT_RESOLVE / INCIDENT_CLOSE / SCHEMA_AMEND_TOKENIZER / SCHEMA_AMEND_TRACE / FACT_AUTHORITY_INJECT
- `invoker` -- authority address that issued the call
- `target` -- module_name, manifest_id, incident_id, or schema@version
- `incident_id` -- audit binding when applicable (empty otherwise)
- `creed_commitment` -- "6, 10"

## liquiditypool

### zerone.liquiditypool.pool_created
Liquidity pool created.
- `pool_id` -- pool identifier
- `denom_a` -- first denomination
- `denom_b` -- second denomination
- `reserve_a` -- initial reserve A
- `reserve_b` -- initial reserve B
- `lp_tokens` -- LP tokens minted
- `status` -- initial pool status (`POOL_STATUS_ACTIVE` in v5)
- `counter_denom_admission_consumed` -- one-shot governed counter-denom grant consumed by this creation

### zerone.liquiditypool.swap
Token swap executed.
- `pool_id` -- pool identifier
- `sender` -- swapper address
- `token_in` -- input denomination
- `amount_in` -- input amount
- `token_out` -- output denomination
- `amount_out` -- output amount
- `fee` -- fee amount
- `protocol_fee` -- retired compatibility attribute; always `0` in liquiditypool v5 because the full configured fee remains in pool reserves for LP shares

### zerone.liquiditypool.liquidity_added
Liquidity added to pool.
- `pool_id` -- pool identifier
- `sender` -- provider address
- `amount_a` -- amount of token A
- `amount_b` -- amount of token B
- `lp_tokens` -- LP tokens minted

### zerone.liquiditypool.liquidity_removed
Liquidity removed from pool.
- `pool_id` -- pool identifier
- `sender` -- remover address
- `lp_tokens_burned` -- LP tokens burned
- `amount_a` -- returned token A
- `amount_b` -- returned token B
- `pool_closed` -- `true` when this final exit created the immutable tombstone

### zerone.liquiditypool.update_params
Governance parameter update.
- `authority` -- governance address

### zerone.liquiditypool.pool_status_changed
Governance changed an open pool's operating status. `CLOSED` is not reachable
through this event; only the final LP exit can close a pool.
- `pool_id` -- pool identifier
- `previous_status` -- status before the governance action
- `status` -- new `ACTIVE`, `SWAPS_PAUSED`, or `EXIT_ONLY` status
- `authority` -- governance authority address

---

## ontology

### zerone.ontology.domain_proposed
Domain proposal created.
- `proposal_id` -- proposal ID
- `domain` -- proposed domain name
- `stratum` -- target stratum
- `proposer` -- proposer address
- `stake` -- proposal stake

### zerone.ontology.domain_updated
Domain metadata updated.
- `domain` -- domain name
- `authority` -- updater address

### zerone.ontology.params_updated
Governance parameter update.
- `authority` -- governance address

### zerone.ontology.logic_zone_registered
Logic zone registered.
- `zone` -- zone name
- `complete` -- completeness flag
- `goedel_applies` -- Goedel incompleteness applies
- `max_confidence_bps` -- maximum confidence (BPS)
- `authority` -- registrant

### zerone.ontology.incompleteness_acknowledged
Incompleteness acknowledged for a fact within a zone.
- `fact_id` -- fact identifier
- `zone` -- logic zone
- `submitter` -- submitter address

### zerone.ontology.domain_activated
Domain activated after proposal passed.
- `domain` -- domain name
- `height` -- activation block

### zerone.ontology.domain_deprecated
Domain deprecated.
- `domain` -- domain name
- `height` -- deprecation block

### zerone.ontology.domain_archived
Domain archived (terminal).
- `domain` -- domain name
- `height` -- archive block

### zerone.ontology.domains_merged
Two domains merged.
- `source` -- source domain (removed)
- `target` -- target domain (kept)
- `height` -- merge block

### zerone.ontology.proposal_voted
Domain proposal voted.
- `proposal_id` -- proposal ID
- `voter` -- voter address
- `approve` -- `"true"` or `"false"`
- `votes_for` -- cumulative yes votes
- `votes_against` -- cumulative no votes

### zerone.ontology.proposal_expired
*EndBlock.* Domain proposal expired.
- `proposal_id` -- proposal ID
- `domain` -- proposed domain
- `votes_for` -- final yes votes
- `votes_against` -- final no votes

### zerone.ontology.domain_status_transition
Unified lifecycle event for any domain status change (L1). Indexers can subscribe to this single feed instead of each named event.
- `domain` -- domain name
- `from_status` -- prior status (empty string if newly proposed)
- `to_status` -- new status (`proposed`, `active`, `deprecated`, `archived`, `deleted`)
- `reason` -- free-form transition reason (e.g. `proposal_created:<id>`, `merged_into:<target>`, `proposal_expired`)
- `height` -- block height at transition

---

## qualification

### zerone.qualification.qualification_granted
Qualification granted via pathway.
- `validator` -- validator address
- `domain` -- qualified domain
- `pathway` -- `stake`, `track_record`, `cross_reference`, or `inheritance`
- `weight` -- qualification weight
- `source_domain` -- (cross_reference only) source domain
- `parent_domain` -- (inheritance only) parent domain

### zerone.qualification.endorsement_created
Qualification endorsed.
- `endorsement_id` -- endorsement ID
- `validator` -- endorsed validator
- `domain` -- endorsed domain
- `endorser` -- endorser address

### zerone.qualification.qualification_renewed
Qualification renewed.
- `validator` -- validator address
- `domain` -- renewed domain
- `expires_at` -- new expiry block

### zerone.qualification.qualification_withdrawn
Qualification voluntarily withdrawn.
- `validator` -- validator address
- `domain` -- withdrawn domain

### zerone.qualification.update_params
Governance parameter update.
- `authority` -- governance address

### zerone.qualification.qualification_expired
*BeginBlock.* The qualification's validity period ended; this event alone is not
proof of a stake refund. Its two attributes are unchanged across activation.
With the qualification-store single-refund marker enabled, a successful stake
refund is committed with EXPIRED status and an empty `StakedAmount`. A locked or
failed refund instead leaves the record SUSPENDED with its amount retained and
emits `zerone.qualification.stake_refund_pending` immediately before this event,
paired by `validator` and `domain` in the same block. Non-stake expiry needs no
refund. Without the marker, legacy expiry sets EXPIRED and retains the amount
regardless of whether a refund succeeds, fails, or is still locked; there is no
pending event and neither the event nor retained amount establishes payment.
- `validator` -- validator address
- `domain` -- expired domain

### zerone.qualification.stake_refund_pending
*BeginBlock; single-refund marker enabled only.* Expiry could not settle a stake
refund. The qualification is SUSPENDED (ineligible and not renewable), while
`StakedAmount` and its lock deadline remain intact. This event immediately
precedes `zerone.qualification.qualification_expired` for the same validator and
domain. It is not a payment receipt or an automatic retry schedule: BeginBlock
does not retry suspended refunds. The owner can use `WithdrawQualification`
after the lock ends or the transfer failure is resolved. Failed cached bank
writes and bank events are discarded. Legacy EXPIRED records with an amount
are separately held for reconciliation after activation and do not emit this
event merely because withdrawal is refused.
- `validator` -- claimant address
- `domain` -- expired qualification's domain
- `reason` -- `stake_locked` if expiry precedes unlock, or `transfer_failed` if
  the refund call fails (including an absent bank adapter)

### zerone.qualification.qualification_promoted
*BeginBlock.* Probationary qualification promoted to full.
- `validator` -- validator address
- `domain` -- promoted domain

### zerone.qualification.qualification_suspended
*BeginBlock.* Qualification suspended for failing probation.
- `validator` -- validator address
- `domain` -- suspended domain
- `reason` -- suspension reason

### zerone.qualification.decay_probation
*BeginBlock.* Wave 16 accuracy-based decay. ACTIVE qualification with sufficient samples whose AccuracyBps fell below `decay_probation_bps` is demoted to PROBATIONARY. Skill is current, not historical: a qualified voter who consistently votes against verified consensus loses status until accuracy recovers.
- `validator` -- validator address
- `domain` -- demoted domain
- `accuracy_bps` -- current accuracy at demotion (BPS)
- `threshold_bps` -- the probation threshold that was crossed
- `creed_commitment` -- "7"

### zerone.qualification.decay_suspension
*BeginBlock.* Wave 16 accuracy-based decay. PROBATIONARY qualification whose accuracy fell further below `decay_suspension_bps` is suspended. Suspended qualifications carry zero panel weight; voters must re-qualify (stake / track-record / endorsement) to vote effectively again.
- `validator` -- validator address
- `domain` -- suspended domain
- `accuracy_bps`, `threshold_bps` -- same semantics as decay_probation
- `creed_commitment` -- "7"

### zerone.qualification.decay_recovered
*BeginBlock.* Wave 16 accuracy-based decay. PROBATIONARY qualification whose accuracy climbed back above `decay_recovery_bps` is reinstated to ACTIVE. The feedback loop is bidirectional: voters who improve their record reclaim full panel weight without re-qualifying.
- `validator` -- validator address
- `domain` -- recovered domain
- `accuracy_bps`, `threshold_bps` -- same semantics as decay_probation
- `creed_commitment` -- "7"

---

## sponsorship

### zerone.sponsorship.bounty_created
A sponsor escrowed external value against a typed bounty for verified work in a specific domain. Commitment 12 (chain pays for its own audit), extended scope: the chain mediates external payment for the work it audits — sponsors fund, the chain verifies.
- `bounty_id` -- assigned bounty identifier
- `sponsor` -- bech32 of the sponsor
- `domain` -- target epistemic domain
- `price_per_artifact` -- payout per fulfillment (uzrn)
- `target_count` -- maximum fulfillments
- `total_escrow` -- price × target_count (uzrn)
- `end_block` -- bounty window deadline
- `creed_commitment` -- "20"

### zerone.sponsorship.bounty_fulfilled
A verified fact in the bounty's domain triggered payout from escrow to the fact's submitter. The chain enforced eligibility (status, domain, window, no double-fulfill); the sponsor had no editorial role in the payout decision (commitment 8: panel weights skill, not bond — sponsor cannot buy verification).
- `bounty_id`
- `fact_id`
- `worker` -- fact.Submitter (the recipient)
- `amount_paid` -- price_per_artifact (uzrn)
- `fulfilled_count` -- new count after this payout
- `target_count`
- `creed_commitment` -- "20"

### zerone.sponsorship.bounty_canceled
A sponsor reclaimed the remaining escrow of an ACTIVE or EXPIRED bounty.
- `bounty_id`
- `sponsor`
- `refunded_amount` -- remaining escrow returned (uzrn; may be "0")
- `creed_commitment` -- "20"

---

## staking

### zerone.staking.validator_registered
Validator registered.
- `operator` -- operator address
- `tier` -- initial tier
- `self_delegation` -- self-delegation amount

### zerone.staking.delegation_created
Delegation created.
- `delegator` -- delegator address
- `validator` -- validator address
- `amount` -- delegated amount

### zerone.staking.validator_tier_changed
Validator tier changed.
- `validator` -- validator address
- `new_tier` -- new tier (msg handler)
- `old_tier` -- previous tier (EndBlocker only)

### zerone.staking.tier_transitioned
Unified tier-change event (L3) emitted at every site that mutates a validator's tier. Pairs with the named event above.
- `validator` -- validator operator address
- `from_tier` -- prior tier (`apprentice`, `verified`, `scholar`, `guardian`)
- `to_tier` -- new tier
- `direction` -- `promotion` or `demotion`
- `trigger` -- transaction or condition that caused the transition (e.g. `stake_delegate`, `redelegate_src`, `update_validator_stake`)

### zerone.staking.delegation_unbonding
Delegation unbonding initiated.
- `delegator` -- delegator address
- `validator` -- validator address
- `amount` -- unbonding amount
- `completes_at` -- completion block

### zerone.staking.delegation_redelegated
Delegation redelegated.
- `delegator` -- delegator address
- `src_validator` -- source validator
- `dst_validator` -- destination validator
- `amount` -- redelegated amount

### zerone.staking.update_validator_stake
Validator self-stake updated.
- `operator` -- operator address
- `new_stake` -- new stake amount

### zerone.staking.params_updated
Governance parameter update.
- `authority` -- governance address

### zerone.staking.unbonding_completed
*BeginBlock.* Unbonding matured and tokens returned.
- `delegator` -- delegator address
- `amount` -- returned amount
- `unbonding_id` -- claimant record identifier (accounting profile)

### zerone.staking.monetary_slash_not_applied
*Accounting profile.* A legacy pooled monetary slash was refused; claims and
custody are unchanged. SDK consensus slashing has its own policy and events.
- `validator` -- requested validator address
- `reason` -- caller's reason
- `requested_destination` -- requested destination module
- `actual_amount` -- `"0"`
- `policy` -- `"explicit_task_escrow_required"`

### zerone.staking.validator_slashed
Validator slashed.
- `validator` -- validator address
- `amount` -- slashed amount
- `reason` -- slash reason

---

## substrate_bridge

External-work attestations: a submitter bonds uzrn and posts a `SubstrateLink`
through an active genesis-seeded or gov-authority-registered adapter;
settlement returns honest bonds, mints formula rewards through the single
supply-cap gate, and burns slashed bonds.
Witness-only attestations (no cited facts, no pending claims) carry provenance
without verifiable knowledge — if their adapter registers a
`witness_reward_uzrn`, the reward is escrowed under a challenge window and
minted only on survival (mirror of the knowledge survival-gate).
With the consensus-repairs-v3 marker `cited_reward_escrow_enabled` on, a
cited-fact link with no pending claims waits the same way: it settles with its
bond returned and nothing minted, and the reward settlement computed is
escrowed under the same window with the same `witness_reward_*` events.
When that window closes, the adapter decides first, as for a witness reward.
Where the adapter would release, the cited facts decide: the reward is
cancelled if any cited fact is missing, DISPROVEN or REVOKED, deferred one
window per sweep (with no event) while any is CHALLENGED or CONTESTED, and
released otherwise. The deferral has no limit: it repeats until every cited
fact stands (release) or one falls (cancel), and a fact can stay CONTESTED
with no end, so the reward can stay pending with it. AT_RISK, EXPIRED and
PRUNED facts do not stop the release, and nor do UNSPECIFIED, PENDING,
SUPERSEDED or a status value the build does not know.
Without the marker it is minted and paid at settlement. Native genesis selects
the marker; no carrier upgrade sets it on an existing chain yet.

### external_attestation_submitted
An attestation passed validation and its bond was escrowed. Current public
submission accepts witness-only or cited-fact links and records READY.
Nonempty pending claims fail closed because translation into `x/knowledge` is
not wired; AWAITING_RESOLUTION is reserved for that future integration.
- `attestation_id` -- assigned attestation id
- `useful_work_commitment` -- "UW"

### external_attestation_committed
Attestation recorded on-chain with its substrate link.
- `attestation_id` -- attestation id

### external_attestation_settled
Attestation settled in full: bond returned whole, reward (if any) minted via
`MintWithCap` into the audit bounty pool and paid to the submitter.
- `attestation_id` -- attestation id
- `reward_uzrn` -- amount actually minted and paid (cap-clip honest; 0 at settle for witness-only links, and for cited-fact links with no pending claims when `cited_reward_escrow_enabled` is on)
- `useful_work_commitment` -- "UW"
- `mechanism` -- "M4" (reward formula R = base + L × W × Q)

### external_attestation_partial
Reserved settlement event for the future pending-claim integration. Current
public submission rejects pending claims before escrow, so it cannot reach
this path.
- `attestation_id` -- attestation id
- `reward_uzrn` -- amount actually minted and paid
- `useful_work_commitment` -- "UW"
- `mechanism` -- "M4" (partial settlement returns the full bond)

### external_attestation_rejected
Attestation rejected (rejection ratio or verified-ratio floor tripped). The
bond is burned — slashed dishonesty becomes future emission headroom instead
of dead weight in the module escrow.
- `attestation_id` -- attestation id
- `useful_work_commitment` -- "UW"
- `mechanism` -- "M1" (full bond slash, fraud tier)

### witness_reward_escrowed
A witness-only attestation settled through an adapter carrying a
`witness_reward_uzrn`, or, with `cited_reward_escrow_enabled` on, a cited-fact
attestation with no pending claims settled. Nothing minted: the reward is
escrowed under the challenge window (`witness_reward_challenge_window_blocks`).
Issuance follows survival, not acceptance.
- `attestation_id` -- attestation id
- `adapter_id` -- adapter the attestation came through
- `recipient` -- submitter address the reward will pay on survival
- `reward_uzrn` -- escrowed amount (the adapter's witness reward, or the reward settlement computed for a cited-fact link)
- `deadline` -- block height the challenge window closes
- `useful_work_commitment` -- "UW"
- `mechanism` -- "M4"

### witness_reward_released
The challenge window closed with the adapter still ACTIVE and, for a cited-fact
escrow, no cited fact missing, DISPROVEN, REVOKED, CHALLENGED or CONTESTED:
the escrowed reward minted through `MintWithCap` and paid the recipient. The
attestation's `reward_uzrn` records what was actually paid (cap-clip honest).
- `attestation_id` -- attestation id
- `adapter_id` -- adapter the attestation came through
- `recipient` -- paid address
- `reward_uzrn` -- amount actually minted and paid
- `useful_work_commitment` -- "UW"
- `mechanism` -- "M4"

### witness_reward_cancelled
The escrowed reward was cancelled — the adapter was tombstoned inside the
challenge window (source falsified), the entry was malformed, or, with
`cited_reward_escrow_enabled` on, a fact the attestation cites was missing,
DISPROVEN or REVOKED when the window closed. Because nothing was minted at
settle, the clawback is free: no ZRN ever entered circulation for work that
did not survive. Karma edges emitted at settlement for the cited facts are
not withdrawn.
- `attestation_id` -- attestation id
- `adapter_id` -- adapter the attestation came through
- `recipient` -- address that will not be paid
- `reason` -- cancellation reason; for a cited fact it names the fact, as `cited fact <id> is FACT_STATUS_DISPROVEN`, `cited fact <id> is FACT_STATUS_REVOKED` or `cited fact <id> missing from the knowledge store`

### adapter_registered
The configured gov authority directly registered or updated an adapter recipe.
Genesis-seeded adapters do not emit this event. CategoryAdapterRegistration
LIP payload dispatch is not wired.
- `adapter_id` -- adapter id

### adapter_suspended
Adapter suspended: refuses new attestations; in-flight ones still settle, and
pending witness-reward escrows are deferred one window per sweep until the
adapter is reinstated (release) or tombstoned (cancel).
- `adapter_id` -- adapter id
- `reason` -- suspension reason (event-only; not persisted in state)

### adapter_tombstoned
Adapter permanently retired (commitment 10: forward-only). Every pending
witness-reward escrow from this adapter is cancelled eagerly.
- `adapter_id` -- adapter id

### lineage_edge_created
A settled attestation cited an upstream attestation; a lineage edge was
recorded for royalty accounting.
- `edge_id` -- upstream→downstream edge id

### lineage_royalty_accrued
Accounting amount accrued to an upstream attestation; no coins move.
- `edge_id` -- lineage edge id
- `upstream_attestation_id` -- upstream attestation id
- `downstream_attestation_id` -- downstream attestation id
- `accrued_amount_uzrn` -- accounting amount derived from the downstream reward
- `propagation_depth` -- traversal depth
- `useful_work_commitment` -- "UW"
- `mechanism` -- "M6"

---

## tokens

### zerone.tokens.token_created
Custom token created.
- `token_id` -- token identifier
- `creator` -- creator address
- `symbol` -- token symbol
- `initial_supply` -- initial supply

### zerone.tokens.token_minted
Tokens minted.
- `token_id` -- token identifier
- `to` -- recipient address
- `amount` -- minted amount

### zerone.tokens.token_burned
Tokens burned.
- `token_id` -- token identifier
- `burner` -- burner address
- `amount` -- burned amount

### zerone.tokens.token_transferred
Tokens transferred.
- `token_id` -- token identifier
- `from` -- sender address
- `to` -- recipient address
- `amount` -- transferred amount

### zerone.tokens.token_approved
Token spending approved.
- `token_id` -- token identifier
- `owner` -- owner address
- `spender` -- approved spender
- `amount` -- approved amount

### zerone.tokens.transfer_from
Approved transfer executed.
- `token_id` -- token identifier
- `spender` -- spender address
- `from` -- source address
- `to` -- destination address
- `amount` -- transferred amount

### zerone.tokens.token_paused
Token transfers paused.
- `token_id` -- token identifier
- `authority` -- pausing authority

### zerone.tokens.token_unpaused
Token transfers unpaused.
- `token_id` -- token identifier
- `authority` -- unpausing authority

### zerone.tokens.power_delegated
Voting power delegated.
- `token_id` -- token identifier
- `delegator` -- delegator address
- `delegate` -- delegate address
- `amount` -- delegated amount

### zerone.tokens.power_undelegated
Voting power undelegated.
- `token_id` -- token identifier
- `delegator` -- delegator address
- `delegate` -- delegate address
- `amount` -- undelegated amount

### zerone.tokens.token_wrapped
Token wrapped into native denom.
- `token_id` -- token identifier
- `sender` -- sender address
- `amount` -- wrapped amount
- `wrapped_denom` -- native denomination

### zerone.tokens.token_unwrapped
Token unwrapped from native denom.
- `token_id` -- token identifier
- `sender` -- sender address
- `amount` -- unwrapped amount
- `wrapped_denom` -- native denomination

### zerone.tokens.emission_period_created
Emission period created.
- `emission_id` -- emission ID
- `start_block` -- start block
- `end_block` -- end block
- `amount_per_block` -- emission rate
- `recipient` -- recipient address

### zerone.tokens.emission_period_cancelled
Emission period cancelled.
- `emission_id` -- emission ID
- `authority` -- cancelling authority

### zerone.tokens.params_updated
Governance parameter update.
- `authority` -- governance address

---

## vesting_rewards

### zerone.vesting_rewards.schedule_created
K-alpha audibility. Emitted once inside the core `CreateVestingSchedule`
constructor, so every creation path — knowledge adapter, falsification
reward, authority message — is audible from a single site. Genesis import
does not emit. (The authority path additionally keeps its legacy
`zerone.vesting_rewards.vesting_created` event.)
- `beneficiary` -- beneficiary address
- `schedule_id` -- vesting schedule ID
- `total_uzrn` -- total scheduled amount in uzrn
- `category` -- epistemic category of the schedule
- `source` -- creation source (knowledge adapter, falsification reward, authority)

### zerone.vesting_rewards.claimed
K-alpha audibility. Emitted per schedule actually paid inside the claim
loop. `remaining_uzrn` is `TotalAmount - ReleasedAmount` after this claim,
clamped at zero; the reserve that may never release is included — raw
schedule arithmetic, not a promise of future release.
- `beneficiary` -- beneficiary address
- `schedule_id` -- vesting schedule ID
- `amount_uzrn` -- uzrn paid by this claim
- `remaining_uzrn` -- uzrn still unreleased on the schedule after this claim

### zerone.vesting_rewards.vesting_created
Vesting schedule created.
- `vesting_id` -- vesting ID
- `beneficiary` -- beneficiary address
- `amount` -- vested amount

### zerone.vesting_rewards.rewards_claimed
Vested rewards claimed.
- `claimer` -- claimer address
- `claimed_amount` -- claimed amount

### zerone.vesting_rewards.vesting_falsified
Vesting schedule falsified (stopped for cause).
- `vesting_id` -- vesting ID
- `challenger` -- challenger address
- `reason` -- falsification reason

### zerone.vesting_rewards.vesting_paused
Vesting schedule paused.
- `vesting_id` -- vesting ID
- `reason` -- pause reason

### zerone.vesting_rewards.vesting_resumed
Vesting schedule resumed.
- `vesting_id` -- vesting ID

### zerone.vesting_rewards.vesting_accelerated
Vesting schedule accelerated.
- `vesting_id` -- vesting ID
- `acceleration_type` -- acceleration type

### zerone.vesting_rewards.vesting_completed
Vesting schedule fully released.
- `vesting_id` -- vesting ID
- `released_amount` -- total released amount

> **Pre-v2 historical event:**
> `zerone.vesting_rewards.knowledge_coupling_applied` accompanied the retired
> automatic block-reward path. Vesting_rewards v2 no longer emits it during
> BeginBlock. Historical attributes were `survived_challenge_rate_bps`,
> `target_bps`, and `multiplier_bps`.
>
> `zerone.vesting_rewards.block_reward_distributed` accompanied the same
> retired pre-v2 path. Historical attributes were `block_height`, `producer`,
> `total_minted`, `producer_reward`, and `active_validators`.

### zerone.vesting_rewards.update_params
Governance parameter update.
- `authority` -- governance address

### zerone.vesting_rewards.research_fund_deposit
Research fund deposit via revenue routing.
- `source_module` -- source module
- `denom` -- denomination
- `total` -- total routed
- `research` -- research fund share
- `founder` -- retired compatibility attribute; always `0` in consensus v2

---

### zerone.vesting_rewards.vesting_paused_misbehavior
Vesting paused due to validator misbehaviour.
- `count` -- number of misbehaviours
- `recipient` -- vesting recipient address

## WebSocket Subscriptions

Subscribe to events in real time via CometBFT WebSocket:

```bash
# Connect to WebSocket
wscat -c ws://localhost:26657/websocket
```

### Subscribe to all events from a module

```json
{
  "jsonrpc": "2.0",
  "method": "subscribe",
  "id": 1,
  "params": {
    "query": "tm.event='Tx' AND zerone.knowledge.submit_claim.submitter EXISTS"
  }
}
```

### Subscribe to a specific event type

```json
{
  "jsonrpc": "2.0",
  "method": "subscribe",
  "id": 2,
  "params": {
    "query": "tm.event='Tx' AND zerone.staking.validator_registered.operator EXISTS"
  }
}
```

### Subscribe to new blocks (includes BeginBlock/EndBlock events)

```json
{
  "jsonrpc": "2.0",
  "method": "subscribe",
  "id": 3,
  "params": {
    "query": "tm.event='NewBlock'"
  }
}
```

### Subscribe to events by attribute value

```json
{
  "jsonrpc": "2.0",
  "method": "subscribe",
  "id": 4,
  "params": {
    "query": "tm.event='Tx' AND zerone.disputes.dispute_settled.outcome='challenger_wins'"
  }
}
```

### Unsubscribe

```json
{
  "jsonrpc": "2.0",
  "method": "unsubscribe",
  "id": 5,
  "params": {
    "query": "tm.event='Tx' AND zerone.knowledge.submit_claim.submitter EXISTS"
  }
}
```

---

## Transaction Indexing

### CometBFT Configuration

Ensure the KV indexer is enabled in `config.toml`:

```toml
[tx_index]
indexer = "kv"
```

### Query Historical Events

```bash
# Search for all fact verifications for a specific fact
curl "http://localhost:26657/tx_search?query=\"zerone.knowledge.fact_created.fact_id='axiom-001'\"&prove=true"

# Search for all disputes initiated by an address
curl "http://localhost:26657/tx_search?query=\"zerone.disputes.dispute_initiated.challenger='zerone1abc...'\"&prove=true"

# Search by block range
curl "http://localhost:26657/tx_search?query=\"tx.height>1000 AND tx.height<2000 AND zerone.staking.validator_registered.operator EXISTS\"&prove=true"
```

---

## Block Explorer Compatibility

Zerone events follow the standard Cosmos SDK event format and are compatible
with standard block explorers:

### Mintscan

Events use the standard `sdk.NewEvent` pattern with string-typed attribute
values. No custom decoder is needed for basic event display. Mintscan indexes
events by type and attribute key automatically.

### ping.pub

Zerone is compatible with the CosmosDirectory format used by ping.pub. Events
appear under the transaction detail view. The `zerone.<module>.<action>` naming
convention makes events easy to filter.

### Custom Explorer Notes

For Zerone-specific features, block explorers may want to:

1. **Knowledge verification timeline** -- Track `submit_claim` -> `submit_commitment` -> `submit_reveal` -> `verification_round_completed` -> `fact_created` flow
2. **Emergency ceremony progress** -- Monitor `halt_proposed` -> `vote_halt` -> `ceremony_advanced` -> `ceremony_finalized` sequence
3. **Alignment health** -- Display `observation_recorded` composite scores over time

---

## ToK substrate events (docs/TOK_SUBSTRATE.md)

### tok_bundle_extracted
A trainer extracted a ToK bundle via `BundleToK`. TC1 (graph is the headline) and TC5 (extraction is open) are both bound by this event firing on every successful bundle.
- `tok_commitment` -- `"TC1,TC5"` — the doctrine commitments this event preserves
- `selector_kind` -- `"rooted_subtree"` | `"ancestor_cone"` | `"frontier"`
- `node_count` -- number of nodes in the bundle
- `snapshot_block` -- block height the bundle is pinned to

### tok_snapshot_root_pinned
Every bundle pins to a 32-byte snapshot root (TC2: every view is graph-pinned). The root commits to sorted node IDs + sorted edge IDs domain-tagged separately, allowing trust-minimised re-derivation by any client with the IDs.
- `tok_commitment` -- `"TC2"`
- `snapshot_root` -- hex-encoded 32-byte Merkle root

### cascade_replayed
A trainer extracted a cascade-replay bundle via `BundleToK(CascadeReplay)`. TC4 (the graph carries its disprovals) is bound by this event firing on every successful cascade-replay bundle.
- `tok_commitment` -- `"TC4"`
- `disproven_fact_id` -- the disproven root of the cascade
- `node_count` -- number of nodes in the bundle
- `cascade_event_count` -- number of cascade events in the bundle

### cascade_completed
Aggregate signal fired once per disproof after all descendant cascades have been recorded. TC4: the chain announces that a disproof has finished propagating. Emitted from `cascadeFalsification` after the descendant loop.
- `tok_commitment` -- `"TC4"`
- `creed_commitment` -- `"3"`
- `disproven_fact_id` -- the disproven root
- `challenge_claim_id` -- the challenge that triggered the cascade
- `descendant_count` -- total cascaded descendants
