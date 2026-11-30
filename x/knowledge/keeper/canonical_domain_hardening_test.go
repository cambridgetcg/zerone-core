package keeper_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	storetypes "cosmossdk.io/store/types"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/stretchr/testify/require"

	"github.com/zerone-chain/zerone/internal/activation"
	knowledgemodule "github.com/zerone-chain/zerone/x/knowledge"
	"github.com/zerone-chain/zerone/x/knowledge/keeper"
	"github.com/zerone-chain/zerone/x/knowledge/types"
)

const canonicalDomainHardeningGenesisField = "canonical_domain_hardening_enabled"

func TestCanonicalDomainHardening_KeyAndActivationContract(t *testing.T) {
	require.Equal(t, []byte{0x99}, types.CanonicalDomainHardeningEnabledKey)

	// Native DefaultGenesis selects the marker; typed JSON genesis round-trips
	// true, false, and absent (imports as off), and malformed markers panic on export.
	cdc := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
	on, off := true, false

	genesisJSON := func(t *testing.T, am knowledgemodule.AppModule, field *bool) json.RawMessage {
		t.Helper()
		var fields map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(am.DefaultGenesis(cdc), &fields))
		require.JSONEq(t, "true", string(fields[canonicalDomainHardeningGenesisField]))
		if field == nil {
			delete(fields, canonicalDomainHardeningGenesisField)
		} else {
			fields[canonicalDomainHardeningGenesisField] = json.RawMessage(strconv.FormatBool(*field))
		}
		raw, err := json.Marshal(fields)
		require.NoError(t, err)
		return raw
	}

	exportedFlag := func(t *testing.T, raw json.RawMessage) bool {
		t.Helper()
		var fields map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(raw, &fields))
		val, ok := fields[canonicalDomainHardeningGenesisField]
		if !ok {
			return false
		}
		var b bool
		require.NoError(t, json.Unmarshal(val, &b))
		return b
	}

	for _, tc := range []struct {
		name  string
		field *bool
		want  bool
	}{
		{"on", &on, true},
		{"off", &off, false},
		{"file without field", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newKnowledgeStoreFixture(t, "canonical-domain-genesis")
			am := knowledgemodule.NewAppModule(cdc, f.k)
			raw := genesisJSON(t, am, tc.field)
			require.NoError(t, am.ValidateGenesis(cdc, nil, raw))
			am.InitGenesis(f.ctx, cdc, raw)

			gassedCtx := f.ctx.WithGasMeter(storetypes.NewGasMeter(10_000))
			enabled, err := f.k.CanonicalDomainHardeningEnabled(gassedCtx)
			require.NoError(t, err)
			require.Equal(t, tc.want, enabled)
			require.Zero(t, gassedCtx.GasMeter().GasConsumed(), "activation marker read must be gas-free")
			if !tc.want {
				require.Nil(t, f.ctx.KVStore(f.key).Get(types.CanonicalDomainHardeningEnabledKey))
			}

			exported := am.ExportGenesis(f.ctx, cdc)
			require.Equal(t, tc.want, exportedFlag(t, exported))

			f2 := newKnowledgeStoreFixture(t, "canonical-domain-reimport")
			am2 := knowledgemodule.NewAppModule(cdc, f2.k)
			require.NoError(t, am2.ValidateGenesis(cdc, nil, exported))
			am2.InitGenesis(f2.ctx, cdc, exported)
			got, err := f2.k.CanonicalDomainHardeningEnabled(f2.ctx)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}

	// Malformed 0x99 panics on ExportGenesis rather than exporting as off.
	fBad := newKnowledgeStoreFixture(t, "canonical-domain-malformed-export")
	amBad := knowledgemodule.NewAppModule(cdc, fBad.k)
	amBad.InitGenesis(fBad.ctx, cdc, genesisJSON(t, amBad, &off))
	fBad.ctx.KVStore(fBad.key).Set(types.CanonicalDomainHardeningEnabledKey, []byte{2})
	require.Panics(t, func() { amBad.ExportGenesis(fBad.ctx, cdc) })

	// Idempotent enable on a fresh keeper.
	k, ctx := setupKnowledgeTest(t)
	require.NoError(t, k.EnableCanonicalDomainHardening(ctx))
	require.NoError(t, k.EnableCanonicalDomainHardening(ctx))
	enabled, err := k.CanonicalDomainHardeningEnabled(ctx)
	require.NoError(t, err)
	require.True(t, enabled)

	// Every default genesis domain conforms to the canonical grammar.
	for _, d := range types.DefaultDomains() {
		require.NoError(t, keeper.ValidateCanonicalDomainName(d.Name), "default domain %q must be canonical", d.Name)
	}
}

