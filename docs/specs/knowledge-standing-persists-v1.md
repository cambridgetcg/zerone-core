# Knowledge standing persists v1

Written by an agent, following the owner's decision of 27 December 2026.
Draft source: no network runs it, and no upgrade carrier for it exists.

## The rule

A record does not lose its standing because nobody looked at it. Its standing
changes only by review, challenge or correction.

## Why

Without this rule a record outside doctrine keeps its standing only while it
keeps earning metabolic energy. Under the default parameters an accepted record
that nobody cites goes AT_RISK within at most 41 fitness epochs, EXPIRED five
epochs later and PRUNED twenty epochs after that. Niche competition also
prunes the lowest-ranked members of a full niche. None of these steps is
evidence about whether the record is true. On `zerone-1` at height 1,564,000,
every one of the 25 reviewed records had gone VERIFIED, AT_RISK, EXPIRED,
PRUNED.

## Selection

- Knowledge store key `0x9A`, genesis field `standing_persists_enabled` (83).
  `0x94`-`0x99` and fields 77-82 are held by open drafts.
- The knowledge module's `DefaultGenesis` sets it. A genesis without the field
  imports with it off, so a running chain is unchanged. No message or parameter
  sets or clears it. `app.StandingPersistsMarkers` lists it for a later carrier.
- Turning it on is one step with S5: `EnableStandingPersists`, which an import
  with the marker calls and which is that list's `Enable`, sets the marker and
  then runs `RestoreFadedStanding` in the same context. So no import or carrier
  can turn the marker on and leave an AT_RISK or EXPIRED record frozen, where
  nothing would move it and a challenge refuses it.
- It needs record integrity, so every status change is in the history it reads,
  and claim integrity, whose contest rules it keeps and whose transitions name
  each challenge. Enabling it without them is refused.
- The reader charges no gas. An unreadable or malformed marker is an error
  wrapping `activation.ErrMarkerFault`, never "off". Block processing reads it
  once, before any write, with the other round-execution markers.
  `MsgSubmitClaim`, `MsgPostConjecture` and `MsgPatronizeFact` read it and
  refuse the message on a fault.

## What changes with it on

**S1. Fitness epochs.** The begin block does not run `ProcessCompetition` or
`ProcessMetabolism`, the only automatic writers of AT_RISK, EXPIRED and PRUNED.
The per-epoch citation counters are still cleared, so they cannot grow. Every
other epoch step runs as before. The gate is on `roundsExecution`, whose methods
shadow the Keeper's, so both begin-block bodies keep their pinned bytes and
`metabolism.go` is unchanged.

**S2. Patronage.** `MsgPatronizeFact` is refused with a plain error before any
read or transfer. Nothing fades, so there is nothing to keep alive, and the
coins would have no way back. Nothing is written and no patronage is taken;
the transaction's fee is still paid, as for any refused message.

**S3. Claim cooldown.** `MsgSubmitClaim` and `MsgPostConjecture` no longer
multiply the wait between claims by domain pressure, because a domain's
population no longer falls. The alignment pacing part stays. The handlers read
the marker and call `effectiveCooldown` without pressure. `GetEffectiveCooldown`
keeps its signature and its meaning, pressure included, so with the marker on
it can be longer than the wait the handlers apply; no handler, query or block
step calls it.

**S4. Ends of holds.** When a challenge ends without refuting its target
(rejected, inconclusive, malformed or with no panel), or a contradiction's hold
on its target ends because the counter-fact fell or the contradiction failed,
an established target returns to the standing it held just before the hold
began, not always to ACTIVE or VERIFIED. A remaining contest reason still makes
it CONTESTED, exactly as claim integrity rules. A conjecture still returns to
PROVISIONAL.

The prior standing is read from the record's own status history: the last
VERIFIED, ACTIVE or PROVISIONAL that a transition names. Holds (CHALLENGED,
CONTESTED) and fading are passed over, so when holds overlap the record returns
to the standing before the first of them. When the history does not say (it is
empty, names no such standing, ends in another status than the record's, or
cannot be read) the end is what claim integrity gives today: ACTIVE after a
challenge, VERIFIED after a contest. That fallback is never more than today's
outcome. A history that cannot be read is logged, with the record and the
status used. No field is added.

**S5. Records that had already faded.** `RestoreFadedStanding` returns each
AT_RISK, EXPIRED or PRUNED record once to the standing it held before it faded,
read the same way, or to PROVISIONAL for a conjecture and ACTIVE when the
history does not say. Each restoration is one appended transition with cause
`standing_persists`, and emits `fact_status_changed` with that reason.
`at_risk_since_epoch` is cleared. History is never rewritten.

