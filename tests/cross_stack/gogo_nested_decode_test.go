package cross_stack_test

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	txtypes "github.com/cosmos/cosmos-sdk/types/tx"
	govv1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1"
	gogoproto "github.com/cosmos/gogoproto/proto"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protowire"
	protov2 "google.golang.org/protobuf/proto"

	zeronecreed "github.com/zerone-chain/zerone/x/creed/types"
	zeroneemergency "github.com/zerone-chain/zerone/x/emergency/types"
	zeronegov "github.com/zerone-chain/zerone/x/gov/types"
	zeronehome "github.com/zerone-chain/zerone/x/home/types"
	knowledgekeeper "github.com/zerone-chain/zerone/x/knowledge/keeper"
	zeroneknowledge "github.com/zerone-chain/zerone/x/knowledge/types"
	zeronelp "github.com/zerone-chain/zerone/x/liquiditypool/types"
	zeronestaking "github.com/zerone-chain/zerone/x/staking/types"
	substratebridgetypes "github.com/zerone-chain/zerone/x/substrate_bridge/types"
	zeronevesting "github.com/zerone-chain/zerone/x/vesting_rewards/types"
)

// allNestedMsgFullNames is the complete set of protobuf full-names for every
// message that appears as a NESTED CONCRETE (non-Any, non-enum) field of a
// service Msg across every module. cosmos-sdk v0.50's tx decoder resolves each
// such field's type via gogoproto.MessageType (codec/unknownproto/
// unknown_fields.go), i.e. the *gogo* registry. protoc-gen-go types are absent
// from that registry unless a per-module gogo_register.go explicitly bridges
// them, so a tx carrying a Msg with any of these nested fields would otherwise
// fail to decode with "failed to retrieve the message of type ...".
//
// This list mirrors, one-for-one, the registrations in every
// x/*/types/gogo_register.go (explicit-map modules) plus the messages covered
// by substrate_bridge's package-wide bridge. Keep it in sync when a new nested
// message is added to any Msg.
var allNestedMsgFullNames = []string{
	// tokens (original reference fix)
	"zerone.tokens.v1.TokenFeatures",
	// liquiditypool
	"zerone.liquiditypool.v1.Params",
	// claiming_pot
	"zerone.claiming_pot.v1.Params",
	"zerone.claiming_pot.v1.EligibilityCriteria",
	"zerone.claiming_pot.v1.VestingSchedule",
	// substrate_bridge (module that first surfaced the bug)
	"zerone.substrate_bridge.v1.AdapterRegistration",
	"zerone.substrate_bridge.v1.SubstrateLink",
	// alignment
	"zerone.alignment.v1.Params",
	// auth
	"zerone.auth.v1.Params",
	// capture_challenge
	"zerone.capture_challenge.v1.Params",
	// capture_defense
	"zerone.capture_defense.v1.Params",
	// counterexamples
	"zerone.counterexamples.v1.Params",
	// creed
	"zerone.creed.v1.Params",
	"zerone.creed.v1.PinnedCreed",
	"zerone.creed.v1.CreedCouncilMember",
	"zerone.creed.v1.CommitmentEntry",
	// emergency
	"zerone.emergency.v1.Params",
	// gov
	"zerone.gov.v1.Params",
	"zerone.gov.v1.ParamChange",
	"zerone.gov.v1.ResearchFundVoters",
	"zerone.gov.v1.CategoryConfig",
	// home
	"zerone.home.v1.Params",
	"zerone.home.v1.HomeGuardian",
	"zerone.home.v1.DeadmanConfig",
	// ibcratelimit
	"zerone.ibcratelimit.v1.Params",
	// knowledge
	"zerone.knowledge.v1.Params",
	"zerone.knowledge.v1.Params.MethodologyNormalizationBpsEntry",
	"zerone.knowledge.v1.TokenizerSpec",
	"zerone.knowledge.v1.TraceSchema",
	"zerone.knowledge.v1.ClaimStructure",
	"zerone.knowledge.v1.ClaimRelation",
	"zerone.knowledge.v1.CorpusSelector",
	"zerone.knowledge.v1.DemandReport",
	"zerone.knowledge.v1.ReviewAttestation",
	// ontology
	"zerone.ontology.v1.Params",
	"zerone.ontology.v1.LogicZoneProperties",
	// qualification
	"zerone.qualification.v1.Params",
	// staking
	"zerone.staking.v1.Params",
	"zerone.staking.v1.TierConfig",
	// vesting_rewards (+ its transitive common types)
	"zerone.vesting_rewards.v1.Params",
	"zerone.vesting_rewards.v1.CategoryRewardConfig",
	"zerone.common.v1.RevenueSplit",
	"zerone.common.v1.ProtocolSubSplit",
}

