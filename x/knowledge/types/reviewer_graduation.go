package types

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"strings"
	"unicode"
	"unicode/utf8"

	"cosmossdk.io/errors"
)

// Graduated reviewer entry (knowledge-reviewer-entry-v2): unblocks Step C of
// reviewer entry by pairing isolated probationary seats with a non-conformity,
// Popper challenge-survival track record.
//
// Key distinctions from majority-agreement scoring (which review neutrality
// rightly retired):
//   - Majority agreement earns zero standing; honest dissent suffers zero penalty.
//   - Only objective falsification outcomes count: facts that survive adversarial
//     challenge (Truth-Seeking Commitment 3) or dissents vindicated by disproof.
//   - Every commitment is counted at commit time, so abandoning addresses or
//     hiding bad votes drops reveal rate below the graduation floor.
//   - Graduation lowers a reviewer's required counted-seat deposit while keeping
//     exactly one equal ballot per seat (AUTHORITATIVE-STATE.md §3.4).
//   - All records stay public and queryable (Truth-Seeking Commitment 11).

const (
	// DefaultProbationarySeatDepositUzrn is 0.02 ZRN (20,000 uzrn), sized so
	// an admitted agent's 0.222 ZRN bootstrap seed still fits a deposit after
	// one 0.2 ZRN claim when gas is covered by a fee allowance or gas credit.
	DefaultProbationarySeatDepositUzrn uint64 = 20_000

	// DefaultMaxProbationarySeatsPerRound is the independent per-round cap on
	// probationary seats. It never reduces CommitSeatHardCap (512) for counted seats.
	DefaultMaxProbationarySeatsPerRound uint32 = 32

	// HardMaxProbationarySeatsPerRound bounds per-round probationary seats so
	// round-level queries and settlement scans stay strictly bounded.
	HardMaxProbationarySeatsPerRound uint32 = 64

	// DefaultGraduatedSeatDepositUzrn is 1 ZRN (1,000,000 uzrn), the lowered
	// first-rung counted-seat deposit unlocked after proving a challenge-survived
	// track record. Still locked in knowledge_seat_deposits (no balance reuse).
	DefaultGraduatedSeatDepositUzrn uint64 = 1_000_000

	// DefaultMinRevealedToGraduate requires at least 5 timely revealed reviews.
	DefaultMinRevealedToGraduate uint64 = 5

	// DefaultMinRevealRateBps requires at least 80% of committed seats to be
	// revealed, defeating commit-and-abandon cherry-picking.
	DefaultMinRevealRateBps uint64 = 8000

	// DefaultMinChallengeSurvivedToGraduate requires a net challenge-survived
	// score of at least 3.
	DefaultMinChallengeSurvivedToGraduate uint64 = 3

	// DefaultDisprovalPenaltyWeight subtracts 2 points per endorsed fact later
	// disproven by adversarial challenge, preventing rubber-stamp graduation.
	DefaultDisprovalPenaltyWeight uint64 = 2

	// DefaultMaxProbationaryReturnsPerBlock bounds per-block deposit returns.
	DefaultMaxProbationaryReturnsPerBlock uint32 = 64

	// MaxControllerStatementBytes bounds S1 controller disclosures.
	MaxControllerStatementBytes = 256

	// ChallengeOutcome values recorded on a ProbationarySeat once adjudicated.
	ProbationaryOutcomeSurvived            = "survived"
	ProbationaryOutcomeVindicatedDissent   = "vindicated_dissent"
	ProbationaryOutcomeDisprovenEndorse    = "disproven_endorsement"
	ProbationaryOutcomeDissentUnchallenged = "dissent_preserved"

	// ReviewerOutcomeApplied state bytes stored under 0xA4 | roundID | 0x00 | verifier.
	// 0x01 (survived) may be superseded by 0x02 (disproven) if a later challenge
	// disproves the fact; 0x02 is terminal. Any other byte fails closed.
	ReviewerOutcomeAppliedSurvived  byte = 0x01
	ReviewerOutcomeAppliedDisproven byte = 0x02
)

