package keeper_test

import (
	"math"
	"strings"
	"testing"

	storetypes "cosmossdk.io/store/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/stretchr/testify/require"

	"github.com/zerone-chain/zerone/internal/activation"
	knowledgetypes "github.com/zerone-chain/zerone/x/knowledge/types"
	"github.com/zerone-chain/zerone/x/substrate_bridge/keeper"
	"github.com/zerone-chain/zerone/x/substrate_bridge/types"
)

func TestCanonicalBridgeHardening_KeyAndActivationContract(t *testing.T) {
	require.Equal(t, []byte{0x92}, types.CanonicalBridgeHardeningEnabledKey)
	require.True(t, types.IsTypedGenesisStateKey(types.CanonicalBridgeHardeningEnabledKey))
	require.False(t, types.IsAllowedGenesisStateKey(types.CanonicalBridgeHardeningEnabledKey))

	f := newQualificationSemanticsFixture(t)
	f.initGenesis(t, f.am.DefaultGenesis(f.cdc))

	// Default-off and gas-free read.
	gassedCtx := f.ctx.WithGasMeter(storetypes.NewGasMeter(10_000))
	enabled, err := f.k.CanonicalBridgeHardeningEnabled(gassedCtx)
	require.NoError(t, err)
	require.False(t, enabled)
	require.Zero(t, gassedCtx.GasMeter().GasConsumed(), "activation marker read must be gas-free")

	// Raw StateEntries cannot smuggle 0x92 around typed genesis.
	gs := types.DefaultGenesis()
	gs.StateEntries = []*types.GenesisStateEntry{{Key: types.CanonicalBridgeHardeningEnabledKey, Value: []byte{1}}}
	require.ErrorContains(t, gs.Validate(), "forbidden or malformed key")
	require.ErrorContains(t, f.k.InitGenesis(f.ctx, gs), "forbidden or malformed key")

	// Idempotent enable writes only {1} and does not leak into exported StateEntries.
	require.NoError(t, f.k.EnableCanonicalBridgeHardening(f.ctx))
	require.NoError(t, f.k.EnableCanonicalBridgeHardening(f.ctx))
	enabled, err = f.k.CanonicalBridgeHardeningEnabled(f.ctx)
	require.NoError(t, err)
	require.True(t, enabled)

	exported := f.k.ExportGenesis(f.ctx)
	for _, entry := range exported.StateEntries {
		require.NotEqual(t, types.CanonicalBridgeHardeningEnabledKey, entry.Key)
	}

	// Malformed markers fault on Read, Enable, and ExportGenesis.
	for _, bad := range [][]byte{{0}, {2}, {1, 1}} {
		f.ctx.KVStore(f.key).Set(types.CanonicalBridgeHardeningEnabledKey, bad)
		_, err := f.k.CanonicalBridgeHardeningEnabled(f.ctx)
		require.ErrorIs(t, err, activation.ErrMarkerFault)
		require.ErrorIs(t, f.k.EnableCanonicalBridgeHardening(f.ctx), activation.ErrMarkerFault)
		require.Panics(t, func() { f.k.ExportGenesis(f.ctx) })
	}
}

func TestCanonicalBridgeHardening_ZK2_SubmitterCanonicalBech32(t *testing.T) {
	lower := testSubmitter("zk2-submitter-acct")
	upper := strings.ToUpper(lower)
	require.NotEqual(t, lower, upper)

	const adapterID = "zk2-adapter-v1"
	buildMsg := func(submitter, sourceID string) *types.MsgSubmitExternalAttestation {
		link := sourcedLink(adapterID, sourceID, 10)
		return &types.MsgSubmitExternalAttestation{
			AdapterId:   adapterID,
			WorkClassId: "witness",
			Submitter:   submitter,
			BondUzrn:    "222000",
			Link:        link,
		}
	}

	// Marker OFF preserves legacy acceptance of uppercase Bech32.
	kOff, ctxOff := setupSubstrateBridgeKeeperWithBank(t)
	writeActiveAdapter(t, kOff, ctxOff, adapterID)
	msOff := keeper.NewMsgServerImpl(kOff)
	respOff, err := msOff.SubmitExternalAttestation(ctxOff, buildMsg(upper, "src-off-upper"))
	require.NoError(t, err)
	require.NotEmpty(t, respOff.AttestationId)

	// Marker ON rejects uppercase Bech32 before any state write (including dedupe self-arming).
	kOn, ctxOn := newUnarmedKeeper(t)
	writeActiveAdapter(t, kOn, ctxOn, adapterID)
	require.NoError(t, kOn.EnableCanonicalBridgeHardening(ctxOn))
	msOn := keeper.NewMsgServerImpl(kOn)

	_, err = msOn.SubmitExternalAttestation(ctxOn, buildMsg(upper, "src-on-upper"))
	require.ErrorIs(t, err, types.ErrNonCanonicalAddress)
	require.False(t, kOn.IsDedupeArmed(ctxOn), "rejected uppercase submitter must not arm dedupe or mutate state")
	_, held := kOn.GetSourceRef(ctxOn, adapterID, "src-on-upper")
	require.False(t, held)

	// Marker ON accepts canonical lowercase Bech32.
	respOn, err := msOn.SubmitExternalAttestation(ctxOn, buildMsg(lower, "src-on-lower"))
	require.NoError(t, err)
	require.NotEmpty(t, respOn.AttestationId)

	// Malformed marker faults before any write.
	f := newQualificationSemanticsFixture(t)
	f.initGenesis(t, f.am.DefaultGenesis(f.cdc))
	f.ctx.KVStore(f.key).Set(types.CanonicalBridgeHardeningEnabledKey, []byte{2})
	_, err = keeper.NewMsgServerImpl(f.k).SubmitExternalAttestation(f.ctx, buildMsg(lower, "src-fault"))
	require.ErrorIs(t, err, activation.ErrMarkerFault)
}

