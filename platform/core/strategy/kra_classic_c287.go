package strategy

// KraClassicC287 implements a concentration control check.
// It aggregates exposure values by risk category and flags over‑exposure.
// The implementation focuses on deterministic, offline evaluation suitable for
// research and testing. No network or live data are used.

// Position represents a holding in a single asset.
// Value is expressed in the same unit across all positions (e.g., USD).
// Category is a coarse risk grouping – assets sharing a category are treated
// as a single exposure.
//
// Example:
//   p := Position{Asset:"BTC", Category:"crypto", Value:1.5}
//
// The struct is intentionally minimal to avoid shipping sensitive state.

type Position struct {
	Asset    string
	Category string
	Value    float64
}

// ConcentrationResult summarizes the aggregated exposure per category and
// whether any category exceeds a given threshold.
// Threshold is the maximum allowed exposure per category.
// If any value exceeds the threshold the Exceeded field is true.
// Exposure holds the per‑category totals.

type ConcentrationResult struct {
	Threshold float64
	Exposure  map[string]float64
	Exceeded  bool
}

// NewConcentrationChecker creates a checker with the supplied per‑category
// threshold. The threshold is applied uniformly to all categories.
func NewConcentrationChecker(threshold float64) *ConcentrationChecker {
	return &ConcentrationChecker{threshold: threshold}
}

// ConcentrationChecker aggregates positions and determines whether any
// exposure exceeds the configured threshold.
// The remaining positions are unused – they are simply aggregated by
// Position.Category.

type ConcentrationChecker struct {
	threshold float64
}

// Check aggregates the given positions and returns a ConcentrationResult.
func (c *ConcentrationChecker) Check(positions []Position) ConcentrationResult {
	exposure := make(map[string]float64)
	var exceeded bool

	for _, p := range positions {
		exposure[p.Category] += p.Value
	}

	for _, v := range exposure {
		if v > c.threshold {
			exceeded = true
			break
		}
	}

	return ConcentrationResult{
		Threshold: c.threshold,
		Exposure:  exposure,
		Exceeded:  exceeded,
	}
}

// ExceededByCategory returns true if the exposure for the specified category
// exceeds the threshold.
func (c *ConcentrationChecker) ExceededByCategory(category string, exposure map[string]float64) bool {
	v, ok := exposure[category]
	if !ok {
		return false
	}
	return v > c.threshold
}