func TestCanonicalDomainHardening_ZK5_DelimiterFreeDomainNames(t *testing.T) {
	proposer := makeValidBech32Addr("zk5-proposer")

	// Marker OFF preserves legacy acceptance of delimiter-bearing domain names.
	kOff, ctxOff := setupKnowledgeTest(t)
	msOff := keeper.NewMsgServerImpl(kOff)
	_, err := msOff.ProposeDomain(ctxOff, &types.MsgProposeDomain{
		Proposer:    proposer,
		Name:        "physics:foo",
		Description: "Colon delimiter collision probe",
		Stratum:     "empirical",
	})
	require.NoError(t, err)
	// Confirm why ':' is hazardous in legacy content hash:
	// ("physics", "foo:bar") and ("physics:foo", "bar") hash identically.
	require.Equal(t,
		keeper.ComputeClaimContentHash("foo:bar", "physics"),
		keeper.ComputeClaimContentHash("bar", "physics:foo"),
	)

	// Marker ON blocks ':', '/', uppercase, whitespace, control, BiDi, empty, and >64-byte names.
	kOn, ctxOn := setupKnowledgeTest(t)
	require.NoError(t, kOn.EnableCanonicalDomainHardening(ctxOn))
	msOn := keeper.NewMsgServerImpl(kOn)

	invalidNames := []string{
		"",
		"physics:foo",
		"physics/sub",
		"Physics",
		"-leading",
		"_leading",
		"has space",
		"has\nnewline",
		"has\x00null",
		"bidi\u202eoverride",
		strings.Repeat("a", 65),
	}
	for _, bad := range invalidNames {
		t.Run("reject_"+bad, func(t *testing.T) {
			_, err := msOn.ProposeDomain(ctxOn, &types.MsgProposeDomain{
				Proposer:    proposer,
				Name:        bad,
				Description: "Invalid domain name",
				Stratum:     "empirical",
			})
			require.Error(t, err)
			_, found := kOn.GetDomain(ctxOn, bad)
			require.False(t, found, "rejected domain must not be written")
		})
	}

	validNames := []string{
		"astrobiology",
		"quantum_computing",
		"bio-chem-2",
		strings.Repeat("a", 64),
	}
	for _, good := range validNames {
		t.Run("accept_"+good, func(t *testing.T) {
			resp, err := msOn.ProposeDomain(ctxOn, &types.MsgProposeDomain{
				Proposer:    proposer,
				Name:        good,
				Description: "Canonical domain",
				Stratum:     "empirical",
			})
			require.NoError(t, err)
			require.Equal(t, good, resp.ProposalId)
		})
	}
}

