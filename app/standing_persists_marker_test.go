package app

import (
	"bytes"
	"encoding/json"
	"testing"

	"cosmossdk.io/log"
	sdkmath "cosmossdk.io/math"
	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	knowledgekeeper "github.com/zerone-chain/zerone/x/knowledge/keeper"
	knowledgetypes "github.com/zerone-chain/zerone/x/knowledge/types"
)

const standingPersistsTestChainID = "standing-persists-marker"

func standingPersistsInitChain(t *testing.T, mutate func(map[string]json.RawMessage)) (*ZeroneApp, sdk.Context, error) {
	t.Helper()
	builder := NewZeroneApp(log.NewNopLogger(), dbm.NewMemDB(), nil, true, simtestutil.NewAppOptionsWithFlagHome(t.TempDir()))
	g := sdk053IBC10GenesisWithValidator(t, builder)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(g["knowledge"], &fields))
	require.JSONEq(t, "true", string(fields["standing_persists_enabled"]), "native genesis selects standing persists")
	mutate(fields)
	raw, err := json.Marshal(fields)
	require.NoError(t, err)
	g["knowledge"] = raw
	a := NewZeroneApp(log.NewNopLogger(), dbm.NewMemDB(), nil, true, simtestutil.NewAppOptionsWithFlagHome(t.TempDir()), baseapp.SetChainID(standingPersistsTestChainID))
	state, err := json.Marshal(g)
	require.NoError(t, err)
	ctx := a.NewUncachedContext(false, cmtproto.Header{ChainID: standingPersistsTestChainID})
	_, err = a.InitChainer(ctx, &abci.RequestInitChain{ChainId: standingPersistsTestChainID, AppStateBytes: state})
	return a, ctx, err
}

// Through the real InitChain: native genesis writes the marker at knowledge
// 0x9A, and it is no consensus-repairs marker location. With nothing faded,
// the registry's Enable writes exactly that key in all of the app's stores.
func TestStandingPersistsRegistryWritesOnlyItsOwnKey(t *testing.T) {
	a, ctx, err := standingPersistsInitChain(t, func(map[string]json.RawMessage) {})
	require.NoError(t, err)
	markers := a.StandingPersistsMarkers()
	require.Len(t, markers, 1)
	require.Equal(t, StandingPersistsGenesisSelections(), []ActivationSelection{{markers[0].Module, markers[0].Name}})
	key := []byte{0x9A}
	for _, earlier := range append(consensusRepairsMarkerLocations(), consensusRepairsV2MarkerLocations()...) {
		require.False(t, earlier.store == "knowledge" && bytes.Equal(earlier.key, key))
	}
	on, err := markers[0].Enabled(ctx)
	require.NoError(t, err)
	require.True(t, on)

	ctx.KVStore(a.keys["knowledge"]).Delete(key)
	cache, _ := ctx.CacheContext()
	before := claimIntegrityAllStores(t, a, cache)
	require.NoError(t, markers[0].Enable(cache))
	after := claimIntegrityAllStores(t, a, cache)
	row := "knowledge:" + string(key)
	require.Nil(t, before[row])
	require.Equal(t, []byte{1}, after[row])
	delete(after, row)
	require.Equal(t, before, after, "with nothing faded, Enable writes only its own key")
}