var (
	// GraduatedReviewerEntryEnabledKey is the default-off activation marker for
	// graduated reviewer entry (0x98 continues directly after SeatDepositEnabledKey 0x97).
	GraduatedReviewerEntryEnabledKey = []byte{0x98}

	// Isolated KV prefixes (0xA0..0xA5): never touch VerificationRound (0x03)
	// or pendingVerifierRewardPrefix (0x82/0x83).
	ProbationarySeatPrefix        = []byte{0xA0} // 0xA0 | roundID | 0x00 | verifier -> JSON ProbationarySeat
	ProbationaryRoundCountPrefix  = []byte{0xA1} // 0xA1 | roundID -> be32 seat count
	ProbationaryReturnQueuePrefix = []byte{0xA2} // 0xA2 | be64(releaseHeight) | roundID | 0x00 | verifier -> 0x01
	ReviewerTrackRecordPrefix     = []byte{0xA3} // 0xA3 | verifier -> JSON ReviewerTrackRecord
	ReviewerOutcomeAppliedPrefix  = []byte{0xA4} // 0xA4 | roundID | 0x00 | verifier -> 0x01 (survived) | 0x02 (disproven)
	GraduatedEntryPolicyKey       = []byte{0xA5} // singleton JSON GraduatedEntryPolicy

	ErrGraduatedEntryDisabled     = errors.Register(ModuleName, 85, "graduated reviewer entry is not enabled")
	ErrProbationarySeatsFull      = errors.Register(ModuleName, 86, "round probationary seats full")
	ErrInvalidControllerStatement = errors.Register(ModuleName, 87, "invalid controller statement")
	ErrProbationarySeatExists     = errors.Register(ModuleName, 88, "reviewer already holds a seat in this round")
	ErrProbationarySeatNotFound   = errors.Register(ModuleName, 89, "probationary seat not found")
)

// ProbationarySeatKey returns the isolated store key for one probationary seat.
func ProbationarySeatKey(roundID, verifier string) []byte {
	key := make([]byte, 0, 1+len(roundID)+1+len(verifier))
	key = append(key, ProbationarySeatPrefix...)
	key = append(key, []byte(roundID)...)
	key = append(key, 0x00)
	return append(key, []byte(verifier)...)
}

// ProbationaryRoundSeatsPrefix returns the iteration prefix for all probationary
// seats in a single round.
func ProbationaryRoundSeatsPrefix(roundID string) []byte {
	key := make([]byte, 0, 1+len(roundID)+1)
	key = append(key, ProbationarySeatPrefix...)
	key = append(key, []byte(roundID)...)
	return append(key, 0x00)
}

// ProbationaryRoundCountKey returns the O(1) counter key for a round's probationary seats.
func ProbationaryRoundCountKey(roundID string) []byte {
	key := make([]byte, 0, 1+len(roundID))
	key = append(key, ProbationaryRoundCountPrefix...)
	return append(key, []byte(roundID)...)
}

// ProbationaryReturnQueueKey returns the time-indexed return-queue key sorted by
// releaseHeight ascending so BeginBlocker scans only due returns.
func ProbationaryReturnQueueKey(releaseHeight uint64, roundID, verifier string) []byte {
	key := make([]byte, 0, 1+8+len(roundID)+1+len(verifier))
	key = append(key, ProbationaryReturnQueuePrefix...)
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, releaseHeight)
	key = append(key, buf...)
	key = append(key, []byte(roundID)...)
	key = append(key, 0x00)
	return append(key, []byte(verifier)...)
}

// ProbationaryReturnQueueEndKey returns the exclusive upper bound for scanning
// all returns with releaseHeight <= height.
func ProbationaryReturnQueueEndKey(height uint64) []byte {
	if height == ^uint64(0) {
		return []byte{ProbationaryReturnQueuePrefix[0] + 1}
	}
	key := make([]byte, 0, 1+8)
	key = append(key, ProbationaryReturnQueuePrefix...)
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, height+1)
	return append(key, buf...)
}

// ParseProbationaryReturnQueueKey parses a return-queue key back into
// (releaseHeight, roundID, verifier).
func ParseProbationaryReturnQueueKey(key []byte) (uint64, string, string, error) {
	if len(key) < 1+8+3 || key[0] != ProbationaryReturnQueuePrefix[0] {
		return 0, "", "", fmt.Errorf("malformed probationary return queue key")
	}
	releaseHeight := binary.BigEndian.Uint64(key[1:9])
	rest := string(key[9:])
	sep := strings.IndexByte(rest, 0x00)
	if sep <= 0 || sep >= len(rest)-1 {
		return 0, "", "", fmt.Errorf("malformed probationary return queue payload")
	}
	return releaseHeight, rest[:sep], rest[sep+1:], nil
}