func TestCanonicalDomainHardening_ZK2_ProposeAndEndorseCanonicalBech32(t *testing.T) {
	lower := makeValidBech32Addr("zk2-endorser-1")
	upper := strings.ToUpper(lower)
	require.NotEqual(t, lower, upper)
	endorser2 := makeValidBech32Addr("zk2-endorser-2")
	endorser3 := makeValidBech32Addr("zk2-endorser-3")
	require.NotEqual(t, lower, endorser2)
	require.NotEqual(t, endorser2, endorser3)

	// Marker OFF preserves legacy behavior (uppercase allowed; same key endorses twice).
	kOff, ctxOff := setupKnowledgeTest(t)
	msOff := keeper.NewMsgServerImpl(kOff)
	_, err := msOff.ProposeDomain(ctxOff, &types.MsgProposeDomain{
		Proposer:    upper,
		Name:        "legacy_case_domain",
		Description: "Legacy uppercase proposer",
	})
	require.NoError(t, err)
	_, err = msOff.EndorseDomainProposal(ctxOff, &types.MsgEndorseDomainProposal{
		Endorser:   lower,
		ProposalId: "legacy_case_domain",
	})
	require.NoError(t, err)
	_, err = msOff.EndorseDomainProposal(ctxOff, &types.MsgEndorseDomainProposal{
		Endorser:   upper,
		ProposalId: "legacy_case_domain",
	})
	require.NoError(t, err)
	dOff, found := kOff.GetDomain(ctxOff, "legacy_case_domain")
	require.True(t, found)
	require.Len(t, dOff.Endorsers, 2, "legacy path accepted lowercase and uppercase aliases of the same account")

	// Marker ON blocks uppercase proposer, uppercase endorser, and canonical-byte duplicates.
	kOn, ctxOn := setupKnowledgeTest(t)
	require.NoError(t, kOn.EnableCanonicalDomainHardening(ctxOn))
	msOn := keeper.NewMsgServerImpl(kOn)

	_, err = msOn.ProposeDomain(ctxOn, &types.MsgProposeDomain{
		Proposer:    upper,
		Name:        "hardened_domain",
		Description: "Should reject uppercase proposer",
	})
	require.ErrorContains(t, err, "canonical encoding")
	_, found = kOn.GetDomain(ctxOn, "hardened_domain")
	require.False(t, found)

	_, err = msOn.ProposeDomain(ctxOn, &types.MsgProposeDomain{
		Proposer:    "not-bech32",
		Name:        "hardened_domain",
		Description: "Should reject invalid proposer",
	})
	require.Error(t, err)

	_, err = msOn.ProposeDomain(ctxOn, &types.MsgProposeDomain{
		Proposer:    lower,
		Name:        "hardened_domain",
		Description: "Canonical proposer",
	})
	require.NoError(t, err)

	// Uppercase endorser rejected before writing.
	_, err = msOn.EndorseDomainProposal(ctxOn, &types.MsgEndorseDomainProposal{
		Endorser:   upper,
		ProposalId: "hardened_domain",
	})
	require.ErrorContains(t, err, "canonical encoding")

	// Pre-existing uppercase endorser stored before activation still deduplicates against canonical lowercase.
	require.NoError(t, kOn.SetDomain(ctxOn, &types.Domain{
		Name:      "preexisting_upper",
		Status:    types.DomainStatus_DOMAIN_STATUS_PROPOSED,
		Proposer:  lower,
		Endorsers: []string{upper},
	}))
	_, err = msOn.EndorseDomainProposal(ctxOn, &types.MsgEndorseDomainProposal{
		Endorser:   lower,
		ProposalId: "preexisting_upper",
	})
	require.ErrorContains(t, err, "already endorsed")

	// Three distinct canonical endorsers activate the domain cleanly.
	for _, endorser := range []string{lower, endorser2, endorser3} {
		_, err = msOn.EndorseDomainProposal(ctxOn, &types.MsgEndorseDomainProposal{
			Endorser:   endorser,
			ProposalId: "hardened_domain",
		})
		require.NoError(t, err)
	}
	dOn, found := kOn.GetDomain(ctxOn, "hardened_domain")
	require.True(t, found)
	require.Equal(t, types.DomainStatus_DOMAIN_STATUS_ACTIVE, dOn.Status)
	require.Len(t, dOn.Endorsers, 3)
}

func TestCanonicalDomainHardening_MalformedMarkerFaultsBeforeWrite(t *testing.T) {
	f := newKnowledgeStoreFixture(t, "canonical-domain-fault")
	proposer := makeValidBech32Addr("zk-fault-proposer")

	require.NoError(t, f.k.SetDomain(f.ctx, &types.Domain{
		Name:     "fault_target",
		Status:   types.DomainStatus_DOMAIN_STATUS_PROPOSED,
		Proposer: proposer,
	}))

	for _, bad := range [][]byte{{0}, {2}, {1, 1}} {
		f.ctx.KVStore(f.key).Set(types.CanonicalDomainHardeningEnabledKey, bad)

		_, err := f.k.CanonicalDomainHardeningEnabled(f.ctx)
		require.ErrorIs(t, err, activation.ErrMarkerFault)
		require.ErrorIs(t, f.k.EnableCanonicalDomainHardening(f.ctx), activation.ErrMarkerFault)

		_, err = f.server.ProposeDomain(f.ctx, &types.MsgProposeDomain{
			Proposer:    proposer,
			Name:        "fault_new_domain",
			Description: "Must fault",
		})
		require.ErrorIs(t, err, activation.ErrMarkerFault)
		_, found := f.k.GetDomain(f.ctx, "fault_new_domain")
		require.False(t, found)

		_, err = f.server.EndorseDomainProposal(f.ctx, &types.MsgEndorseDomainProposal{
			Endorser:   proposer,
			ProposalId: "fault_target",
		})
		require.ErrorIs(t, err, activation.ErrMarkerFault)
		d, found := f.k.GetDomain(f.ctx, "fault_target")
		require.True(t, found)
		require.Empty(t, d.Endorsers)
	}
}