// TestAllNestedMsgTypesGogoResolvable asserts that every nested concrete
// message carried by a service Msg across ALL modules is resolvable through the
// gogo registry — the exact lookup the tx decoder performs. A nil result here
// is precisely the condition that produced "failed to retrieve the message of
// type" at decode time.
func TestAllNestedMsgTypesGogoResolvable(t *testing.T) {
	for _, name := range allNestedMsgFullNames {
		require.NotNilf(t, gogoproto.MessageType(name),
			"nested message %q is not registered in the gogo registry; a tx "+
				"carrying a Msg with this field would fail to decode with "+
				"\"failed to retrieve the message of type %s\"", name, name)
	}
}

// TestNestedMsgTxRoundTripDecode drives the SAME production path that failed:
// it builds real txs carrying Msgs whose bodies embed a nested concrete
// message, encodes them with the app's TxConfig, then decodes them with the
// app's TxDecoder (which runs unknownproto.RejectUnknownFields). Before the
// gogo_register.go bridges existed, the decode returned "failed to retrieve the
// message of type ...". It must now succeed.
func TestNestedMsgTxRoundTripDecode(t *testing.T) {
	h := NewTestHarness(t)
	txConfig := h.App.TxConfig()
	authority := "zerone1updateparamsauthority00000000001"

	cases := []struct {
		name string
		msg  gogoproto.Message
	}{
		{
			// substrate_bridge: the module that first surfaced the bug.
			// MsgRegisterAdapter embeds AdapterRegistration, which itself
			// embeds AxisBounds and SlashGradient — exercising the transitive
			// nested closure.
			name: "substrate_bridge/MsgRegisterAdapter",
			msg: &substratebridgetypes.MsgRegisterAdapter{
				Authority: authority,
				Adapter: &substratebridgetypes.AdapterRegistration{
					AdapterId:     "wikipedia-en-v1",
					SourceType:    "wikipedia",
					Version:       "1.0.0",
					AxisBounds:    &substratebridgetypes.AxisBounds{},
					SlashGradient: &substratebridgetypes.SlashGradient{},
				},
			},
		},
		{
			// gov MsgUpdateParams: representative of the nested-Params carrier
			// pattern shared by every module's MsgUpdateParams.
			name: "gov/MsgUpdateParams",
			msg: &zeronegov.MsgUpdateParams{
				Authority: authority,
				Params:    &zeronegov.Params{},
			},
		},
		// The remaining sampled modules named in the gov-params-decode drill.
		// Each MsgUpdateParams carries a nested concrete *Params that lives in
		// the protoc-gen-go registry only; before the per-module
		// gogo_register.go bridges, the tx decoder's
		// unknownproto.RejectUnknownFields walk over these bodies failed with
		// "failed to retrieve the message of type ...".
		{
			name: "staking/MsgUpdateParams",
			msg: &zeronestaking.MsgUpdateParams{
				Authority: authority,
				Params:    &zeronestaking.Params{},
			},
		},
		{
			name: "home/MsgUpdateParams",
			msg: &zeronehome.MsgUpdateParams{
				Authority: authority,
				Params:    &zeronehome.Params{},
			},
		},
		{
			name: "creed/MsgUpdateParams",
			msg: &zeronecreed.MsgUpdateParams{
				Authority: authority,
				Params:    &zeronecreed.Params{},
			},
		},
		{
			name: "vesting_rewards/MsgUpdateParams",
			msg: &zeronevesting.MsgUpdateParams{
				Authority: authority,
				Params:    &zeronevesting.Params{},
			},
		},
		{
			name: "emergency/MsgUpdateParams",
			msg: &zeroneemergency.MsgUpdateParams{
				Authority: authority,
				Params:    &zeroneemergency.Params{},
			},
		},
		{
			// liquiditypool: Params with the new repeated string field 7
			// (billing_quote_denoms) POPULATED — this is the exact tx gov must
			// broadcast to enable the ZRN oracle after the hardening upgrade,
			// and the first-ever wire appearance of field 7 through
			// RejectUnknownFields. Empty-Params cases would not encode field 7.
			name: "liquiditypool/MsgUpdateParams(populated field 7)",
			msg: &zeronelp.MsgUpdateParams{
				Authority: authority,
				Params: &zeronelp.Params{
					DefaultSwapFeeBps:   3000,
					MinInitialLiquidity: "10000000000",
					TwapWindowBlocks:    1000,
					ProtocolFeeBps:      450_000,
					MinReserve:          "1",
					BillingQuoteDenoms:  []string{"uusdc", "ibc/ABCDEF0123456789"},
				},
			},
		},
	}

	defaultKnowledgeParams := zeroneknowledge.DefaultParams()
	defaultKnowledgeParamsForGov := zeroneknowledge.DefaultParams()
	cases = append(cases, struct {
		name string
		msg  gogoproto.Message
	}{
		// knowledge: Params with DefaultParams() populates the map<string, uint64>
		// methodology_normalization_bps (field 140), whose wire encoding is a
		// repeated nested synthetic message Params.MethodologyNormalizationBpsEntry.
		name: "knowledge/MsgUpdateParams(default non-empty methodology map)",
		msg: &zeroneknowledge.MsgUpdateParams{
			Authority: authority,
			Params:    &defaultKnowledgeParams,
		},
	})

	// Also wrap knowledge.MsgUpdateParams inside a real SDK gov v1
	// MsgSubmitProposal — the actual on-chain governance path that previously
	// failed at CheckTx unless methodology_normalization_bps was emptied.
	govProposal, err := govv1.NewMsgSubmitProposal(
		[]sdk.Msg{&zeroneknowledge.MsgUpdateParams{
			Authority: h.KnowledgeKeeper.GetAuthority(),
			Params:    &defaultKnowledgeParamsForGov,
		}},
		sdk.NewCoins(),
		authority,
		"",
		"Update knowledge params keeping methodology normalization map",
		"Exercises SDK gov v1 proposal decode over non-empty map<string, uint64>.",
		false,
	)
	require.NoError(t, err)
	cases = append(cases, struct {
		name string
		msg  gogoproto.Message
	}{
		name: "gov_v1/MsgSubmitProposal(knowledge/MsgUpdateParams with default map)",
		msg:  govProposal,
	})

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			builder := txConfig.NewTxBuilder()
			require.NoError(t, builder.SetMsgs(tc.msg))

			bz, err := txConfig.TxEncoder()(builder.GetTx())
			require.NoError(t, err, "encode should succeed")

			_, err = txConfig.TxDecoder()(bz)
			if err != nil {
				require.NotContains(t, err.Error(), "failed to retrieve the message of type",
					"decode hit the unregistered-nested-message path for %s", tc.name)
			}
			require.NoError(t, err, "decode of %s must succeed", tc.name)
		})
	}
}

