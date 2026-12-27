package strategy

// AlphaPool holds the data for a factor pool.
// It is a simple value type with an ID, a metric score representing conditional contribution,
// and a cost value that may be used for future extensions.
// The struct is exported so test and callers can construct literals.
// It intentionally has no behavior methods to keep the code pure.
//
// Example:
//   p := AlphaPool{ID: "alpha1", Metric: 0.78, Cost: 1.5}
//
// The zero value is valid: ID can be empty.
//
// The fields are exported and publicly comparable.
//
// In this repository the struct is lightweight and used only by ReplacePoolAlpha.

type KILAC05AlphaPool struct {
	ID     string
	Metric float64
	Cost   float64
}

// ReplacePoolAlpha classifies pools into retained and replacement based on a threshold.
// It is deterministic, pure, and maintains the order of the input slice.
//
// Pools with Metric >= threshold are considered retained and added to the retained slice.
// All others are added to the replacement slice.
//
// It returns two slices of pool IDs (the order of each matches the input order).
//
// If the input slice is empty, both returned slices are empty.
//
// Parameters:
//
//	pools      - slice of AlphaPool to evaluate
//	threshold  - cutoff metric value; pools with Metric equal to the threshold are retained
//
// Returns:
//
//	retained   - slice of IDs meeting or exceeding the threshold
//	replacement - slice of IDs below the threshold
func KILAC05ReplacePoolAlpha(pools []KILAC05AlphaPool, threshold float64) (retained []string, replacement []string) {
	for _, p := range pools {
		if p.Metric >= threshold {
			retained = append(retained, p.ID)
		} else {
			replacement = append(replacement, p.ID)
		}
	}
	return
}