func TestCanonicalBridgeHardening_ZK2_ExternalCiteSelfDetection(t *testing.T) {
	lower := testSubmitter("zk2-self-citer-id")
	upper := strings.ToUpper(lower)
	other := testSubmitter("zk2-other-author")

	run := func(enableHardening bool, factSubmitter, attSubmitter string) []sdk.Event {
		kk := &stubKarmaKnowledgeKeeper{facts: map[string]*knowledgetypes.Fact{
			"fact-1": {Id: "fact-1", Submitter: factSubmitter, Domain: "physics"},
		}}
		k, ctx := setupKarmaExternalKeeper(t, kk)
		writeActiveAdapter(t, k, ctx, "wiki-v1")
		if enableHardening {
			require.NoError(t, k.EnableCanonicalBridgeHardening(ctx))
		}
		require.NoError(t, k.WriteAttestation(ctx, &types.ExternalAttestation{
			AttestationId: "att-1",
			AdapterId:     "wiki-v1",
			Submitter:     attSubmitter,
			BondUzrn:      "1000000",
			Status:        types.AttestationStatus_ATTESTATION_STATUS_READY,
			Link:          &types.SubstrateLink{CitedFacts: []*types.FactCitation{{FactId: "fact-1"}}},
		}))
		require.NoError(t, k.SettleAttestation(ctx, "att-1"))
		return karmaEdgeEvents(ctx)
	}

	// Marker OFF: legacy string comparison misses uppercase self-citation.
	edgesOff := run(false, lower, upper)
	require.Len(t, edgesOff, 1)
	require.False(t, hasAttr(edgesOff[0], types.AttrKarmaSelf), "marker OFF keeps legacy equality")

	// Marker ON: canonical decoded-byte comparison catches uppercase self-citation.
	edgesOn := run(true, lower, upper)
	require.Len(t, edgesOn, 1)
	require.Equal(t, "true", attrValue(t, edgesOn[0], types.AttrKarmaSelf), "marker ON must tag uppercase self-cite with self=true")

	// Marker ON: distinct accounts remain untagged.
	edgesDistinct := run(true, other, lower)
	require.Len(t, edgesDistinct, 1)
	require.False(t, hasAttr(edgesDistinct[0], types.AttrKarmaSelf))

	// Malformed marker: SettleAttestation returns ErrMarkerFault without settling.
	f := newQualificationSemanticsFixture(t)
	f.initGenesis(t, f.am.DefaultGenesis(f.cdc))
	f.ctx.KVStore(f.key).Set(types.CanonicalBridgeHardeningEnabledKey, []byte{2})
	require.ErrorIs(t, f.k.SettleAttestation(f.ctx, "att-any"), activation.ErrMarkerFault)
}