func TestCanonicalDomainHardening_ZK3_ContradictionNoCitedKarmaOrEnergy(t *testing.T) {
	author := makeValidBech32Addr("zk3-target-author")
	challenger := makeValidBech32Addr("zk3-contradictor")
	supporter := makeValidBech32Addr("zk3-supporter")

	runRelation := func(enableHardening bool, relType types.RelationType, submitter string) (uint64, int) {
		k, ctx := setupKnowledgeTest(t)
		if enableHardening {
			require.NoError(t, k.EnableCanonicalDomainHardening(ctx))
		}
		require.NoError(t, k.SetFact(ctx, &types.Fact{
			Id:        "fact-target",
			Content:   "Standing target fact",
			Domain:    "physics",
			Submitter: author,
			Status:    types.FactStatus_FACT_STATUS_ACTIVE,
			Energy:    500_000,
		}))
		claim := &types.Claim{
			Id:          "claim-rel",
			FactContent: "Relation claim against target",
			Domain:      "physics",
			Submitter:   submitter,
			Stake:       "1000000",
			Status:      types.ClaimStatus_CLAIM_STATUS_IN_VERIFICATION,
			Relations: []*types.ClaimRelation{{
				TargetFactId: "fact-target",
				Relation:     relType,
			}},
		}
		require.NoError(t, k.SetClaim(ctx, claim))
		round := makeRoundInPhase("round-rel", claim.Id, types.VerificationPhase_VERIFICATION_PHASE_AGGREGATION, 80)
		require.NoError(t, k.SetVerificationRound(ctx, round))
		require.NoError(t, k.CompleteRound(ctx, round, &keeper.VerificationResult{
			Verdict:    types.Verdict_VERDICT_ACCEPT,
			Confidence: 850_000,
		}))
		return k.GetNewCitationsThisEpoch(ctx, "fact-target"), len(karmaEdgesOfKind(ctx.EventManager().Events(), "cited"))
	}

	// Marker OFF preserves legacy behavior (CONTRADICTS credits citation energy + "cited" edge).
	citesOff, edgesOff := runRelation(false, types.RelationType_RELATION_TYPE_CONTRADICTS, challenger)
	require.Equal(t, uint64(1), citesOff)
	require.Equal(t, 1, edgesOff)

	// Marker ON blocks CONTRADICTS from crediting citation energy or emitting "cited" recognition.
	citesOn, edgesOn := runRelation(true, types.RelationType_RELATION_TYPE_CONTRADICTS, challenger)
	require.Equal(t, uint64(0), citesOn, "CONTRADICTS must not credit NewCitationsThisEpoch")
	require.Equal(t, 0, edgesOn, "CONTRADICTS must not emit positive cited recognition")

	// Marker ON preserves supportive SUPPORTS citation energy and "cited" recognition.
	citesSup, edgesSup := runRelation(true, types.RelationType_RELATION_TYPE_SUPPORTS, supporter)
	require.Equal(t, uint64(1), citesSup)
	require.Equal(t, 1, edgesSup)

	// Malformed 0x99 faults CompleteRound before any writes.
	f := newKnowledgeStoreFixture(t, "zk3-malformed")
	f.ctx.KVStore(f.key).Set(types.CanonicalDomainHardeningEnabledKey, []byte{2})
	round := makeRoundInPhase("round-fault", "claim-missing", types.VerificationPhase_VERIFICATION_PHASE_AGGREGATION, 80)
	require.ErrorIs(t, f.k.CompleteRound(f.ctx, round, &keeper.VerificationResult{Verdict: types.Verdict_VERDICT_ACCEPT}), activation.ErrMarkerFault)
}
