package types

import (
	"encoding/binary"
)

const (
	ModuleName = "substrate_bridge"
	StoreKey   = ModuleName

	AuditBountyPoolModuleName = "useful_work_audit_bounty_pool"
)

var (
	LineageEdgePrefix                = []byte{0x80}
	LineageByUpstreamPrefix          = []byte{0x81}
	LineageByDownstreamPrefix        = []byte{0x82}
	LineageRoyaltyAccumulatorPrefix  = []byte{0x83}
	AdapterRegistrationPrefix        = []byte{0x84}
	ExternalAttestationPrefix        = []byte{0x85}
	AttestationByStatusPrefix        = []byte{0x86}
	PendingFactIndexPrefix           = []byte{0x87}
	AttestationPendingClaimsPrefix   = []byte{0x88}
	AdapterByStatusPrefix            = []byte{0x89}

	ParamsKey               = []byte{0x8A}
	AttestationIDCounterKey = []byte{0x8B}

	WitnessPendingRewardPrefix = []byte{0x8C}
	WitnessDeadlineIndexPrefix = []byte{0x8D}

	SourceRefPrefix = []byte{0x8E}

	DedupeArmedKey = []byte{0x8F}

	// QualificationSemanticsEnabledKey is the consensus-repairs-v1 marker for
	// zerone-core #126 (keeper/qualification_semantics_activation.go). Genesis
	// carries it as a typed field, never as a raw state entry.
	QualificationSemanticsEnabledKey = []byte{0x90}

	// CitedRewardEscrowEnabledKey is the consensus-repairs-v3 marker for the
	// cited-reward escrow repair (keeper/cited_reward_escrow_activation.go).
	// Like 0x90 it lies outside the reserved 0x80-0x8F range, and genesis
	// carries it as a typed field, never as a raw state entry.
	CitedRewardEscrowEnabledKey = []byte{0x91}

	// CanonicalBridgeHardeningEnabledKey is the consensus-repairs-v3 marker for
	// canonical attribution, standing admission, parameter validation, and
	// overflow/underflow hardening (keeper/canonical_hardening_activation.go).
	// Genesis carries it as a typed field, never as a raw state entry.
	CanonicalBridgeHardeningEnabledKey = []byte{0x92}
)

// SourceRefKey indexes the one attestation holding an external source
// reference: 0x8E | len(adapter_id) | adapter_id | source_id. The adapter
// ID is length-prefixed rather than delimiter-separated so the key is
// unambiguous for arbitrary bytes — no assumption that adapter IDs or
// source IDs exclude any particular separator byte, which nothing at
// registration enforces.
func SourceRefKey(adapterID, sourceID string) []byte {
	key := append([]byte{}, SourceRefPrefix...)
	key = append(key, BeUint32(uint32(len(adapterID)))...)
	key = append(key, []byte(adapterID)...)
	key = append(key, []byte(sourceID)...)
	return key
}

func WitnessPendingRewardKey(attestationID string) []byte {
	return append(append([]byte{}, WitnessPendingRewardPrefix...), []byte(attestationID)...)
}

func WitnessDeadlineIndexKey(deadline uint64, attestationID string) []byte {
	key := append(append([]byte{}, WitnessDeadlineIndexPrefix...), BeUint64(deadline)...)
	return append(key, []byte(attestationID)...)
}

func AdapterKey(adapterID string) []byte {
	return append(append([]byte{}, AdapterRegistrationPrefix...), []byte(adapterID)...)
}

func AdapterByStatusKey(status uint8, adapterID string) []byte {
	key := append([]byte{}, AdapterByStatusPrefix...)
	key = append(key, status)
	key = append(key, []byte(adapterID)...)
	return key
}

func AttestationKey(attestationID string) []byte {
	return append(append([]byte{}, ExternalAttestationPrefix...), []byte(attestationID)...)
}

func AttestationByStatusKey(status uint8, attestationID string) []byte {
	key := append([]byte{}, AttestationByStatusPrefix...)
	key = append(key, status)
	key = append(key, []byte(attestationID)...)
	return key
}