func TestCanonicalBridgeHardening_ZK2_LineageSelfCitationCap(t *testing.T) {
	lower := testSubmitter("zk2-lineage-acct")
	upper := strings.ToUpper(lower)

	setupPair := func(enableHardening bool) (keeper.Keeper, sdk.Context) {
		k, ctx := setupSubstrateBridgeKeeper(t)
		require.NoError(t, k.WriteAttestation(ctx, &types.ExternalAttestation{
			AttestationId:    "att-up",
			Submitter:        lower,
			SubmittedAtBlock: 10,
			Status:           types.AttestationStatus_ATTESTATION_STATUS_SETTLED,
		}))
		require.NoError(t, k.WriteAttestation(ctx, &types.ExternalAttestation{
			AttestationId:    "att-down",
			Submitter:        upper,
			SubmittedAtBlock: 20,
			Status:           types.AttestationStatus_ATTESTATION_STATUS_SETTLED,
		}))
		if enableHardening {
			require.NoError(t, k.EnableCanonicalBridgeHardening(ctx))
		}
		return k, ctx
	}

	edgeAboveCap := func() *types.LineageEdge {
		return &types.LineageEdge{
			UpstreamAttestationId:   "att-up",
			DownstreamAttestationId: "att-down",
			CitationType:            types.CitationType_CITATION_TYPE_EXTENDS,
			ContributionShareBps:    9000, // default SelfCitationCapBps = 5000
		}
	}

	// Marker OFF preserves legacy string comparison.
	kOff, ctxOff := setupPair(false)
	require.NoError(t, kOff.CreateLineageEdge(ctxOff, edgeAboveCap()))

	// Marker ON enforces SelfCitationCapBps across Bech32 case aliases.
	kOn, ctxOn := setupPair(true)
	require.ErrorIs(t, kOn.CreateLineageEdge(ctxOn, edgeAboveCap()), types.ErrSelfCitationCapExceeded)

	edgeAtCap := edgeAboveCap()
	edgeAtCap.ContributionShareBps = 5000
	require.NoError(t, kOn.CreateLineageEdge(ctxOn, edgeAtCap))

	// Malformed marker faults before writing any lineage edge.
	f := newQualificationSemanticsFixture(t)
	f.initGenesis(t, f.am.DefaultGenesis(f.cdc))
	f.ctx.KVStore(f.key).Set(types.CanonicalBridgeHardeningEnabledKey, []byte{2})
	require.ErrorIs(t, f.k.CreateLineageEdge(f.ctx, edgeAtCap), activation.ErrMarkerFault)
}

func TestCanonicalBridgeHardening_ZK6_ParamsStrictValidation(t *testing.T) {
	// Marker OFF preserves legacy Params.Validate.
	kOff, ctxOff := setupSubstrateBridgeKeeper(t)
	legacyLoose := types.DefaultParams()
	legacyLoose.AttestationMinBondUzrn = "not-a-number"
	legacyLoose.MaxPendingClaimsPerAttestation = 500_000
	legacyLoose.MaxPendingWindowBlocks = 0
	legacyLoose.WitnessRewardChallengeWindowBlocks = math.MaxUint64 - 5
	require.NoError(t, kOff.SetParams(ctxOff, legacyLoose))

	// Marker ON enforces ValidateStrict on SetParams.
	kOn, ctxOn := setupSubstrateBridgeKeeper(t)
	require.NoError(t, kOn.EnableCanonicalBridgeHardening(ctxOn))

	// DefaultParams and WitnessRewardChallengeWindowBlocks=0 (defensive default) are valid.
	validZeroWitness := types.DefaultParams()
	validZeroWitness.WitnessRewardChallengeWindowBlocks = 0
	require.NoError(t, kOn.SetParams(ctxOn, types.DefaultParams()))
	require.NoError(t, kOn.SetParams(ctxOn, validZeroWitness))

	badCases := []struct {
		name   string
		mutate func(*types.Params)
	}{
		{"non-numeric min bond", func(p *types.Params) { p.AttestationMinBondUzrn = "not-a-number" }},
		{"empty min bond", func(p *types.Params) { p.AttestationMinBondUzrn = "" }},
		{"negative min bond", func(p *types.Params) { p.AttestationMinBondUzrn = "-100" }},
		{"leading-zero min bond", func(p *types.Params) { p.AttestationMinBondUzrn = "007" }},
		{"plus-prefixed min bond", func(p *types.Params) { p.AttestationMinBondUzrn = "+100" }},
		{"non-numeric per-claim bond", func(p *types.Params) { p.PerPendingClaimBondUzrn = "bad" }},
		{"negative min propagation", func(p *types.Params) { p.MinPropagationUzrn = "-1" }},
		{"pending claims above uint32 ratio ceiling", func(p *types.Params) { p.MaxPendingClaimsPerAttestation = types.MaxSafePendingClaimsPerAttestation + 1 }},
		{"zero pending window", func(p *types.Params) { p.MaxPendingWindowBlocks = 0 }},
		{"overflowing pending window", func(p *types.Params) { p.MaxPendingWindowBlocks = types.MaxSafeWindowBlocks + 1 }},
		{"overflowing witness window", func(p *types.Params) { p.WitnessRewardChallengeWindowBlocks = math.MaxUint64 - 5 }},
	}

	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			p := types.DefaultParams()
			tc.mutate(p)
			require.Error(t, kOn.SetParams(ctxOn, p))
		})
	}

	// Malformed marker faults before modifying params.
	f := newQualificationSemanticsFixture(t)
	f.initGenesis(t, f.am.DefaultGenesis(f.cdc))
	f.ctx.KVStore(f.key).Set(types.CanonicalBridgeHardeningEnabledKey, []byte{2})
	require.ErrorIs(t, f.k.SetParams(f.ctx, types.DefaultParams()), activation.ErrMarkerFault)
}