// TestKnowledgeMsgUpdateParamsGovDecodeAndExecute verifies the complete path
// for updating an x/knowledge parameter through an SDK gov v1 proposal while
// preserving the default non-empty methodology_normalization_bps map.
func TestKnowledgeMsgUpdateParamsGovDecodeAndExecute(t *testing.T) {
	h := NewTestHarness(t)
	txConfig := h.App.TxConfig()

	before, err := h.KnowledgeKeeper.GetParams(h.Ctx)
	require.NoError(t, err)
	require.NotEmpty(t, before.MethodologyNormalizationBps, "default params must carry non-empty methodology map")

	updated := protov2.Clone(before).(*zeroneknowledge.Params)
	updated.MinVerifiers = before.MinVerifiers + 1

	govAuthority := h.KnowledgeKeeper.GetAuthority()
	proposer := testAddr("gov_proposer_knowledge_params").String()
	proposalMsg, err := govv1.NewMsgSubmitProposal(
		[]sdk.Msg{&zeroneknowledge.MsgUpdateParams{
			Authority: govAuthority,
			Params:    updated,
		}},
		sdk.NewCoins(),
		proposer,
		"",
		"Raise min_verifiers while retaining methodology normalization",
		"End-to-end decode and execution check for non-empty methodology_normalization_bps.",
		false,
	)
	require.NoError(t, err)

	builder := txConfig.NewTxBuilder()
	require.NoError(t, builder.SetMsgs(proposalMsg))
	txBytes, err := txConfig.TxEncoder()(builder.GetTx())
	require.NoError(t, err)

	decodedTx, err := txConfig.TxDecoder()(txBytes)
	require.NoError(t, err, "gov proposal tx with non-empty methodology_normalization_bps must decode")

	msgs := decodedTx.GetMsgs()
	require.Len(t, msgs, 1)
	decodedProposal, ok := msgs[0].(*govv1.MsgSubmitProposal)
	require.True(t, ok)

	innerMsgs, err := decodedProposal.GetMsgs()
	require.NoError(t, err)
	require.Len(t, innerMsgs, 1)
	decodedUpdate, ok := innerMsgs[0].(*zeroneknowledge.MsgUpdateParams)
	require.True(t, ok)

	msgServer := knowledgekeeper.NewMsgServerImpl(h.KnowledgeKeeper)
	_, err = msgServer.UpdateParams(h.Ctx, decodedUpdate)
	require.NoError(t, err)

	after, err := h.KnowledgeKeeper.GetParams(h.Ctx)
	require.NoError(t, err)
	require.Equal(t, before.MinVerifiers+1, after.MinVerifiers)
	require.Equal(t, before.MethodologyNormalizationBps, after.MethodologyNormalizationBps,
		"methodology_normalization_bps map must survive governance UpdateParams intact")
}