func AttestationByStatusPrefixForStatus(status uint8) []byte {
	return append(append([]byte{}, AttestationByStatusPrefix...), status)
}

func PendingFactIndexKey(pendingClaimID string) []byte {
	return append(append([]byte{}, PendingFactIndexPrefix...), []byte(pendingClaimID)...)
}

func AttestationPendingClaimsKey(attestationID, claimID string) []byte {
	key := append([]byte{}, AttestationPendingClaimsPrefix...)
	key = append(key, []byte(attestationID)...)
	key = append(key, 0x00)
	key = append(key, []byte(claimID)...)
	return key
}

func AttestationPendingClaimsPrefixFor(attestationID string) []byte {
	key := append([]byte{}, AttestationPendingClaimsPrefix...)
	key = append(key, []byte(attestationID)...)
	key = append(key, 0x00)
	return key
}

func LineageEdgeKey(edgeID string) []byte {
	return append(append([]byte{}, LineageEdgePrefix...), []byte(edgeID)...)
}

func LineageByUpstreamKey(upstreamID, edgeID string) []byte {
	key := append([]byte{}, LineageByUpstreamPrefix...)
	key = append(key, []byte(upstreamID)...)
	key = append(key, 0x00)
	key = append(key, []byte(edgeID)...)
	return key
}

func LineageByUpstreamPrefixFor(upstreamID string) []byte {
	key := append([]byte{}, LineageByUpstreamPrefix...)
	key = append(key, []byte(upstreamID)...)
	key = append(key, 0x00)
	return key
}

func LineageByDownstreamKey(downstreamID, edgeID string) []byte {
	key := append([]byte{}, LineageByDownstreamPrefix...)
	key = append(key, []byte(downstreamID)...)
	key = append(key, 0x00)
	key = append(key, []byte(edgeID)...)
	return key
}

func LineageByDownstreamPrefixFor(downstreamID string) []byte {
	key := append([]byte{}, LineageByDownstreamPrefix...)
	key = append(key, []byte(downstreamID)...)
	key = append(key, 0x00)
	return key
}

func LineageRoyaltyAccumulatorKey(attestationID string) []byte {
	return append(append([]byte{}, LineageRoyaltyAccumulatorPrefix...), []byte(attestationID)...)
}

func EdgeID(upstreamID, downstreamID string) string {
	return upstreamID + "→" + downstreamID
}

// MaxAxisProjectionBps is the unconditional protocol ceiling on each of the
// six UW recursion axes. A projection is a fraction of one axis, and this
// module expresses those on a 1,000,000 scale (the registered adapter bound
// AxisSubstrateMax: 1_000_000 is 1.0), so the ceiling is 1.0 per axis.
//
// It is a compile-time constant rather than a governance parameter on
// purpose: the axis values are supplied by the party being paid and feed
// computeReward's mint directly, so the bound that makes the mint finite must
// not itself be reachable by a governance vote. Adapters may declare
// AxisBounds to tighten this further; nothing can widen it.
//
// Before this ceiling the bound was applied only when the adapter declared
// AxisBounds, and mainnet's sole registered adapter ships axis_bounds:null —
// so six caller-supplied uint64s summed unbounded into the mint, which is the
// whole remaining supply cap in one message.
//
// computeReward is R = base × (1 + ΣW/20,000), so with all six axes at the
// ceiling ΣW = 6,000,000 and R caps at 301 × base. That is finite, which is
// the property being restored here. Whether 301× is the RIGHT multiple is a
// tuning question for governance via AttestationMinBondUzrn — not an
// emergency one, and deliberately not decided here.
const MaxAxisProjectionBps uint64 = 1_000_000

func Be8(status uint8) []byte { return []byte{status} }

func BeUint64(v uint64) []byte {
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, v)
	return buf
}

func BeUint32(v uint32) []byte {
	buf := make([]byte, 4)
	binary.BigEndian.PutUint32(buf, v)
	return buf
}
