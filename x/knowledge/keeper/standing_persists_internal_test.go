package keeper

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zerone-chain/zerone/internal/activation"
	"github.com/zerone-chain/zerone/x/knowledge/types"
)

// A standing-persists fault stops the block before any write, under both
// inconclusive-accounting begin-block bodies: one read, no write, no gas, no
// event.
func TestStandingPersistsMarkerFaultBeforeAnyWrite(t *testing.T) {
	for _, q2 := range []bool{false, true} {
		for _, value := range [][]byte{{0}, {2}, {1, 1}, nil} {
			t.Run(fmt.Sprintf("q2=%t/value=%v", q2, value), func(t *testing.T) {
				f := newQ2Fixture(t, q2)
				f.seed(t, "fault", []string{"accept", "", "", ""})
				if value == nil {
					f.probe.failOp, f.probe.failPrefix = "get", types.StandingPersistsEnabledKey
				} else {
					f.ctx.KVStore(f.keys[0]).Set(types.StandingPersistsEnabledKey, value)
				}
				f.ctx = f.ctx.WithBlockHeight(10_000) // a fitness epoch
				before := f.snapshot(t)
				f.resetObservation()
				require.ErrorIs(t, f.k.BeginBlocker(f.ctx), activation.ErrMarkerFault)
				require.Zero(t, f.probe.writes)
				require.Zero(t, f.ctx.GasMeter().GasConsumed())
				require.Empty(t, f.ctx.EventManager().Events())
				require.Equal(t, before, f.snapshot(t))
			})
		}
	}
}

// The marker gates the epoch steps of both begin-block bodies, the pinned
// legacy one included, through roundsExecution's shadowing methods.
func TestStandingPersistsGatesBothBeginBlockBodies(t *testing.T) {
	for _, q2 := range []bool{false, true} {
		for _, on := range []bool{false, true} {
			t.Run(fmt.Sprintf("q2=%t/on=%t", q2, on), func(t *testing.T) {
				f := newQ2Fixture(t, q2)
				fact := &types.Fact{Id: "sp-low-energy", Content: "A record about to fade.", Domain: "physics", Status: types.FactStatus_FACT_STATUS_VERIFIED, Energy: 1}
				require.NoError(t, f.k.SetFact(f.ctx, fact))
				if on {
					f.ctx.KVStore(f.keys[0]).Set(types.StandingPersistsEnabledKey, []byte{1})
				}
				f.ctx = f.ctx.WithBlockHeight(10_000)
				require.NoError(t, f.k.BeginBlocker(f.ctx))
				got, found := f.k.GetFact(f.ctx, fact.Id)
				require.True(t, found)
				if on {
					require.Equal(t, types.FactStatus_FACT_STATUS_VERIFIED, got.Status)
					require.EqualValues(t, 1, got.Energy)
				} else {
					require.Equal(t, types.FactStatus_FACT_STATUS_AT_RISK, got.Status)
				}
			})
		}
	}
}

// priorStanding reads the last settled standing from the history, passing
// over holds and fading, and says when the history does not say.
func TestStandingPersistsPriorStanding(t *testing.T) {
	const (
		none   = types.FactStatus_FACT_STATUS_UNSPECIFIED
		ver    = types.FactStatus_FACT_STATUS_VERIFIED
		act    = types.FactStatus_FACT_STATUS_ACTIVE
		prov   = types.FactStatus_FACT_STATUS_PROVISIONAL
		chall  = types.FactStatus_FACT_STATUS_CHALLENGED
		cont   = types.FactStatus_FACT_STATUS_CONTESTED
		risk   = types.FactStatus_FACT_STATUS_AT_RISK
		pruned = types.FactStatus_FACT_STATUS_PRUNED
	)
	for _, tc := range []struct {
		name    string
		status  types.FactStatus
		history []types.FactStatus
		want    types.FactStatus
		ok      bool
	}{
		{"one hold", chall, []types.FactStatus{none, ver, chall}, ver, true},
		{"after a survival", chall, []types.FactStatus{none, ver, chall, act, chall}, act, true},
		{"overlapping holds", chall, []types.FactStatus{none, act, cont, chall}, act, true},
		{"faded", pruned, []types.FactStatus{none, ver, risk, pruned}, ver, true},
		{"provisional", chall, []types.FactStatus{none, prov, chall}, prov, true},
		{"no history", chall, nil, none, false},
		{"history behind the record", chall, []types.FactStatus{none, ver}, none, false},
		{"no settled standing", pruned, []types.FactStatus{none, risk, pruned}, none, false},
		{"genesis record without creation", cont, []types.FactStatus{ver, cont}, ver, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newQ2Fixture(t, false)
			require.NoError(t, f.k.EnableRecordIntegrity(f.ctx))
			fact := &types.Fact{Id: "sp-prior", Content: "A record.", Domain: "physics", Status: tc.status}
			require.NoError(t, f.k.SetFactSkipTransition(f.ctx, fact))
			for i := 1; i < len(tc.history); i++ {
				require.NoError(t, f.k.RecordStatusTransition(f.ctx, &types.StatusTransition{FactId: fact.Id, PriorStatus: tc.history[i-1], NewStatus: tc.history[i], BlockHeight: uint64(i)}))
			}
			got, ok, err := f.k.priorStanding(f.ctx, fact)
			require.NoError(t, err)
			require.Equal(t, tc.ok, ok)
			require.Equal(t, tc.want, got)
			execution := roundsExecution{Keeper: f.k, standingPersists: true}
			fallback := types.FactStatus_FACT_STATUS_ACTIVE
			if tc.ok {
				fallback = tc.want
			}
			require.Equal(t, fallback, execution.restoredStanding(f.ctx, fact, types.FactStatus_FACT_STATUS_ACTIVE))
			require.Equal(t, types.FactStatus_FACT_STATUS_ACTIVE, roundsExecution{Keeper: f.k}.restoredStanding(f.ctx, fact, types.FactStatus_FACT_STATUS_ACTIVE), "off: the fallback")
		})
	}
}
