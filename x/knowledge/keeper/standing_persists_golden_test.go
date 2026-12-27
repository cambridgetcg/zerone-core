package keeper_test

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zerone-chain/zerone/x/knowledge/types"
)

// spDomainEpoch is the default fitness epoch, in blocks.
const spDomainEpoch = 10_000

// setupStandingTest is DefaultGenesis plus bootstrap funding, with the
// standing-persists selection set to on.
func setupStandingTest(t *testing.T, on bool) *v11Fixture {
	t.Helper()
	gs := types.DefaultGenesis()
	gs.BootstrapFundAllocation = "22222000000"
	gs.StandingPersistsEnabled = on
	return newClaimIntegrityGenesisFixture(t, "standing-persists-test", gs)
}

// standingRecords are the records spScenario creates, and the challenge
// claim that disproved the counter-fact.
type standingRecords struct {
	survived, starved, malformed, patronised, contested, counter, disproval string
}

// spScenario is every path the rule touches, through real handlers, panels
// and begin blocks: claims admitted under the cooldown, a challenge each that
// a panel rejects, that starves and that a panel finds malformed, a patronage
// payment, a contradiction accepted and then undone by the disproval of its
// counter-fact, and 80 fitness epochs, past the 66 in which an unused record
// went from VERIFIED to PRUNED.
func spScenario(t *testing.T, f *v11Fixture) standingRecords {
	t.Helper()
	var r standingRecords
	_, r.survived, _ = f.contraTarget(t, "sp-survived", "Synthetic standing probe: record S, whose challenge a panel rejects.")
	_, r.starved, _ = f.contraTarget(t, "sp-starved", "Synthetic standing probe: record T, whose challenge no panel reviews.")
	_, r.malformed, _ = f.contraTarget(t, "sp-malformed", "Synthetic standing probe: record M, whose challenge a panel finds malformed.")
	_, r.patronised, _ = f.contraTarget(t, "sp-patronised", "Synthetic standing probe: record P, which a patron pays for.")
	_, r.contested, _, r.counter = f.vdContested(t, "sp")

	c := f.challenge(t, v11Addr("sp-challenger-s"), r.survived)
	require.Equal(t, types.Verdict_VERDICT_REJECT, f.decide(t, c, "reject", v11Reviewers()...).Verdict)
	c = f.challenge(t, v11Addr("sp-challenger-t"), r.starved)
	f.starve(t, c)
	c = f.challenge(t, v11Addr("sp-challenger-m"), r.malformed)
	require.Equal(t, types.Verdict_VERDICT_MALFORMED, f.decide(t, c, "malformed", v11Reviewers()...).Verdict)
	r.disproval = f.vdDisprove(t, v11Addr("sp-challenger-k"), r.counter)

	_, _ = f.server.PatronizeFact(f.ctx, &types.MsgPatronizeFact{
		Patron: v11Addr("sp-patron"), FactId: r.patronised, Amount: "1000000", DurationBlocks: 5 * spDomainEpoch,
	})
	f.requireNoLiveRounds(t)
	f.spEpochs(t, 80)
	return r
}

// spEpochs runs BeginBlock at each of the next n fitness-epoch heights.
// Skipped heights run nothing.
func (f *v11Fixture) spEpochs(t *testing.T, n uint64) {
	t.Helper()
	first := uint64(f.ctx.BlockHeight())/spDomainEpoch + 1
	for epoch := first; epoch < first+n; epoch++ {
		f.advanceTo(t, epoch*spDomainEpoch)
		require.NoError(t, f.k.BeginBlocker(f.ctx))
	}
}

// spObservation digests what a run leaves: the knowledge store, every event,
// every bank call, the gas consumed, and the store of a fresh import of the
// final export.
type spObservation struct {
	store, events, bank, reimport string
	gas                           uint64
}

func spObserve(t *testing.T, f *v11Fixture) spObservation {
	t.Helper()
	var o spObservation
	o.store, _ = f.storeDigest(t)
	h := sha256.New()
	for _, event := range f.ctx.EventManager().Events() {
		fmt.Fprintf(h, "%s", event.Type)
		for _, attr := range event.Attributes {
			fmt.Fprintf(h, "|%s=%s", attr.Key, attr.Value)
		}
		fmt.Fprintln(h)
	}
	o.events = hex.EncodeToString(h.Sum(nil))
	bank := sha256.New()
	for _, call := range f.bank.sendCalls {
		fmt.Fprintf(bank, "%s>%s:%s\n", call.from, call.to, call.coins.String())
	}
	o.bank = hex.EncodeToString(bank.Sum(nil))
	o.gas = f.ctx.GasMeter().GasConsumed()
	fresh := newKnowledgeStoreFixture(t, f.ctx.ChainID())
	fresh.advanceTo(t, uint64(f.ctx.BlockHeight()))
	require.NoError(t, fresh.k.InitGenesis(fresh.ctx, f.k.ExportGenesis(f.ctx)))
	o.reimport, _ = fresh.storeDigest(t)
	return o
}

// The scenario with the standing-persists marker off, recorded on 47ad43a7,
// before the marker existed. With it off, no path, store byte, event, bank
// call or gas unit may move.
var spGoldenOff = spObservation{
	store:    "d1ef19296bcd9b7bf4b895dad800ee5202612217f80e3b53d3af6543168360fe",
	events:   "b4ac8b4a7ab169cfd1d3a33e6ef0a24037352cbfb1344582fe17b0e7a6221527",
	bank:     "422647f57c667c17df8648353ca81d2dc033a580aee2433165bee93df7731adf",
	reimport: "8620fee444c93d93d5eb27f0528b163e33f57775977827f6defcf719f92fa5a9",
	gas:      181_732_204,
}

func TestStandingPersists_OffGolden(t *testing.T) {
	f := setupStandingTest(t, false)
	spScenario(t, f)
	got := spObserve(t, f)
	t.Logf("standing persists off: %+v", got)
	require.Equal(t, spGoldenOff, got)
}