// ReviewerTrackRecordKey returns the store key for a reviewer's public
// challenge-survival track record.
func ReviewerTrackRecordKey(verifier string) []byte {
	key := make([]byte, 0, 1+len(verifier))
	key = append(key, ReviewerTrackRecordPrefix...)
	return append(key, []byte(verifier)...)
}

// ReviewerOutcomeAppliedKey guards challenge-survival attribution against
// double-counting for the same (roundID, verifier).
func ReviewerOutcomeAppliedKey(roundID, verifier string) []byte {
	key := make([]byte, 0, 1+len(roundID)+1+len(verifier))
	key = append(key, ReviewerOutcomeAppliedPrefix...)
	key = append(key, []byte(roundID)...)
	key = append(key, 0x00)
	return append(key, []byte(verifier)...)
}

// GraduatedEntryPolicy configures the probationary first rung and graduation
// thresholds without encoding majority-conformity scoring.
type GraduatedEntryPolicy struct {
	ProbationarySeatDepositUzrn    uint64 `json:"probationary_seat_deposit_uzrn"`
	MaxProbationarySeatsPerRound   uint32 `json:"max_probationary_seats_per_round"`
	GraduatedSeatDepositUzrn       uint64 `json:"graduated_seat_deposit_uzrn"`
	MinRevealedToGraduate          uint64 `json:"min_revealed_to_graduate"`
	MinRevealRateBps               uint64 `json:"min_reveal_rate_bps"`
	MinChallengeSurvivedToGraduate uint64 `json:"min_challenge_survived_to_graduate"`
	DisprovalPenaltyWeight         uint64 `json:"disproval_penalty_weight"`
	RequireDomainSurvival          bool   `json:"require_domain_survival"`
	MinDomainSurvivedToGraduate    uint64 `json:"min_domain_survived_to_graduate"`
	MaxReturnsPerBlock             uint32 `json:"max_returns_per_block"`
}

// DefaultGraduatedEntryPolicy returns conservative, non-conformity defaults.
func DefaultGraduatedEntryPolicy() GraduatedEntryPolicy {
	return GraduatedEntryPolicy{
		ProbationarySeatDepositUzrn:    DefaultProbationarySeatDepositUzrn,
		MaxProbationarySeatsPerRound:   DefaultMaxProbationarySeatsPerRound,
		GraduatedSeatDepositUzrn:       DefaultGraduatedSeatDepositUzrn,
		MinRevealedToGraduate:          DefaultMinRevealedToGraduate,
		MinRevealRateBps:               DefaultMinRevealRateBps,
		MinChallengeSurvivedToGraduate: DefaultMinChallengeSurvivedToGraduate,
		DisprovalPenaltyWeight:         DefaultDisprovalPenaltyWeight,
		RequireDomainSurvival:          false,
		MinDomainSurvivedToGraduate:    1,
		MaxReturnsPerBlock:             DefaultMaxProbationaryReturnsPerBlock,
	}
}

// Validate checks every policy bound deterministically.
func (p GraduatedEntryPolicy) Validate() error {
	if p.ProbationarySeatDepositUzrn == 0 {
		return fmt.Errorf("probationary_seat_deposit_uzrn must be positive")
	}
	if p.GraduatedSeatDepositUzrn == 0 {
		return fmt.Errorf("graduated_seat_deposit_uzrn must be positive")
	}
	if p.ProbationarySeatDepositUzrn > p.GraduatedSeatDepositUzrn {
		return fmt.Errorf("probationary_seat_deposit_uzrn (%d) cannot exceed graduated_seat_deposit_uzrn (%d)", p.ProbationarySeatDepositUzrn, p.GraduatedSeatDepositUzrn)
	}
	if p.MaxProbationarySeatsPerRound == 0 || p.MaxProbationarySeatsPerRound > HardMaxProbationarySeatsPerRound {
		return fmt.Errorf("max_probationary_seats_per_round must be between 1 and %d", HardMaxProbationarySeatsPerRound)
	}
	if p.MinRevealedToGraduate == 0 {
		return fmt.Errorf("min_revealed_to_graduate must be positive")
	}
	if p.MinRevealRateBps == 0 || p.MinRevealRateBps > 10_000 {
		return fmt.Errorf("min_reveal_rate_bps must be between 1 and 10000")
	}
	if p.MinChallengeSurvivedToGraduate == 0 || p.MinChallengeSurvivedToGraduate > math.MaxInt64 {
		return fmt.Errorf("min_challenge_survived_to_graduate must be between 1 and %d", int64(math.MaxInt64))
	}
	if p.DisprovalPenaltyWeight == 0 {
		return fmt.Errorf("disproval_penalty_weight must be positive")
	}
	if p.RequireDomainSurvival && p.MinDomainSurvivedToGraduate == 0 {
		return fmt.Errorf("min_domain_survived_to_graduate must be positive when require_domain_survival is true")
	}
	if p.MaxReturnsPerBlock == 0 || p.MaxReturnsPerBlock > 256 {
		return fmt.Errorf("max_returns_per_block must be between 1 and 256")
	}
	return nil
}

