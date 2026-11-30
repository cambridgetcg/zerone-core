package keeper

import (
	"bytes"
	"context"
	"math"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/zerone-chain/zerone/internal/activation"
	knowledgetypes "github.com/zerone-chain/zerone/x/knowledge/types"
	"github.com/zerone-chain/zerone/x/substrate_bridge/types"
)

// CanonicalBridgeHardeningEnabled reports whether the default-off v3 canonical
// attribution, parameter-validation, and height/deadline safety repair is
// selected. The marker at types.CanonicalBridgeHardeningEnabledKey (0x92) is
// the only selector. No message or parameter toggles it, and nothing clears it.
//
// activation.Read holds the contract: the read charges no gas, and an
// unreadable or malformed marker is an error wrapping activation.ErrMarkerFault,
// never legacy state. Callers propagate it before choosing.
func (k Keeper) CanonicalBridgeHardeningEnabled(ctx context.Context) (bool, error) {
	return activation.Read(ctx, activation.StoreKeyService(k.storeKey), types.CanonicalBridgeHardeningEnabledKey, "canonical bridge hardening")
}

// EnableCanonicalBridgeHardening selects the repair. It is idempotent and
// rewrites no adapter, attestation, lineage edge, param, or pending reward.
func (k Keeper) EnableCanonicalBridgeHardening(ctx context.Context) error {
	return activation.Enable(ctx, activation.StoreKeyService(k.storeKey), types.CanonicalBridgeHardeningEnabledKey, "canonical bridge hardening")
}

// isCanonicalBech32 reports whether raw parses as an SDK AccAddress and
// round-trips byte-for-byte to raw, rejecting uppercase/mixed-case Bech32
// aliases of the same account bytes.
func isCanonicalBech32(raw string) bool {
	addr, err := sdk.AccAddressFromBech32(raw)
	if err != nil {
		return false
	}
	return addr.String() == raw
}

// canonicalBech32Equal reports whether a and b represent the same account by
// comparing decoded Bech32 bytes whenever both parse cleanly, and falling back
// to exact string equality otherwise.
func canonicalBech32Equal(a, b string) bool {
	if a == b {
		return true
	}
	addrA, errA := sdk.AccAddressFromBech32(a)
	if errA != nil {
		return false
	}
	addrB, errB := sdk.AccAddressFromBech32(b)
	if errB != nil {
		return false
	}
	return bytes.Equal(addrA, addrB)
}

// saturatingAddUint64 returns a + b, clamping at math.MaxUint64 instead of
// wrapping past zero.
func saturatingAddUint64(a, b uint64) uint64 {
	if a > math.MaxUint64-b {
		return math.MaxUint64
	}
	return a + b
}

// isAdmissibleCitedFact reports whether f is standing, verified, non-conjecture
// knowledge eligible to be cited by a new external attestation under the
// canonical bridge hardening marker (0x92).
func isAdmissibleCitedFact(f *knowledgetypes.Fact) bool {
	if f == nil {
		return false
	}
	if f.ClaimType == knowledgetypes.ClaimType_CLAIM_TYPE_CONJECTURE {
		return false
	}
	return f.Status == knowledgetypes.FactStatus_FACT_STATUS_VERIFIED ||
		f.Status == knowledgetypes.FactStatus_FACT_STATUS_ACTIVE
}
