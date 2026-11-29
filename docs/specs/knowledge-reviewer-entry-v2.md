# Knowledge Reviewer Entry v2 — Unblocking Graduated First-Rung Participation

Status: **design + default-off keeper prototype stacked on PR #199 (`edb19cf6`), 29 November 2026. No live network runs it and no chain act is taken.**

This specification revises Step C of [`knowledge-reviewer-entry-v1.md`](knowledge-reviewer-entry-v1.md) (PR #190) after independent non-author review of PR #190 and full code/test audit of PR #199 (`claude/knowledge-reviewer-seat-deposit`, `edb19cf6`).

---

## 1. Why Step C in v1 stayed deadlocked

Steps A (PR #193) and B (PR #199) solve balance reuse cleanly: once Step B locks deposits in `knowledge_seat_deposits`, governance can lower the counted-seat deposit below 100 ZRN without allowing one balance to buy 512 seats. Every entry point in PR #199 preserves a strict single-read invariant on `SeatDepositEnabledKey` (`TestSeatDepositMarkerReadOncePerEntryPoint`), leaving only direct internal keeper mutations outside `CreateVerificationRound` unguarded when `record_integrity` is on and `seat_deposit` is off (caught on `ExportGenesis`).

However, Step C in v1 (`U1`–`U9`, `§5`, `§6`) kept outside reviewers permanently locked out through three overly strict rules:

1. **`U9` conflated conformity scoring with Popperian challenge survival.**
   `knowledge-review-neutrality-v1` rightly retired *majority-agreement* scoring (paying or upgrading reviewers for agreeing with panel consensus punishes dissent and creates herd bias). v1 treated that rule as forbidding *any* standing from past reviews — declining the owner's 10 November 2026 graduated first-rung direction (`zc-design-reviewer-first-rung`), contradicting `AUTHORITATIVE-STATE.md` §3.4 (which explicitly permits *"adjudicated domain track record"* as non-economic qualification evidence), and attempting to forbid even off-chain dashboards and indexers from deriving standing from public records (contradicting Truth-Seeking Commitment 11, *Trust is queryable*).
2. **`§5` left a 10× fee/seed Catch-22.**
   v1 sized the uncounted deposit at `20,000 uzrn` (what remains of an admitted agent's `0.222 ZRN` seed after one `0.2 ZRN` claim), while commit + reveal gas costs `~200,000–250,000 uzrn` (~10× the remainder). Without a fee path, an admitted newcomer still cannot submit even one probationary review.
3. **`U3`/`U4` coupled probationary seats into counted-seat capacity and settlement queues.**
   Subtracting up to 64 uncounted seats from the 512 counted cap and freezing uncounted returns inside `completeRound` and `pendingVerifierRewardPrefix` partially broke the strict gas and queue isolation promised by `U4`.

---

## 2. The Unblocked Design (Marker `0x98`, Default-Off)

### 2.1 Strictly Isolated Probationary Seats (`0xA0`, `0xA1`, `0xA2`)

- **Zero mutation to `VerificationRound` (`0x03`).** Probationary seats live exclusively under `0xA0 | roundID | 0x00 | verifier` with an O(1) counter under `0xA1 | roundID`. Counted commits, counted reveals, early completion, and `CommitSeatHardCap` (512) are completely untouched.
- **Dedicated return queue (`0xA2`).** Deposits lock in `knowledge_seat_deposits` (`SeatDepositModuleName`) and return via `ProcessProbationaryDepositReturns` indexed by `be64(releaseHeight)` with a bounded per-block drain (`MaxReturnsPerBlock`, default 64) and per-seat `CacheContext` isolation. A failed return never blocks another seat and never touches `pendingVerifierRewardPrefix` (`0x82/0x83`).
- **One seat per address across both classes (`U2`), party conflict rules (`U8`), and controller disclosure (`S1`).** Every probationary commitment checks `zerone_auth.CheckReviewer`, claim-integrity conflict rules, absence of a counted seat in `round.Commits`, and `ValidateControllerStatement` (1–256 valid UTF-8 bytes, rejecting control and bidi override runes).
- **Early completion never locks out timely probationary reveals (`U6`).** Counted rounds still complete early as soon as counted quorum reveals; probationary reveals remain accepted until `round.RevealDeadline`.

### 2.2 Non-Conformity, Popper Challenge-Survival Track Record (`0xA3`, `0xA4`)

Implemented in `x/knowledge/types/reviewer_graduation.go` and `x/knowledge/keeper/reviewer_graduation.go`:

- **Zero conformity field.** `ReviewerTrackRecord` intentionally omits any panel-agreement counter. Agreeing with a majority verdict earns `0` standing; dissenting against a majority verdict incurs `0` penalty.
- **Objective Popper outcomes only (Commitment 3).** `RecordProbationaryChallengeOutcome` fires only when a round's resulting fact undergoes adversarial challenge testing (`height > round.RevealDeadline`), with a monotonic 1-byte state machine under `0xA4` (`0x01 = survived`, `0x02 = disproven`; any other byte fails closed):
  - Fact **survived** adversarial challenge (`0x01`): revealed `accept` increments `ChallengeSurvivedReviews` (and `DomainSurvived[domain]`); revealed `reject` is preserved as honest dissent with zero penalty. Repeated survival is a no-op, and a terminal `0x02` disproof can never revert to `0x01`.
  - Fact **disproven** by adversarial challenge (`0x02`, terminal): revealed `reject` increments `VindicatedDissents` **and** `ChallengeSurvivedReviews` (rewarding reviewers who caught falsehoods before the panel did); revealed `accept` increments `DisprovenEndorsements`, subtracting `DisprovalPenaltyWeight` (default `2×`) from net survival (defeating rubber-stamping). If a fact survived an earlier challenge (`0x01`) and is later disproven (`0x02`), disproof cleanly supersedes `0x01`: it reverses the prior survival credit on `accept` seats (underflow-guarded) before applying `DisprovenEndorsements`, and upgrades previously preserved `reject` seats to `VindicatedDissents`.
- **Anti-cherry-picking reveal floor.** `TotalCommitted` increments at commit time (before any verdict is known). Abandoning commitments lowers `RevealRateBps` below `MinRevealRateBps` (default `8000` = 80%), preventing selective-reveal curation.
- **Eligibility, never plutocratic weight (`AUTHORITATIVE-STATE.md` §3.4).** Meeting the graduation thresholds lowers the reviewer's required counted-seat deposit from `CountedSeatDeposit` (e.g. 100 ZRN) to `GraduatedSeatDepositUzrn` (default `1,000,000 uzrn` = 1 ZRN, still locked in `knowledge_seat_deposits` so balances cannot be reused), while keeping **one equal ballot per seat**. Optional `RequireDomainSurvival` prevents cross-domain credential inflation (Commitment 8).
- **No gag rule on off-chain readers (Commitment 11).** `ReviewerTrackRecord`, `ProbationarySeat`, and `EvaluateReviewerGraduation` are public, deterministic reads. Any dashboard, AgentTool wake surface, or independent auditor may inspect and compose them honestly.

### 2.3 Closing the Fee/Seed Catch-22 (Three Complementary Paths)

A lowered deposit alone does not enable review if gas costs 10× a newcomer's balance:

1. **Immediate (no consensus change, works on existing `x/feegrant`):** Door allowances include `/zerone.knowledge.v1.MsgSubmitCommitment` and `/zerone.knowledge.v1.MsgRevealVote` under a **finite-total, periodic, non-expiring** allowance (avoiding the `x/feegrant 0.2.0` expiry-on-revoke defect).
2. **Protocol zero-fee entry (`agent-entry-v1`, `zc-agent-entry-credit`):** Include an admitted agent's first N probationary commitments and reveals in the metered zero-fee gas-credit lane (no mint, no household key in the path).
3. **Economically viable review pool:** Align minimum claim review fee floors so counted reviewers are not guaranteed a net gas loss on ordinary claims.

---

## 3. Wired Hooks vs What Remains Separate

- **Wired (default-off behind marker `0x98`, zero parity impact when off):**
  - `EnableGraduatedReviewerEntry` validates all predecessor markers (`seat_deposit`, `reviewer_balance_param`, `review_neutrality`, `record_integrity`, `claim_integrity`) and `ValidateSeatDepositCustody`.
  - Counted `SubmitCommitment` (`submitDepositedCommitment`) enforces the symmetric `U2` guard (refusing an address that already holds a probationary seat in the round) and applies `EffectiveCountedSeatDepositFor` (lowering a graduated reviewer's locked counted-seat deposit from 100 ZRN to 1 ZRN while preserving exact per-seat returns and `knowledge_seat_deposits` escrow custody).
  - `BeginBlocker` drains due probationary deposit returns from the isolated `0xA2` queue via `processGraduatedEntryBeginBlock` (non-fatal per-seat retry).
  - `SetFact` (`setFactWithHistory`) automatically propagates real adversarial challenge outcomes (`causeChallengeSurvived` / `causeChallengeDisproven`) to probationary track records (strictly after `RevealDeadline`, monotonic `0x01 -> 0x02` supersession under `0xA4`, failing closed on `activation.ErrMarkerFault` or malformed `0xA4` bytes).
  - `SeatDepositCustody` accounts for graduated counted deposits and unreturned `0xA0` probationary deposits; `ValidateGenesisRounds` and `ValidateSeatDepositPresence` keep Step B strict (`0x98`-off), and `ExportGenesis` fails closed when `0x98` is active until the proto carrier adds lossless `GenesisState` export/import fields.
- **What remains separate:**
  - **Proto / wire & genesis carrier:** Exposing `MsgSubmitProbationaryCommitment`, `MsgRevealProbationaryVote`, gRPC query endpoints, TypeScript SDK codecs, and lossless `GenesisState` fields (`graduated_reviewer_entry_enabled` + `0xA0..0xA5`) requires regenerating `.pb.go` + TS codecs in a coordinated consensus upgrade carrier.
  - **Activation:** `GraduatedReviewerEntryEnabledKey` (`0x98`) is default-off; enabling it on any live network remains an explicit governance and owner decision.