func TestCanonicalBridgeHardening_ZK6_HeightUnderflowAndWitnessDeadlineSaturation(t *testing.T) {
	t.Run("BeginBlocker timeout guards SubmittedAtBlock > currentHeight", func(t *testing.T) {
		runTimeout := func(enableHardening bool) (types.AttestationStatus, *stubBankKeeper) {
			k, ctx, bk, _ := setupSubstrateBridgeKeeperFull(t)
			if enableHardening {
				require.NoError(t, k.EnableCanonicalBridgeHardening(ctx))
			}
			require.NoError(t, k.WriteAttestation(ctx, &types.ExternalAttestation{
				AttestationId:    "att-future",
				AdapterId:        "adapter-1",
				Submitter:        testSubmitter("future-sub"),
				BondUzrn:         "222000",
				Status:           types.AttestationStatus_ATTESTATION_STATUS_AWAITING_RESOLUTION,
				SubmittedAtBlock: 500,
				Link:             &types.SubstrateLink{PendingClaims: []*types.PendingClaim{{}}},
			}))
			require.NoError(t, k.BeginBlocker(ctx.WithBlockHeight(100)))
			att, found := k.GetAttestation(ctx, "att-future")
			require.True(t, found)
			return att.Status, bk
		}

		// Marker OFF: uint64(100) - 500 wraps and falsely rejects + burns bond.
		statusOff, bkOff := runTimeout(false)
		require.Equal(t, types.AttestationStatus_ATTESTATION_STATUS_REJECTED, statusOff)
		require.Equal(t, "222000", bkOff.burned.String())

		// Marker ON: guarded against underflow; attestation stays AWAITING_RESOLUTION.
		statusOn, bkOn := runTimeout(true)
		require.Equal(t, types.AttestationStatus_ATTESTATION_STATUS_AWAITING_RESOLUTION, statusOn)
		require.True(t, bkOn.burned.IsNil() || bkOn.burned.IsZero())
	})

	t.Run("witness escrow deadline saturates instead of wrapping on huge window", func(t *testing.T) {
		runEscrow := func(enableHardening bool) (uint64, *stubVestingKeeper) {
			k, ctx, _, vk := setupSubstrateBridgeKeeperFull(t)
			// Pre-existing oversized window stored before marker activation.
			p := types.DefaultParams()
			p.WitnessRewardChallengeWindowBlocks = math.MaxUint64 - 5
			require.NoError(t, k.SetParams(ctx, p))
			require.NoError(t, k.WriteAdapter(ctx, &types.AdapterRegistration{
				AdapterId:         "witness-wrap-v1",
				Status:            types.AdapterStatus_ADAPTER_STATUS_ACTIVE,
				WitnessRewardUzrn: "222000",
			}))
			require.NoError(t, k.WriteAttestation(ctx, &types.ExternalAttestation{
				AttestationId:    "att-wrap",
				AdapterId:        "witness-wrap-v1",
				Submitter:        testSubmitter("wrap-sub"),
				BondUzrn:         "222000",
				Status:           types.AttestationStatus_ATTESTATION_STATUS_READY,
				SubmittedAtBlock: 100,
				Link:             sourcedLink("witness-wrap-v1", "src-wrap", 100),
			}))
			k.SetSourceRef(ctx, "witness-wrap-v1", "src-wrap", "att-wrap")

			if enableHardening {
				require.NoError(t, k.EnableCanonicalBridgeHardening(ctx))
			}

			blockCtx := ctx.WithBlockHeight(100)
			require.NoError(t, k.BeginBlocker(blockCtx))

			pr, found := k.GetWitnessPendingReward(blockCtx, "att-wrap")
			if !found {
				return 0, vk
			}
			return pr.Deadline, vk
		}

		// Marker OFF: 100 + (MaxUint64 - 5) wraps to 94 <= 100 and mints immediately in same block.
		deadlineOff, vkOff := runEscrow(false)
		require.Zero(t, deadlineOff, "wrapped escrow was swept immediately on same block")
		require.Equal(t, "222000", vkOff.minted[types.AuditBountyPoolModuleName].String())

		// Marker ON: deadline saturates to MaxUint64 and does not mint early.
		deadlineOn, vkOn := runEscrow(true)
		require.Equal(t, uint64(math.MaxUint64), deadlineOn)
		require.Empty(t, vkOn.minted)
	})

	t.Run("suspended witness deferral saturates deadline under marker ON", func(t *testing.T) {
		k, ctx, _, vk := setupSubstrateBridgeKeeperFull(t)
		p := types.DefaultParams()
		p.WitnessRewardChallengeWindowBlocks = math.MaxUint64 - 5
		require.NoError(t, k.SetParams(ctx, p))
		require.NoError(t, k.WriteAdapter(ctx, &types.AdapterRegistration{
			AdapterId:         "witness-susp-v1",
			Status:            types.AdapterStatus_ADAPTER_STATUS_SUSPENDED,
			WitnessRewardUzrn: "222000",
		}))
		k.SetWitnessPendingReward(ctx, keeper.WitnessPendingReward{
			AttestationId: "att-susp",
			AdapterId:     "witness-susp-v1",
			Recipient:     testSubmitter("susp-sub"),
			Amount:        "222000",
			Deadline:      100,
		})
		require.NoError(t, k.EnableCanonicalBridgeHardening(ctx))

		require.NoError(t, k.BeginBlocker(ctx.WithBlockHeight(100)))
		pr, found := k.GetWitnessPendingReward(ctx, "att-susp")
		require.True(t, found)
		require.Equal(t, uint64(math.MaxUint64), pr.Deadline)
		require.Empty(t, vk.minted)
	})

	t.Run("BeginBlocker propagates malformed marker fault", func(t *testing.T) {
		f := newQualificationSemanticsFixture(t)
		f.initGenesis(t, f.am.DefaultGenesis(f.cdc))
		f.ctx.KVStore(f.key).Set(types.CanonicalBridgeHardeningEnabledKey, []byte{2})
		require.ErrorIs(t, f.k.BeginBlocker(f.ctx), activation.ErrMarkerFault)
	})
}

