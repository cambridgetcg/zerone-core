package keeper

import (
	"context"
	"fmt"
	"sort"

	sdk "github.com/cosmos/cosmos-sdk/types"
	"google.golang.org/protobuf/proto"

	"github.com/zerone-chain/zerone/internal/activation"
	"github.com/zerone-chain/zerone/x/knowledge/types"
)

// Standing persists (docs/specs/knowledge-standing-persists-v1.md). A record
// does not lose its standing because nobody looked at it: with the marker on,
// standing changes only by review, challenge or correction. Five changes
// follow the marker:
//
//   - S1: at a fitness epoch, competition and metabolism do not run
//     (roundsExecution.ProcessCompetition, ProcessMetabolism).
//   - S2: MsgPatronizeFact is refused (msg_server.go).
//   - S3: the claim cooldown no longer grows with a domain's population
//     (MsgSubmitClaim and MsgPostConjecture call effectiveCooldown without
//     domain pressure).
//   - S4: on claim integrity's paths, which the marker requires, a hold that
//     ends without refuting an established record returns it to the standing
//     it held before the hold began (restoredStanding). Conjectures and
//     remaining contest reasons are as claim integrity rules.
//   - S5: records that faded before the marker came on are returned once to
//     their earlier standing (RestoreFadedStanding, run by
//     EnableStandingPersists).
//
// With the marker off, every path is the one it was.

// causeStandingPersists is the transition cause of an S5 restoration.
const causeStandingPersists = "standing_persists"

// StandingPersistsEnabled reports whether standing persists. The marker at
// types.StandingPersistsEnabledKey is the only selector: native genesis
// writes it, and a later carrier may. No message or param toggles it, and
// nothing clears it. activation.Read charges no gas, and an unreadable or
// malformed marker is an error wrapping activation.ErrMarkerFault.
func (k Keeper) StandingPersistsEnabled(ctx context.Context) (bool, error) {
	return activation.Read(ctx, k.storeService, types.StandingPersistsEnabledKey, "standing persists")
}

// EnableStandingPersists turns standing persisting on. It sets the marker and,
// in the same context, returns the records that had faded to their standing
// (RestoreFadedStanding). The two are one step, so nothing that turns the
// marker on, an import or a carrier through app.StandingPersistsMarkers, can
// leave AT_RISK or EXPIRED records frozen: with the marker on nothing moves
// them, and a challenge refuses them. It needs record integrity, so that
// every status change is in the history S4 and S5 read, and claim integrity,
// whose contest rules S4 keeps and whose transitions name each challenge. A
// second call changes nothing.
func (k Keeper) EnableStandingPersists(ctx context.Context) error {
	_, err := k.enableStandingPersists(ctx)
	return err
}

// enableStandingPersists is EnableStandingPersists, reporting what
// RestoreFadedStanding restored and kept.
func (k Keeper) enableStandingPersists(ctx context.Context) (StandingRestoration, error) {
	for _, predecessor := range []struct {
		name    string
		enabled func(context.Context) (bool, error)
	}{
		{"record integrity", k.RecordIntegrityEnabled},
		{"claim integrity", k.ClaimIntegrityEnabled},
	} {
		on, err := predecessor.enabled(ctx)
		if err != nil {
			return StandingRestoration{}, fmt.Errorf("standing persists requires %s: %w", predecessor.name, err)
		}
		if !on {
			return StandingRestoration{}, fmt.Errorf("standing persists requires %s", predecessor.name)
		}
	}
	if err := activation.Enable(ctx, k.storeService, types.StandingPersistsEnabledKey, "standing persists"); err != nil {
		return StandingRestoration{}, err
	}
	restoration, err := k.RestoreFadedStanding(ctx)
	if err != nil {
		return restoration, fmt.Errorf("restore faded standing: %w", err)
	}
	// BaseApp.InitChain discards events, so at import the node log is the
	// record of what was restored and what was kept.
	k.Logger(ctx).Info("standing persists: faded records", "restored", len(restoration.Restored), "kept", len(restoration.Kept))
	for _, id := range restoration.Kept {
		k.Logger(ctx).Info("standing persists: pruned record kept, its text was taken since", "fact_id", id)
	}
	return restoration, nil
}

