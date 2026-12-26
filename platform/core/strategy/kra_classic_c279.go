package strategy

import "math"

// C279 is a deterministic helper for evaluating weekly vs daily support resonance.
// It provides pure functions that operate on slices of price data and a tolerance
// parameter. The functions are reference‑type‑free and side‑effect‑less, making
// them suitable for testing and CI.

// GetSupportMin returns the minimal price value from the input slice. An empty
// slice yields 0.0, which callers should treat as an invalid/unknown support.
func GetSupportMin(prices []float64) float64 {
	if len(prices) == 0 {
		return 0.0
	}
	min := prices[0]
	for _, p := range prices {
		if p < min {
			min = p
		}
	}
	return min
}

// Resonance determines whether the weekly support (derived from the weekly
// price slice) and the daily support are "in resonance". Two support levels are
// considered resonant when their absolute difference is less than or equal to
// the specified tolerance relative to the weekly support. The tolerance is
// interpreted as a decimal (e.g., 0.01 for 1%).
//
// Parameters:
//   weekly – slice of weekly price data, typically containing daily lows for
//            each day in the week.
//   daily  – slice of daily price data for a single day.
//   tolerance – relative tolerance expressed as a decimal fraction.
//
// Returns:
//   true if the supports resonate; false otherwise. If either slice is empty
//   or the computed minima are zero, the function returns false.
func Resonance(weekly []float64, daily []float64, tolerance float64) bool {
	w := GetSupportMin(weekly)
	d := GetSupportMin(daily)
	if w == 0.0 || d == 0.0 {
		return false
	}
	if tolerance < 0.0 {
		return false
	}
	diff := math.Abs(w - d)
	return diff <= tolerance*w
}
