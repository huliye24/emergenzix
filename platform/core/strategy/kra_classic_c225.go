package strategy

import "math"

// TradeEntry represents a price point in a simulated trade series.
type TradeEntry struct {
	Price float64
}

// C225Result captures diagnostics for the Classic C225 strategy.
// MaxDrawdown is the highest observed drawdown relative to a prior peak.
// ForcedLiquidation indicates whether the simulated position would have
// been forced closed based on a 50% drawdown threshold.
//
// The struct is immutable after creation.
type C225Result struct {
	MaxDrawdown       float64
	ForcedLiquidation bool
}

// SimulateC225 evaluates a sequence of trade prices and returns diagnostic
// information. It operates deterministically on the input slice.
//
// The algorithm tracks the peak price seen so far. For each price point the
// drawdown is calculated as (peak - current) / peak. The largest drawdown
// observed determines MaxDrawdown. If MaxDrawdown is greater than or equal to
// 0.5 (50%), ForcedLiquidation is set to true.
func SimulateC225(prices []TradeEntry) C225Result {
	const liquidationThreshold = 0.5

	if len(prices) == 0 {
		return C225Result{0, false}
	}

	peak := prices[0].Price
	maxDD := 0.0

	for _, e := range prices {
		if e.Price > peak {
			peak = e.Price
		}
		// avoid division by zero – peak is guaranteed >0 if price positive
		currentDD := math.Abs((peak - e.Price) / peak)
		if currentDD > maxDD {
			maxDD = currentDD
		}
	}

	forced := maxDD >= liquidationThreshold
	return C225Result{maxDD, forced}
}
