package keeper

import (
	"bytes"
	"context"
	"fmt"

	sdk "github.com/cosmos/cosmos-sdk/types"

	"github.com/zerone-chain/zerone/internal/activation"
	"github.com/zerone-chain/zerone/x/knowledge/types"
)

const maxCanonicalDomainNameBytes = 64

// CanonicalDomainHardeningEnabled reports whether the default-off v3 domain
// identity hardening repair is selected: canonical delimiter-free domain names
// (blocking `:` / `/` / whitespace / control / BiDi separator injection in
// ComputeClaimContentHash and KVStore composite keys) and canonical lowercase
// Bech32 addresses + byte-level deduplication in ProposeDomain and
// EndorseDomainProposal.
//
// The marker at types.CanonicalDomainHardeningEnabledKey (0x99) is the only
// selector. No message or parameter toggles it, and nothing clears it.
//
// activation.Read holds the contract: the read charges no gas, and an
// unreadable or malformed marker is an error wrapping activation.ErrMarkerFault,
// never legacy state. Callers propagate it before choosing.
func (k Keeper) CanonicalDomainHardeningEnabled(ctx context.Context) (bool, error) {
	return activation.Read(ctx, k.storeService, types.CanonicalDomainHardeningEnabledKey, "canonical domain hardening")
}

// EnableCanonicalDomainHardening selects the repair. It is idempotent and
// rewrites no existing domain or claim state.
func (k Keeper) EnableCanonicalDomainHardening(ctx context.Context) error {
	return activation.Enable(ctx, k.storeService, types.CanonicalDomainHardeningEnabledKey, "canonical domain hardening")
}

// ValidateCanonicalDomainName enforces a closed, delimiter-free ASCII domain
// grammar: ^[a-z0-9][a-z0-9_-]{0,63}$.
//
// Excluding `:` guarantees unambiguous separation in ComputeClaimContentHash
// (`domain + ":" + content`). Excluding `/` guarantees unambiguous separation
// in DomainFactIndexPrefix (`0x05 | domain / factID`), FactSubjectPrefix
// (`0x32 | domain / subject_hash`), CommonKnowledgePrefix, DemandSignalPrefix,
// BountyByDomainSubjectPrefix, DomainDiversityPrefix, and DomainEpochRoundKey.
// Excluding uppercase, whitespace, control characters, and non-ASCII runes
// prevents case-aliasing and BiDi/homoglyph spoofing.
func ValidateCanonicalDomainName(name string) error {
	if len(name) == 0 {
		return fmt.Errorf("domain name must not be empty")
	}
	if len(name) > maxCanonicalDomainNameBytes {
		return fmt.Errorf("domain name exceeds %d bytes", maxCanonicalDomainNameBytes)
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		isLower := c >= 'a' && c <= 'z'
		isDigit := c >= '0' && c <= '9'
		if i == 0 {
			if !isLower && !isDigit {
				return fmt.Errorf("domain name %q must start with [a-z0-9]", name)
			}
			continue
		}
		if !isLower && !isDigit && c != '_' && c != '-' {
			return fmt.Errorf("domain name %q contains forbidden character %q (allowed: [a-z0-9_-])", name, c)
		}
	}
	return nil
}

// validateCanonicalKnowledgeAddress requires the exact SDK canonical Bech32
// encoding, matching types.CanonicalReviewAddress.
func validateCanonicalKnowledgeAddress(role, raw string) error {
	addr, err := sdk.AccAddressFromBech32(raw)
	if err != nil {
		return fmt.Errorf("invalid %s address: %w", role, err)
	}
	if addr.String() != raw {
		return fmt.Errorf("%s address must use canonical encoding", role)
	}
	return nil
}

// knowledgeCanonicalBech32Equal compares two address strings by decoded bytes
// when both parse as valid Bech32 addresses, catching pre-existing mixed-case
// entries alongside canonical ones, and falls back to string equality.
func knowledgeCanonicalBech32Equal(a, b string) bool {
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
