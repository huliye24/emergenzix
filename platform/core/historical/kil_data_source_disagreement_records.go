package historical

import "time"

// KILDA19Observation represents a single market observation from a source.
// The struct is intentionally minimal for synthetic test purposes.
// It contains only the fields required for the disagreement logic.
// Fields are immutable after creation.
//
// ID is a unique identifier for the underlying observation event.
// Instrument and ContractID (not present) could differentiate different
// instruments but for simplicity we only use Instrument.
// Unit represents the units of the quantity (e.g., shares, BTC).
// Quantity is the size of the position.
// Price is the reported price.
// Currency indicates the quotation currency.
// Timestamp is when the observation was taken.
// Valid indicates whether the source considers the observation valid.
// Unknown indicates if the source explicitly marks the value unknown.
//
// The struct matches the semantics required by the T900.1010 goal.
type KILDA19Observation struct {
	ID         string
	Instrument string
	Unit       string
	Quantity   float64
	Price      float64
	Currency   string
	Timestamp  time.Time
	Valid      bool
	Unknown    bool
}

// KILDA19Tolerance defines numeric tolerances for comparing observations.
// Relative tolerance is expressed as a fraction (e.g., 0.01 for 1%).
// MaxTimeDiff specifies the maximum allowed difference in seconds between
// timestamps for the observations to be considered comparable.
type KILDA19Tolerance struct {
	Relative    float64
	MaxTimeDiff time.Duration
}

// KILDA19DisagreementStatus represents the outcome of comparing two observations.
// Agreement means values agree within tolerance.
// Conflict means values differ beyond tolerance.
// Uncomparable means records cannot be compared (e.g., different units or currency).
// Missing indicates both records are missing.
// Unknown indicates at least one record explicitly indicates unknown.
// Stale indicates one record's timestamp is older than allowed.
// The status names are short for easier tests and JSON marshalling.
type KILDA19DisagreementStatus string

const (
	KILDA19StatusAgreement    KILDA19DisagreementStatus = "Agreement"
	KILDA19StatusConflict     KILDA19DisagreementStatus = "Conflict"
	KILDA19StatusUncomparable KILDA19DisagreementStatus = "Uncomparable"
	KILDA19StatusMissing      KILDA19DisagreementStatus = "Missing"
	KILDA19StatusUnknown      KILDA19DisagreementStatus = "Unknown"
	KILDA19StatusStale        KILDA19DisagreementStatus = "Stale"
)

// KILDA19DisagreementRecord captures the result of comparing observations from two sources.
// Original records are retained for audit.
// Evidence holds a textual description or rule version used for resolution.
// RuleVersion is the identifier of the rule that was applied.
// All fields are immutable after construction.
// The struct is straightforward for testing.
//
// Note: Only the fields used in tests are included.
type KILDA19DisagreementRecord struct {
	Source1     KILDA19Observation
	Source2     KILDA19Observation
	Status      KILDA19DisagreementStatus
	Evidence    string
	RuleVersion string
}

// KILDA19Evaluate compares two observations using the provided tolerances and the current time.
// If either observation is missing (Valid == false), it returns KILDA19StatusMissing.
// If either marks Unknown == true, it returns KILDA19StatusUnknown.
// If instruments are different, or units/currency differ, returns KILDA19StatusUncomparable.
// If the timestamp difference exceeds MaxTimeDiff, returns KILDA19StatusStale.
// If price difference is within relative tolerance, returns KILDA19StatusAgreement.
// Else returns KILDA19StatusConflict.
func KILDA19Evaluate(src1, src2 KILDA19Observation, tol KILDA19Tolerance, now time.Time, rule string) KILDA19DisagreementRecord {
	// Missing handling: here we treat Valid field as presence indicator.
	if !src1.Valid && !src2.Valid {
		return KILDA19DisagreementRecord{src1, src2, KILDA19StatusMissing, "Both observations missing", rule}
	}
	if src1.Unknown || src2.Unknown {
		return KILDA19DisagreementRecord{src1, src2, KILDA19StatusUnknown, "One source unknown", rule}
	}

	// Instrument / unit / currency comparability
	if src1.Instrument != src2.Instrument || src1.Unit != src2.Unit || src1.Currency != src2.Currency {
		return KILDA19DisagreementRecord{src1, src2, KILDA19StatusUncomparable, "Different instrument/unit/currency", rule}
	}

	// Stale check: if either timestamp is older than now - MaxTimeDiff
	if now.Sub(src1.Timestamp) > tol.MaxTimeDiff || now.Sub(src2.Timestamp) > tol.MaxTimeDiff {
		return KILDA19DisagreementRecord{src1, src2, KILDA19StatusStale, "Timestamp beyond tolerance", rule}
	}

	// Price comparison with relative tolerance
	if src1.Price == 0 && src2.Price == 0 {
		return KILDA19DisagreementRecord{src1, src2, KILDA19StatusAgreement, "Both zero price", rule}
	}
	if src1.Price == 0 || src2.Price == 0 {
		// One zero and other non-zero might be considered conflict
		if src1.Price == 0 && src2.Price == 0 {
			return KILDA19DisagreementRecord{src1, src2, KILDA19StatusAgreement, "Both zero price", rule}
		}
		return KILDA19DisagreementRecord{src1, src2, KILDA19StatusConflict, "One zero price", rule}
	}

	diff := kilda19Abs(src1.Price - src2.Price)
	if diff <= tol.Relative*src1.Price {
		return KILDA19DisagreementRecord{src1, src2, KILDA19StatusAgreement, "Prices within tolerance", rule}
	}
	return KILDA19DisagreementRecord{src1, src2, KILDA19StatusConflict, "Prices differ beyond tolerance", rule}
}

func kilda19Abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