It runs once, in the context that turns the marker on: at an import with the
marker, and in a later carrier through `app.StandingPersistsMarkers` (see
Selection). A second run changes nothing, and an export taken afterwards
imports again unchanged.

- **History has to be carried.** A record returns to the standing its status
  history names. A genesis that does not carry the status transitions and
  their counters returns every faded record to ACTIVE (PROVISIONAL for a
  conjecture), one that stood VERIFIED included. A restart that should bring
  records back VERIFIED must carry their history.
- **Domain counts.** The active and at-risk counts of each domain that had a
  restored record are recounted from its facts in one pass, as the incremental
  bookkeeping counts them: a record counts as active from its creation until
  metabolism moves it, so every record that has not faded is active, held,
  disproven and revoked records included, and an AT_RISK record is at risk.
  EXPIRED and PRUNED records are not counted. This is not the split of the
  metabolism status query, which counts only VERIFIED, ACTIVE and PROVISIONAL
  as active. Other domains keep their counts. The counts feed domain pressure,
  which with the marker on reaches only a new record's birth energy, which no
  longer decides standing, and the `DomainCapacity` query.
- A niche-pruned record keeps energy 0 and its niche fields. It rejoins its
  niche's members; with competition off, a niche may hold more than its maximum.
- A record without history returns to ACTIVE (PROVISIONAL for a conjecture).

**The twin-text rule.** A PRUNED record whose text a later claim has taken
stays PRUNED. Pruning released the record's text: an entry in the dedup index
that names a PRUNED record no longer blocks a claim with that text. If an entry
for the record's claim, under its content hash (`0x09`) or its canonical hash
(`0x34`), now names another record, a later claim has taken the text. S5 then
keeps the PRUNED record as it is, lists it in its result and names it in the
node log. This holds whatever became of the later claim: accepted, still under
review, rejected, malformed or starved. So it holds even if that later claim
never stands, and then no record stands on the text. Nothing in this draft
returns such a record later.

Why: each hash has one entry, and admission reads only the record its entry
names. Restoring the PRUNED record while the later one stands would put two
standing records on one text. Restoring it while the later one does not stand
would leave the entry naming a record that does not block, so the record that
stands on the text would not hold it. Pointing the entry back at the restored
record would not last: import rebuilds the entries from the claims in
admission order, so the later claim takes the entry back at the next export
and import. Keeping the record is the choice that stays the same across export
and import and runs once.

This is the draft's judgment, not a settled rule, and it is open for the
independent reviewer to weigh. The alternatives are to restore both records,
or to restore the old one when its taker does not stand; the second needs the
dedup check to consider every standing holder of a hash, a larger change.

## What it leaves alone

Confidence growth over time (`AdvanceConfidence`), fitness scores, the trust
and capture scores, panel rules, the 100 ZRN reviewer balance, energy (still
set at birth, no longer deciding standing), coins paid for patronage before the
marker, and every legacy code path, which chains without the marker still run.
It adds no carrier upgrade and edits no open draft. Domain statistics are not
part of the genesis export, as before.

Draft #195 keeps a starved fact open to challenge and a pruned conjecture an
open question. Where this marker is on nothing starves or is pruned any more,
so it is unnecessary there, except for records the twin-text rule keeps
PRUNED: for those, conjectures included, #195's case remains. Draft #189's
metabolism exemption for doctrine has nothing left to exempt there.

## With it off

Every path, store byte, event and gas unit is as before.
`TestStandingPersists_OffGolden` pins the knowledge store, every event, every
bank call, the gas consumed and a fresh re-import, over claims, three
challenge endings, a contradiction, a patronage payment and 80 fitness epochs,
as recorded on `47ad43a7` before the marker existed.

## Tests

`x/knowledge/keeper/standing_persists_test.go`,
`standing_persists_internal_test.go` and `standing_persists_golden_test.go`;
`app/standing_persists_marker_test.go`. They run each rule on and off: 200
fitness epochs past the old limits; real panels that accept, reject, are
inconclusive or malformed, and a starved challenge, from VERIFIED and from
ACTIVE; a contradiction released after its counter-fact falls; overlapping
holds; a conjecture; import of faded records with and without history, a
conjecture, AT_RISK and EXPIRED records and a niche-pruned record; a second run,
the restoration events and an export-import round trip; PRUNED records whose
text was taken again, by the same text or by the same structure only, and a
structured one whose own entry names it; an AT_RISK record that the registry's
`Enable` restores and that can then be challenged; the marker fault before any
write, under both begin-block bodies; refused patronage moving no coin; and the
cooldown over 4,000 records. The claim-integrity scenarios whose ends this rule
changes run under both selections (`survivalSelections`).