// ValidateControllerStatement enforces S1: valid UTF-8, 1..256 bytes, trimmed
// non-empty, no control characters and no bidirectional formatting overrides.
func ValidateControllerStatement(statement string) error {
	if !utf8.ValidString(statement) {
		return ErrInvalidControllerStatement.Wrap("controller statement must be valid UTF-8")
	}
	if len(statement) == 0 || len(statement) > MaxControllerStatementBytes {
		return ErrInvalidControllerStatement.Wrapf("controller statement must be 1 to %d bytes", MaxControllerStatementBytes)
	}
	if strings.TrimSpace(statement) == "" {
		return ErrInvalidControllerStatement.Wrap("controller statement cannot be blank")
	}
	for _, r := range statement {
		if unicode.IsControl(r) || isBidiFormatRune(r) {
			return ErrInvalidControllerStatement.Wrapf("controller statement contains forbidden control or bidi character U+%04X", r)
		}
	}
	return nil
}

func isBidiFormatRune(r rune) bool {
	switch {
	case r >= 0x202A && r <= 0x202E: // LRE, RLE, PDF, LRO, RLO
		return true
	case r >= 0x2066 && r <= 0x2069: // LRI, RLI, FSI, PDI
		return true
	case r == 0x200E || r == 0x200F || r == 0x061C: // LRM, RLM, ALM
		return true
	default:
		return false
	}
}

// ProbationarySeat is stored outside VerificationRound (0xA0) so counted-seat
// gas, storage, verdicts, and payment queues remain strictly isolated.
type ProbationarySeat struct {
	RoundID                string   `json:"round_id"`
	ClaimID                string   `json:"claim_id"`
	Domain                 string   `json:"domain"`
	Verifier               string   `json:"verifier"`
	CommitHashHex          string   `json:"commit_hash_hex"`
	ControllerStatement    string   `json:"controller_statement"`
	DepositUzrn            uint64   `json:"deposit_uzrn"`
	CommittedAtBlock       uint64   `json:"committed_at_block"`
	ReleaseHeight          uint64   `json:"release_height"`
	Revealed               bool     `json:"revealed"`
	RevealedAtBlock        uint64   `json:"revealed_at_block,omitempty"`
	Vote                   string   `json:"vote,omitempty"`
	Confidence             uint64   `json:"confidence,omitempty"`
	MethodID               string   `json:"method_id,omitempty"`
	Reason                 string   `json:"reason,omitempty"`
	Scope                  string   `json:"scope,omitempty"`
	EvidenceIDs            []string `json:"evidence_ids,omitempty"`
	DepositReturnedAtBlock uint64   `json:"deposit_returned_at_block,omitempty"`
	ChallengeOutcome       string   `json:"challenge_outcome,omitempty"`
}

// ReviewerTrackRecord is a public, queryable, non-conformity Popper survival
// record. It deliberately omits any majority-agreement counter.
type ReviewerTrackRecord struct {
	Verifier                  string            `json:"verifier"`
	TotalCommitted            uint64            `json:"total_committed"`
	TotalRevealed             uint64            `json:"total_revealed"`
	ChallengeSurvivedReviews  uint64            `json:"challenge_survived_reviews"`
	VindicatedDissents        uint64            `json:"vindicated_dissents"`
	DisprovenEndorsements     uint64            `json:"disproven_endorsements"`
	DomainSurvived            map[string]uint64 `json:"domain_survived,omitempty"`
	LatestControllerStatement string            `json:"latest_controller_statement,omitempty"`
	LastActiveBlock           uint64            `json:"last_active_block"`
}