func TestCanonicalBridgeHardening_RatioMathOverflowFree(t *testing.T) {
	// 500,000 * 10,000 = 5,000,000,000 > math.MaxUint32 (4,294,967,295).
	// Under uint32 wraparound, verifiedRatioBps wraps to ~1,175 bps instead of
	// ~8,333 bps; if MinVerifiedRatioForSettleBps is 5,000 bps, legacy uint32
	// wrongly rejects an 83.3% verified attestation while hardened uint64 math
	// settles it cleanly as PARTIAL.
	runRatio := func(enableHardening bool) types.AttestationStatus {
		k, ctx, _, _ := setupSubstrateBridgeKeeperFull(t)
		p := types.DefaultParams()
		p.MinVerifiedRatioForSettleBps = 5000
		require.NoError(t, k.SetParams(ctx, p))
		writeActiveAdapter(t, k, ctx, "ratio-v1")
		if enableHardening {
			require.NoError(t, k.EnableCanonicalBridgeHardening(ctx))
		}
		// 600,000 total claims, 500,000 verified (83.33%), 100,000 rejected (16.67% < 50% threshold).
		pending := make([]*types.PendingClaim, 600_000)
		require.NoError(t, k.WriteAttestation(ctx, &types.ExternalAttestation{
			AttestationId: "att-ratio",
			AdapterId:     "ratio-v1",
			Submitter:     testSubmitter("ratio-sub"),
			BondUzrn:      "222000",
			Status:        types.AttestationStatus_ATTESTATION_STATUS_READY,
			VerifiedCount: 500_000,
			RejectedCount: 100_000,
			Link:          &types.SubstrateLink{PendingClaims: pending},
		}))
		require.NoError(t, k.SettleAttestation(ctx, "att-ratio"))
		att, found := k.GetAttestation(ctx, "att-ratio")
		require.True(t, found)
		return att.Status
	}

	require.Equal(t, types.AttestationStatus_ATTESTATION_STATUS_REJECTED, runRatio(false))
	require.Equal(t, types.AttestationStatus_ATTESTATION_STATUS_PARTIAL, runRatio(true))
}
