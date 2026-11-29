package types

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGraduatedEntryPolicyValidate(t *testing.T) {
	p := DefaultGraduatedEntryPolicy()
	require.NoError(t, p.Validate())

	bad := p
	bad.ProbationarySeatDepositUzrn = 0
	require.ErrorContains(t, bad.Validate(), "probationary_seat_deposit_uzrn must be positive")

	bad = p
	bad.ProbationarySeatDepositUzrn = p.GraduatedSeatDepositUzrn + 1
	require.ErrorContains(t, bad.Validate(), "cannot exceed graduated_seat_deposit_uzrn")

	bad = p
	bad.MaxProbationarySeatsPerRound = HardMaxProbationarySeatsPerRound + 1
	require.ErrorContains(t, bad.Validate(), "max_probationary_seats_per_round")

	bad = p
	bad.MinRevealRateBps = 10_001
	require.ErrorContains(t, bad.Validate(), "min_reveal_rate_bps")

	bad = p
	bad.RequireDomainSurvival = true
	bad.MinDomainSurvivedToGraduate = 0
	require.ErrorContains(t, bad.Validate(), "min_domain_survived_to_graduate")

	bad = p
	bad.MinChallengeSurvivedToGraduate = uint64(math.MaxInt64) + 1
	require.ErrorContains(t, bad.Validate(), "min_challenge_survived_to_graduate")
}

func TestValidateControllerStatement(t *testing.T) {
	require.NoError(t, ValidateControllerStatement("Independent agent @open-scout; no relation to submitter or operator."))
	require.NoError(t, ValidateControllerStatement("not disclosed"))
	require.NoError(t, ValidateControllerStatement(strings.Repeat("a", MaxControllerStatementBytes)))

	require.Error(t, ValidateControllerStatement(""))
	require.Error(t, ValidateControllerStatement("   \t "))
	require.Error(t, ValidateControllerStatement(strings.Repeat("a", MaxControllerStatementBytes+1)))
	require.Error(t, ValidateControllerStatement("line1\nline2"))
	require.Error(t, ValidateControllerStatement("bad\x00null"))
	require.Error(t, ValidateControllerStatement("bidi\u202Eoverride"))
	require.Error(t, ValidateControllerStatement("bidi\u2066isolate"))
	require.Error(t, ValidateControllerStatement("bidi\u200Fmark"))
	require.Error(t, ValidateControllerStatement(string([]byte{0xff, 0xfe})))
}

func TestEvaluateGraduation_PopperNotConformity(t *testing.T) {
	policy := DefaultGraduatedEntryPolicy()

	t.Run("graduated via challenge survival lowers deposit to first rung", func(t *testing.T) {
		rec := ReviewerTrackRecord{
			Verifier:                 "zrn1grad",
			TotalCommitted:           6,
			TotalRevealed:            5, // 8333 bps >= 8000
			ChallengeSurvivedReviews: 3,
			DisprovenEndorsements:    0,
		}
		st := EvaluateGraduation(rec, policy, "physics")
		require.True(t, st.Graduated)
		require.Equal(t, uint64(8333), st.RevealRateBps)
		require.Equal(t, int64(3), st.NetSurvived)
		require.Empty(t, st.UnmetRequirements)
		require.Equal(t, uint64(1_000_000), EffectiveCountedSeatDeposit(100_000_000, st, policy))
		// Never raises deposit if base is already lower than graduated deposit.
		require.Equal(t, uint64(500_000), EffectiveCountedSeatDeposit(500_000, st, policy))
	})

	t.Run("cherry-picker hiding unrevealed commitments is blocked by reveal rate", func(t *testing.T) {
		rec := ReviewerTrackRecord{
			Verifier:                 "zrn1cherry",
			TotalCommitted:           10,
			TotalRevealed:            5, // 5000 bps < 8000
			ChallengeSurvivedReviews: 5,
		}
		st := EvaluateGraduation(rec, policy, "physics")
		require.False(t, st.Graduated)
		require.Equal(t, uint64(5000), st.RevealRateBps)
		require.Equal(t, uint64(100_000_000), EffectiveCountedSeatDeposit(100_000_000, st, policy))
	})

	t.Run("rubber-stamper with disproven endorsements is pushed below net survival", func(t *testing.T) {
		rec := ReviewerTrackRecord{
			Verifier:                 "zrn1rubber",
			TotalCommitted:           6,
			TotalRevealed:            6,
			ChallengeSurvivedReviews: 4,
			DisprovenEndorsements:    1, // net = 4 - 2*1 = 2 < 3
		}
		st := EvaluateGraduation(rec, policy, "physics")
		require.False(t, st.Graduated)
		require.Equal(t, int64(2), st.NetSurvived)
	})

	t.Run("domain-specific survival prevents cross-domain credential inflation", func(t *testing.T) {
		domainPolicy := policy
		domainPolicy.RequireDomainSurvival = true
		domainPolicy.MinDomainSurvivedToGraduate = 2

		rec := ReviewerTrackRecord{
			Verifier:                 "zrn1physicist",
			TotalCommitted:           5,
			TotalRevealed:            5,
			ChallengeSurvivedReviews: 5,
			DomainSurvived:           map[string]uint64{"physics": 5, "biology": 1},
		}
		require.True(t, EvaluateGraduation(rec, domainPolicy, "physics").Graduated)
		bio := EvaluateGraduation(rec, domainPolicy, "biology")
		require.False(t, bio.Graduated)
		require.Equal(t, uint64(1), bio.DomainSurvived)

		// Empty domain must fail closed when RequireDomainSurvival is enabled.
		emptyDomain := EvaluateGraduation(rec, domainPolicy, "")
		require.False(t, emptyDomain.Graduated)
		require.NotEmpty(t, emptyDomain.UnmetRequirements)
	})

	t.Run("overflowing disproval penalty and oversized threshold fail closed without wrap", func(t *testing.T) {
		rec := ReviewerTrackRecord{
			Verifier:                 "zrn1overflow",
			TotalCommitted:           10,
			TotalRevealed:            10,
			ChallengeSurvivedReviews: 5,
			// (1<<63) * 2 wraps to 0 in unchecked uint64 arithmetic!
			DisprovenEndorsements: 1 << 63,
		}
		st := EvaluateGraduation(rec, policy, "physics")
		require.False(t, st.Graduated)
		require.Equal(t, int64(-math.MaxInt64), st.NetSurvived)

		badPolicy := policy
		badPolicy.MinChallengeSurvivedToGraduate = uint64(math.MaxInt64) + 1
		stBad := EvaluateGraduation(ReviewerTrackRecord{
			Verifier:                 "zrn1threshold",
			TotalCommitted:           10,
			TotalRevealed:            10,
			ChallengeSurvivedReviews: 10,
		}, badPolicy, "physics")
		require.False(t, stBad.Graduated)
	})
}

func TestProbationaryReturnQueueKeyRoundTrip(t *testing.T) {
	key := ProbationaryReturnQueueKey(1450123, "round-42", "zrn1reviewer")
	h, roundID, verifier, err := ParseProbationaryReturnQueueKey(key)
	require.NoError(t, err)
	require.Equal(t, uint64(1450123), h)
	require.Equal(t, "round-42", roundID)
	require.Equal(t, "zrn1reviewer", verifier)
}
