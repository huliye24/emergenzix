package strategy

import (
	"math"
	"sort"
)

// ComputePercentile computes the percentile value from a slice of float64.
// percentile is expressed as a percentage (0-100). The function returns the
// value at the given percentile using a nearest-rank method with rounding.
// The input slice is sorted in place to avoid additional allocations.
//
// If the slice is empty the function returns 0.
func ComputePercentile(series []float64, percentile float64) float64 {
	if len(series) == 0 {
		return 0
	}
	if percentile <= 0 {
		return series[0]
	}
	if percentile >= 100 {
		return series[len(series)-1]
	}

	sort.Float64s(series)
	idx := int(math.Round(percentile / 100 * float64(len(series)-1)))
	if idx < 0 {
		idx = 0
	}
	if idx >= len(series) {
		idx = len(series) - 1
	}
	return series[idx]
}

// MarketPanicThreshold returns the threshold at the given percentile of
// absolute daily price changes. It accepts a slice of signed price changes
// (e.g., log returns) and returns the threshold computed from the
// absolute value of those changes.
func MarketPanicThreshold(changes []float64, percentile float64) float64 {
	absSeries := make([]float64, len(changes))
	for i, v := range changes {
		if v < 0 {
			absSeries[i] = -v
		} else {
			absSeries[i] = v
		}
	}
	return ComputePercentile(absSeries, percentile)
}
