package historical

import (
	"errors"
)

// LayerResult holds analysis for a single price band (except the first). The first band has no delta.
type ME19LayerResult struct {
	Price      float64
	Cumulative float64
	Diff       float64
	Density    float64 // capacity per basis point (bps), defined as Diff / deltaPrice * 10000
	Slope      float64 // change in Diff; for this simple implementation same as Diff
	IsZero     bool
	IsMissing  bool
}

// AnalyzeDepthCurve analyzes a cumulative depth curve given sorted increasing price bands
// and corresponding monotonic non-negative cumulative quantities.
// It validates inputs, computes diff, density, slope and flags zero layers.
// Returns a slice of LayerResult of length len(prices)-1, or an error.
func ME19AnalyzeDepthCurve(prices []float64, cumulative []float64) ([]ME19LayerResult, error) {
	n := len(prices)
	if n == 0 || len(cumulative) == 0 {
		return nil, errors.New("price and cumulative slices must be non-empty")
	}
	if n != len(cumulative) {
		return nil, errors.New("price and cumulative slices must have same length")
	}
	// Validate monotonicity and non-negative cumulative
	for i := 1; i < n; i++ {
		if cumulative[i] < cumulative[i-1] {
			return nil, errors.New("cumulative quantities must be non-decreasing")
		}
		if prices[i] <= prices[i-1] {
			return nil, errors.New("price bands must be strictly increasing")
		}
	}
	results := make([]ME19LayerResult, 0, n-1)
	for i := 1; i < n; i++ {
		deltaPrice := prices[i] - prices[i-1]
		diff := cumulative[i] - cumulative[i-1]
		density := 0.0
		if deltaPrice != 0 {
			density = diff / deltaPrice * 10000
		}
		result := ME19LayerResult{
			Price:      prices[i],
			Cumulative: cumulative[i],
			Diff:       diff,
			Density:    density,
			Slope:      diff, // simple placeholder
			IsZero:     diff == 0,
			IsMissing:  false,
		}
		results = append(results, result)
	}
	return results, nil
}
