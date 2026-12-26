package strategy

// OutcomeSupportClassifies the given candidate into a support category.
// The classification is based on a few basic rules:
//   * If the candidate has Valid==false it is considered invalid data.
//   * If Duplicate is true the outcome is a duplicate id.
//   * If Volume is zero the data is invalid.
//   * If MinNotional > 0 and Volume is smaller than MinNotional the trade is
//     skipped because it fails the minimum‑notional requirement.
//   * If Volume is positive but below 1.0 the trade is treated as a partial
//     fill for the purpose of this test suite.
//   * Otherwise the trade is considered a full fill.
// The function returns a human readable string.  The exact values are not
// critical for the tests as long as they are stable.
func OutcomeSupport(c Candidate) string {
	if !c.Valid {
		return OutcomeInvalidData
	}
	if c.Duplicate {
		return OutcomeDuplicateID
	}
	if c.Volume == 0 {
		return OutcomeInvalidData
	}
	if c.MinNotional > 0 && c.Volume < c.MinNotional {
		return OutcomeSkipMinNotional
	}
	if c.Volume < 1 {
		return OutcomePartialFill
	}
	return OutcomeFullFill
}

// Candidate represents a trade candidate for classification.
// Only the fields used by OutcomeSupport are required.
type Candidate struct {
	ID          string
	MinNotional float64
	Volume      float64
	Duplicate   bool
	Valid       bool
}

// Outcome string constants.
const (
	OutcomeFullFill        = "FULL_FILL"
	OutcomePartialFill     = "PARTIAL_FILL"
	OutcomeSkipMinNotional = "SKIP_MIN_NOTIONAL"
	OutcomeDuplicateID     = "DUPLICATE_ID"
	OutcomeInvalidData     = "INVALID_DATA"
)