// TestKnowledgeMsgUpdateParamsRejectsUnknownFieldInMapEntry ensures registering
// the synthetic map-entry descriptor keeps unknownproto.RejectUnknownFields
// fail-closed: an unknown tag injected inside a MethodologyNormalizationBpsEntry
// wire element must still be refused at decode time.
func TestKnowledgeMsgUpdateParamsRejectsUnknownFieldInMapEntry(t *testing.T) {
	h := NewTestHarness(t)
	txConfig := h.App.TxConfig()

	// Build a valid MethodologyNormalizationBpsEntry (tag 1 string key, tag 2 uint64 value)
	// with an extra unknown critical field (tag 3 varint 42).
	var badEntry []byte
	badEntry = protowire.AppendTag(badEntry, 1, protowire.BytesType)
	badEntry = protowire.AppendString(badEntry, "M-EMPIRICAL")
	badEntry = protowire.AppendTag(badEntry, 2, protowire.VarintType)
	badEntry = protowire.AppendVarint(badEntry, 1_000_000)
	badEntry = protowire.AppendTag(badEntry, 3, protowire.VarintType)
	badEntry = protowire.AppendVarint(badEntry, 42)

	// Embed the malformed map entry as field 140 of Params inside MsgUpdateParams.
	var paramsWire []byte
	paramsWire = protowire.AppendTag(paramsWire, 140, protowire.BytesType)
	paramsWire = protowire.AppendBytes(paramsWire, badEntry)

	var msgWire []byte
	msgWire = protowire.AppendTag(msgWire, 1, protowire.BytesType)
	msgWire = protowire.AppendString(msgWire, h.KnowledgeKeeper.GetAuthority())
	msgWire = protowire.AppendTag(msgWire, 2, protowire.BytesType)
	msgWire = protowire.AppendBytes(msgWire, paramsWire)

	// Encode a minimal valid TxRaw carrying this MsgUpdateParams.
	baseBuilder := txConfig.NewTxBuilder()
	require.NoError(t, baseBuilder.SetMsgs(&zeroneknowledge.MsgUpdateParams{
		Authority: h.KnowledgeKeeper.GetAuthority(),
		Params:    &zeroneknowledge.Params{},
	}))
	rawBytes, err := txConfig.TxEncoder()(baseBuilder.GetTx())
	require.NoError(t, err)

	var txRaw txtypes.TxRaw
	require.NoError(t, gogoproto.Unmarshal(rawBytes, &txRaw))
	var body txtypes.TxBody
	require.NoError(t, gogoproto.Unmarshal(txRaw.BodyBytes, &body))
	require.Len(t, body.Messages, 1)
	body.Messages[0].Value = msgWire
	txRaw.BodyBytes, err = gogoproto.Marshal(&body)
	require.NoError(t, err)
	tamperedBytes, err := gogoproto.Marshal(&txRaw)
	require.NoError(t, err)

	_, err = txConfig.TxDecoder()(tamperedBytes)
	require.Error(t, err, "unknown field inside MethodologyNormalizationBpsEntry must be rejected")
	require.Contains(t, err.Error(), "errUnknownField")
}