// ProcessCompetition and ProcessMetabolism shadow the Keeper's for the
// begin-block bodies, pinned ones included, which keep their call spelling.
// They are the only automatic writers of AT_RISK, EXPIRED and PRUNED, so with
// standing persisting neither runs (S1). Metabolism also cleared the
// per-epoch citation counters, which would otherwise grow with every
// citation; that clearing stays. The Keeper's own methods are unchanged.
func (k roundsExecution) ProcessCompetition(ctx context.Context, epoch uint64) error {
	if k.standingPersists {
		return nil
	}
	return k.Keeper.ProcessCompetition(ctx, epoch)
}

func (k roundsExecution) ProcessMetabolism(ctx context.Context, epoch uint64) error {
	if k.standingPersists {
		k.ResetEpochCitationCounters(ctx)
		return nil
	}
	return k.Keeper.ProcessMetabolism(ctx, epoch)
}

// restoredStanding is the status an established fact takes when a challenge
// or a contradiction ends without refuting it and no contest reason remains
// (S4). With standing persisting it is the standing the fact held before the
// hold began, read from its history (priorStanding). Otherwise, for a
// conjecture, or when the history does not say or cannot be read, it is
// fallback: what claim integrity gives today. A history that cannot be read
// is logged, so a node operator can see that the fallback was used.
func (k roundsExecution) restoredStanding(ctx context.Context, fact *types.Fact, fallback types.FactStatus) types.FactStatus {
	if !k.standingPersists || IsConjecture(fact) {
		return fallback
	}
	status, ok, err := k.priorStanding(ctx, fact)
	if err != nil {
		k.Logger(ctx).Error("standing persists: status history cannot be read; today's outcome is used",
			"fact_id", fact.Id, "status", fallback.String(), "error", err)
		return fallback
	}
	if !ok {
		return fallback
	}
	return status
}

// settledStanding names the statuses a record stands in between holds:
// VERIFIED, ACTIVE and PROVISIONAL.
func settledStanding(status types.FactStatus) bool {
	switch status {
	case types.FactStatus_FACT_STATUS_VERIFIED,
		types.FactStatus_FACT_STATUS_ACTIVE,
		types.FactStatus_FACT_STATUS_PROVISIONAL:
		return true
	}
	return false
}

// priorStanding is the last settled standing fact's recorded history names,
// as the prior or the new status of a transition. Holds (CHALLENGED,
// CONTESTED) and fading (AT_RISK, EXPIRED, PRUNED) are passed over, so when
// holds overlap, or a fact faded, it is the standing before the first of
// them. ok is false when the history does not say: it is empty, names no
// settled standing, or its latest transition does not end in the fact's
// current status.
func (k Keeper) priorStanding(ctx context.Context, fact *types.Fact) (types.FactStatus, bool, error) {
	history, err := k.GetStatusHistoryChecked(ctx, fact.Id)
	if err != nil {
		return types.FactStatus_FACT_STATUS_UNSPECIFIED, false, err
	}
	standing := types.FactStatus_FACT_STATUS_UNSPECIFIED
	if len(history) == 0 || history[len(history)-1].NewStatus != fact.Status {
		return standing, false, nil
	}
	for _, t := range history {
		for _, status := range []types.FactStatus{t.PriorStatus, t.NewStatus} {
			if settledStanding(status) {
				standing = status
			}
		}
	}
	return standing, standing != types.FactStatus_FACT_STATUS_UNSPECIFIED, nil
}

