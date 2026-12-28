package strategy

// DepthPoint represents a single entry in a market depth snapshot.
// Price is in quote currency units, Size is quantity available at that price.
// Only positive values are considered valid; zero or negative sizes are ignored
// by the liquidity detection algorithm.
//
// The struct mirrors minimal information required for offline simulation
// of liquidity changes.
type KRAC067DepthPoint struct {
	Price float64
	Size  float64
}

// LiquiditySnapshot is an ordered slice of DepthPoint, typically top N levels.
// The order is from best to worst price. The slice may contain any number of
// points but each must be unique in price value.
type KRAC067LiquiditySnapshot []KRAC067DepthPoint

// DetectLiquidityDrop compares two sequential snapshots, prev and curr, and
// reports true if the available liquidity in curr is significantly lower than
// that in prev according to the supplied threshold.
//
// The comparison is performed on the sum of sizes over the entire slice.
// A snapshot with zero or negative sizes contributes zero to the sum.
// If either snapshot is nil or empty, false is returned as no drop can be
// asserted.
//
// threshold is a value in (0,1] representing the minimum relative size
// required to avoid a drop. For example, a threshold of 0.5 requires that
// curr should have at least 50% of the liquidity of prev to be considered
// unchanged.
//
// Example:
//
//	prev = [{0.95, 10}, {0.96, 10}]
//	curr = [{0.95, 4}, {0.96, 4}]
//	DetectLiquidityDrop(prev, curr, 0.5) -> true  (80% drop)
//
// The function is deterministic and pure.
func KRAC067DetectLiquidityDrop(prev, curr KRAC067LiquiditySnapshot, threshold float64) bool {
	if len(prev) == 0 || len(curr) == 0 {
		return false
	}
	if threshold <= 0 || threshold > 1 {
		return false
	}
	prevSum := 0.0
	for _, pt := range prev {
		if pt.Size > 0 {
			prevSum += pt.Size
		}
	}
	currSum := 0.0
	for _, pt := range curr {
		if pt.Size > 0 {
			currSum += pt.Size
		}
	}
	if prevSum == 0 {
		return false
	}
	return currSum < prevSum*threshold
}