// GraduationStatus is the deterministic result of evaluating a reviewer's
// challenge-survival track record against a GraduatedEntryPolicy.
type GraduationStatus struct {
	Graduated         bool     `json:"graduated"`
	RevealRateBps     uint64   `json:"reveal_rate_bps"`
	NetSurvived       int64    `json:"net_survived"`
	DomainSurvived    uint64   `json:"domain_survived"`
	UnmetRequirements []string `json:"unmet_requirements,omitempty"`
}

// EvaluateGraduation checks whether a reviewer has earned graduated first-rung
// eligibility from objective challenge-survival outcomes (never majority
// conformity). Safe against overflow and zero division.
func EvaluateGraduation(rec ReviewerTrackRecord, policy GraduatedEntryPolicy, domain string) GraduationStatus {
	var revealRateBps uint64
	if rec.TotalCommitted > 0 {
		revealed := rec.TotalRevealed
		if revealed > rec.TotalCommitted {
			revealed = rec.TotalCommitted
		}
		// Avoid uint64 overflow for extreme values.
		if revealed > (^uint64(0))/10_000 {
			revealRateBps = 10_000
		} else {
			revealRateBps = (revealed * 10_000) / rec.TotalCommitted
		}
	}

	hi, lo := bits.Mul64(rec.DisprovenEndorsements, policy.DisprovalPenaltyWeight)
	var netSurvived int64
	if hi != 0 {
		// Penalty overflows uint64, so rec.ChallengeSurvivedReviews - penalty is
		// guaranteed below -math.MaxInt64; saturate fail-closed.
		netSurvived = -math.MaxInt64
	} else if rec.ChallengeSurvivedReviews >= lo {
		diff := rec.ChallengeSurvivedReviews - lo
		if diff > math.MaxInt64 {
			netSurvived = math.MaxInt64
		} else {
			netSurvived = int64(diff)
		}
	} else {
		diff := lo - rec.ChallengeSurvivedReviews
		if diff > math.MaxInt64 {
			netSurvived = -math.MaxInt64
		} else {
			netSurvived = -int64(diff)
		}
	}

	var domainSurvived uint64
	if domain != "" && rec.DomainSurvived != nil {
		domainSurvived = rec.DomainSurvived[domain]
	}

	var unmet []string
	if rec.TotalRevealed < policy.MinRevealedToGraduate {
		unmet = append(unmet, fmt.Sprintf("revealed %d < required %d", rec.TotalRevealed, policy.MinRevealedToGraduate))
	}
	if revealRateBps < policy.MinRevealRateBps {
		unmet = append(unmet, fmt.Sprintf("reveal_rate_bps %d < required %d", revealRateBps, policy.MinRevealRateBps))
	}
	if policy.MinChallengeSurvivedToGraduate > math.MaxInt64 || netSurvived < int64(policy.MinChallengeSurvivedToGraduate) {
		unmet = append(unmet, fmt.Sprintf("net_survived %d < required %d", netSurvived, policy.MinChallengeSurvivedToGraduate))
	}
	if policy.RequireDomainSurvival {
		if domain == "" {
			unmet = append(unmet, "domain is required when require_domain_survival is enabled")
		} else if domainSurvived < policy.MinDomainSurvivedToGraduate {
			unmet = append(unmet, fmt.Sprintf("domain %q survived %d < required %d", domain, domainSurvived, policy.MinDomainSurvivedToGraduate))
		}
	}

	return GraduationStatus{
		Graduated:         len(unmet) == 0,
		RevealRateBps:     revealRateBps,
		NetSurvived:       netSurvived,
		DomainSurvived:    domainSurvived,
		UnmetRequirements: unmet,
	}
}

// EffectiveCountedSeatDeposit returns the counted-seat deposit required for a
// reviewer: lowered to policy.GraduatedSeatDepositUzrn once graduated (never
// raised above baseDepositUzrn), while keeping one equal ballot per seat.
func EffectiveCountedSeatDeposit(baseDepositUzrn uint64, status GraduationStatus, policy GraduatedEntryPolicy) uint64 {
	if !status.Graduated {
		return baseDepositUzrn
	}
	if policy.GraduatedSeatDepositUzrn < baseDepositUzrn {
		return policy.GraduatedSeatDepositUzrn
	}
	return baseDepositUzrn
}