// faded names the statuses only metabolism and competition wrote.
func faded(status types.FactStatus) bool {
	switch status {
	case types.FactStatus_FACT_STATUS_AT_RISK,
		types.FactStatus_FACT_STATUS_EXPIRED,
		types.FactStatus_FACT_STATUS_PRUNED:
		return true
	}
	return false
}

// StandingRestoration lists, by fact ID in key order, the records
// RestoreFadedStanding returned to their standing and the PRUNED records it
// kept because their text has since been taken by another record.
type StandingRestoration struct {
	Restored, Kept []string
}

// RestoreFadedStanding is S5. Each AT_RISK, EXPIRED or PRUNED record returns
// to the standing it held before it faded (priorStanding): PROVISIONAL for a
// conjecture, and ACTIVE when its history does not say. Each restoration is
// one appended transition with cause standing_persists; at_risk_since_epoch
// is cleared, and energy, fitness and niche fields are left as they are. The
// population counts of each domain that had a restored record are then
// recounted from its facts (recountDomains). History is never rewritten.
//
// A PRUNED record had released its text to the dedup index. When an entry for
// its claim's hashes now names another record, that record, admitted after
// the fall, speaks for the text, and this one is kept as it is, whatever
// became of the later claim: restoring it would stand two records on one
// text, or leave the entry naming a record that no longer blocks while this
// one stands (the spec's twin-text rule).
//
// It needs the marker on. EnableStandingPersists runs it once, in the context
// that sets the marker: at an import with the marker, or in a later carrier.
// A second run changes nothing. A record or history that cannot be read is
// an error, and the caller's cache discards every write.
func (k Keeper) RestoreFadedStanding(ctx context.Context) (StandingRestoration, error) {
	var result StandingRestoration
	on, err := k.StandingPersistsEnabled(ctx)
	if err != nil {
		return result, err
	}
	if !on {
		return result, fmt.Errorf("restoring faded standing requires the standing-persists marker")
	}
	facts, err := k.allFactsChecked(ctx)
	if err != nil {
		return result, err
	}
	touched := map[string]bool{}
	for _, fact := range facts {
		if !faded(fact.Status) {
			continue
		}
		if fact.Status == types.FactStatus_FACT_STATUS_PRUNED {
			taken, err := k.textTakenSince(ctx, fact)
			if err != nil {
				return result, fmt.Errorf("fact %s dedup entries: %w", fact.Id, err)
			}
			if taken {
				result.Kept = append(result.Kept, fact.Id)
				continue
			}
		}
		standing, ok, err := k.priorStanding(ctx, fact)
		if err != nil {
			return result, fmt.Errorf("fact %s history: %w", fact.Id, err)
		}
		if !ok || IsConjecture(fact) {
			standing = RestoredStatusFor(fact)
		}
		old := fact.Status
		fact.Status = standing
		fact.AtRiskSinceEpoch = 0
		if err := k.SetFact(withTransitionCause(ctx, fact.Id, causeStandingPersists, ""), fact); err != nil {
			return result, err
		}
		sdk.UnwrapSDKContext(ctx).EventManager().EmitEvent(sdk.NewEvent(
			"zerone.knowledge.fact_status_changed",
			sdk.NewAttribute("fact_id", fact.Id),
			sdk.NewAttribute("old_status", old.String()),
			sdk.NewAttribute("new_status", fact.Status.String()),
			sdk.NewAttribute("energy", fmt.Sprintf("%d", fact.Energy)),
			sdk.NewAttribute("reason", causeStandingPersists),
			sdk.NewAttribute("epoch", "0"),
		))
		result.Restored = append(result.Restored, fact.Id)
		if fact.Domain != "" {
			touched[fact.Domain] = true
		}
	}
	k.recountDomains(ctx, facts, touched)
	return result, nil
}

