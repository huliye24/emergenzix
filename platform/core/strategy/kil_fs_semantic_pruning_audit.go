package strategy

// KILFS10 - Semantic Pruning Audit
//
// This package provides a lightweight, pure‑go implementation of a semantic
// pruning audit.  The audit enforces a set of deterministic rules that are
// non‑trading‑dependent – price, volume, duplication, future‑feature flags and
// a fallback for missing or unknown data.
//
// The API is intentionally minimal: a caller feeds a list of candidates and
// receives a summary of valid versus invalid evaluations, with reasons and
// counts.  The rules are simple, deterministic and fully testable.
//
// The implementation follows the project conventions – all public symbols
// are prefixed with "KILFS10" to avoid clashes.
// ---------------------------------------------------------------------------

// Reason represents a categorical rejection reason returned by the audit.
// The values are intentionally small and simple.
//
// The "valid" reason is used internally to mark accepted candidates and
// is not exposed via the API.
// ---------------------------------------------------------------------------

// Reason constants.
const (
	KILFS10ReasonValid         = "valid"
	KILFS10ReasonInvalidPrice  = "invalid_price"
	KILFS10ReasonInvalidVolume = "invalid_volume"
	KILFS10ReasonDuplicate     = "duplicate"
	KILFS10ReasonFuture        = "future_feature"
	KILFS10ReasonUnknown       = "unknown"
)

// Candidate represents a single entity to audit.  It is deliberately tiny
// and contains only the fields required for the rules.
// ---------------------------------------------------------------------------

type KILFS10Candidate struct {
	ID            string
	Price         float64
	Volume        int
	FutureFeature bool
}

// AuditResult is the immutable output of an audit run.  It contains
// counts and classification groups.
// ---------------------------------------------------------------------------

type KILFS10AuditResult struct {
	// Number of candidates classified as valid.
	ValidCount int
	// Count of each rejection reason.  The
	// key is one of the KILFS10Reason* constants.
	InvalidCounts map[string]int
	// Number of candidates for which the oracle or
	// input data was incomplete or unrecognised.
	UnknownCount int
}

// audit is the core helper.  It accepts an optional oracle function.  If
// oracle is nil, the internal rule set is used.
// ---------------------------------------------------------------------------

type KILFS10ReasonOracle func(KILFS10Candidate) string

func KILFS10audit(candidates []KILFS10Candidate, oracle KILFS10ReasonOracle) KILFS10AuditResult {
	seen := make(map[string]struct{})
	invalidCounts := map[string]int{}
	unknownCount := 0
	validCount := 0

	for _, c := range candidates {
		// Duplicate check – first‐class rule.
		if _, ok := seen[c.ID]; ok {
			invalidCounts[KILFS10ReasonDuplicate]++
			continue
		}
		seen[c.ID] = struct{}{}

		// Oracle‑based rule – if provided.
		if oracle != nil {
			r := oracle(c)
			switch r {
			case KILFS10ReasonValid:
				validCount++
			case KILFS10ReasonInvalidPrice,
				KILFS10ReasonInvalidVolume,
				KILFS10ReasonFuture,
				KILFS10ReasonDuplicate:
				invalidCounts[r]++
			default:
				unknownCount++
			}
			continue
		}

		// Internal deterministic rules.
		if c.Price < 0 {
			invalidCounts[KILFS10ReasonInvalidPrice]++
			continue
		}
		if c.Volume <= 0 {
			invalidCounts[KILFS10ReasonInvalidVolume]++
			continue
		}
		if c.FutureFeature {
			invalidCounts[KILFS10ReasonFuture]++
			continue
		}

		// If none of the above applies, the candidate is valid.
		validCount++
	}

	return KILFS10AuditResult{
		ValidCount:    validCount,
		InvalidCounts: invalidCounts,
		UnknownCount:  unknownCount,
	}
}

// KILFS10Audit runs the audit using the built‑in rule set.  It is the
// public entry point used in the repository.
// ---------------------------------------------------------------------------

func KILFS10Audit(candidates []KILFS10Candidate) KILFS10AuditResult {
	return KILFS10audit(candidates, nil)
}

// KILFS10AuditWithOracle performs the audit using a supplied oracle.  The
// oracle must return one of the KILFS10Reason* constants or an otherwise
// unexpected string which will be counted as UNKNOWN.
// ---------------------------------------------------------------------------

func KILFS10AuditWithOracle(candidates []KILFS10Candidate, oracle KILFS10ReasonOracle) KILFS10AuditResult {
	return KILFS10audit(candidates, oracle)
}