// A record that faded before the marker came on. Turning the marker on
// through the registry entry returns it to its standing in the same context,
// so it is not left frozen, and it can be challenged again.
func TestStandingPersistsRegistryEnableRestoresFadedRecords(t *testing.T) {
	a, ctx, err := standingPersistsInitChain(t, func(map[string]json.RawMessage) {})
	require.NoError(t, err)
	ctx.KVStore(a.keys["knowledge"]).Delete([]byte{0x9A})
	k := a.KnowledgeKeeper
	fact := &knowledgetypes.Fact{
		Id: "standing-persists-faded", Domain: "physics", Category: "empirical", Confidence: 800_000,
		Content: "A synthetic record that faded while nobody looked at it.", Submitter: settlementAddress(240).String(),
		Status: knowledgetypes.FactStatus_FACT_STATUS_VERIFIED,
	}
	require.NoError(t, k.SetFact(ctx, fact))
	fact.Status, fact.AtRiskSinceEpoch = knowledgetypes.FactStatus_FACT_STATUS_AT_RISK, 7
	require.NoError(t, k.SetFact(ctx, fact))

	params, err := k.GetParams(ctx)
	require.NoError(t, err)
	stake := knowledgekeeper.EffectiveMinChallengeStake(params, fact.Confidence)
	challenger := settlementAddress(241)
	coins := sdk.NewCoins(sdk.NewCoin("uzrn", sdkmath.NewIntFromBigInt(stake).MulRaw(2)))
	require.NoError(t, a.BankKeeper.MintCoins(ctx, knowledgetypes.BootstrapFundModuleName, coins))
	require.NoError(t, a.BankKeeper.SendCoinsFromModuleToAccount(ctx, knowledgetypes.BootstrapFundModuleName, challenger, coins))
	server := knowledgekeeper.NewMsgServerImpl(k)
	challenge := func(ctx sdk.Context) error {
		_, err := server.ChallengeFact(ctx, &knowledgetypes.MsgChallengeFact{
			Challenger: challenger.String(), FactId: fact.Id, Stake: stake.String(), Reason: "A synthetic challenge of a restored record.",
		})
		return err
	}
	refused, _ := ctx.CacheContext()
	require.ErrorContains(t, challenge(refused), "not in a challengeable state (status: FACT_STATUS_AT_RISK)")

	cache, write := ctx.CacheContext()
	require.NoError(t, a.StandingPersistsMarkers()[0].Enable(cache))
	write()
	restored, found := k.GetFact(ctx, fact.Id)
	require.True(t, found)
	require.Equal(t, knowledgetypes.FactStatus_FACT_STATUS_VERIFIED, restored.Status, "the standing it held before it faded")
	require.Zero(t, restored.AtRiskSinceEpoch)
	history, err := k.GetStatusHistoryChecked(ctx, fact.Id)
	require.NoError(t, err)
	last := history[len(history)-1]
	require.Equal(t, knowledgetypes.FactStatus_FACT_STATUS_AT_RISK, last.PriorStatus)
	require.Equal(t, knowledgetypes.FactStatus_FACT_STATUS_VERIFIED, last.NewStatus)
	require.Equal(t, "standing_persists", last.CauseEventType)

	require.NoError(t, challenge(ctx))
	challenged, _ := k.GetFact(ctx, fact.Id)
	require.Equal(t, knowledgetypes.FactStatus_FACT_STATUS_CHALLENGED, challenged.Status)
}

// No carrier exists, so InitChain does not require the selection: a genesis
// without the field, or with it false, starts with the marker off, and every
// consensus-repairs marker is still on.
func TestStandingPersistsSelectionIsNotRequired(t *testing.T) {
	for _, mode := range []string{"absent", "false"} {
		t.Run(mode, func(t *testing.T) {
			a, ctx, err := standingPersistsInitChain(t, func(fields map[string]json.RawMessage) {
				if mode == "absent" {
					delete(fields, "standing_persists_enabled")
				} else {
					fields["standing_persists_enabled"] = json.RawMessage("false")
				}
			})
			require.NoError(t, err)
			on, err := a.StandingPersistsMarkers()[0].Enabled(ctx)
			require.NoError(t, err)
			require.False(t, on)
			for _, marker := range append(a.ConsensusRepairsV1Markers(), a.ConsensusRepairsV2Markers()...) {
				on, err := marker.Enabled(ctx)
				require.NoError(t, err)
				require.True(t, on, "%s.%s", marker.Module, marker.Name)
			}
		})
	}
}