// textTakenSince reports whether a dedup entry for fact's claim hashes (0x09,
// 0x34) names a record other than fact or its claim. A fact without a claim,
// or a claim without hashes, has no entry to lose.
func (k Keeper) textTakenSince(ctx context.Context, fact *types.Fact) (bool, error) {
	if fact.ClaimId == "" {
		return false, nil
	}
	claim, err := k.getClaimRecordChecked(ctx, fact.ClaimId)
	if err != nil || claim == nil {
		return false, err
	}
	store := k.storeService.OpenKVStore(ctx)
	for _, entry := range []struct {
		hash string
		key  func(string) []byte
	}{{claim.ContentHash, types.ContentHashKey}, {claim.CanonicalHash, types.CanonicalHashKey}} {
		if entry.hash == "" {
			continue
		}
		bz, err := store.Get(entry.key(entry.hash))
		if err != nil {
			return false, err
		}
		if bz != nil && string(bz) != fact.Id && string(bz) != fact.ClaimId {
			return true, nil
		}
	}
	return false, nil
}

// recountDomains sets ActiveCount and AtRiskCount of each touched domain from
// its facts, in one pass, counting as the incremental bookkeeping does: a
// record is counted active from its creation until metabolism moves it, so
// every record that has not faded is active, held, disproven and revoked
// records included, and AT_RISK is at risk. EXPIRED and PRUNED records are
// not counted. Energy and mentorship figures are kept.
func (k Keeper) recountDomains(ctx context.Context, facts []*types.Fact, touched map[string]bool) {
	type population struct{ active, atRisk uint64 }
	counts := make(map[string]*population, len(touched))
	domains := make([]string, 0, len(touched))
	for domain := range touched {
		counts[domain] = &population{}
		domains = append(domains, domain)
	}
	for _, fact := range facts {
		count, ok := counts[fact.Domain]
		switch {
		case !ok:
		case fact.Status == types.FactStatus_FACT_STATUS_AT_RISK:
			count.atRisk++
		case !faded(fact.Status):
			count.active++
		}
	}
	sort.Strings(domains)
	for _, domain := range domains {
		stats, _ := k.GetDomainStats(ctx, domain)
		stats.Domain, stats.ActiveCount, stats.AtRiskCount = domain, counts[domain].active, counts[domain].atRisk
		k.SetDomainStats(ctx, stats)
	}
}

// allFactsChecked reads every stored fact in key order, refusing a record
// that does not decode or whose key its payload does not rebuild.
func (k Keeper) allFactsChecked(ctx context.Context) ([]*types.Fact, error) {
	it, err := k.storeService.OpenKVStore(ctx).Iterator(types.FactKeyPrefix, prefixEndBytes(types.FactKeyPrefix))
	if err != nil {
		return nil, err
	}
	defer it.Close()
	var facts []*types.Fact
	for ; it.Valid(); it.Next() {
		// validateToKStoredRecord also rebuilds the key from the payload.
		if err := validateToKStoredRecord(it.Key(), it.Value()); err != nil {
			return nil, err
		}
		fact := &types.Fact{}
		if err := proto.Unmarshal(it.Value(), fact); err != nil {
			return nil, err
		}
		facts = append(facts, fact)
	}
	return facts, historyIteratorError(it)
}

// initGenesisStandingPersists writes the selection, which runs S5 once on
// what was imported (EnableStandingPersists). It sits outside
// initGenesisLegacy, whose body stays pinned, and runs on both import paths.
// Only an explicit true writes the marker.
func (k Keeper) initGenesisStandingPersists(ctx context.Context, gs *types.GenesisState) error {
	if !gs.StandingPersistsEnabled {
		return nil
	}
	return k.EnableStandingPersists(ctx)
}

// exportGenesisStandingPersists reads the marker back into gs. A fault panics
// with its activation.ErrMarkerFault chain, as the markers in
// exportGenesisLegacy do, so a malformed marker is never exported as off.
func (k Keeper) exportGenesisStandingPersists(ctx context.Context, gs *types.GenesisState) {
	on, err := k.StandingPersistsEnabled(ctx)
	if err != nil {
		panic(err)
	}
	gs.StandingPersistsEnabled = on
}
