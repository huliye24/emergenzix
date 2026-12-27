package strategy

// KraC162 implements a simple consolidation confirmation after a sharp price drop.
// The logic identifies a crash of at least 10%% relative to the previous bar and
// then checks whether the most recent price has recovered to at least 95%% of the
// maximum observed price in the series. This is a deterministic, offline
// diagnostic that can be used as a basis for further strategy logic.
//
// The package is intentionally lightweight and makes no external service or
// network calls.  It is suitable for unit testing with synthetic data.

// KraC162 is a marker type – methods are attached directly for clarity.
// It can also be instantiated for future extensions.

type KRAC162KraC162 struct{}

// Check inspects a slice of closing prices.  The slice must contain at least
// two elements; the function returns false for empty or single‑element slices.
// The algorithm is:
//  1. Detect if any adjacent pair represents a drop of 10%% or more.
//  2. If no such drop exists, the series is not considered a crash.
//  3. If a drop exists, the series is deemed consolidated if the latest
//     price is at least 95%% of the maximum price seen anywhere in the slice.
func (k *KRAC162KraC162) Check(prices []float64) bool {
	if len(prices) < 2 {
		return false
	}
	max := prices[0]
	crash := false
	for i := 1; i < len(prices); i++ {
		if prices[i] > max {
			max = prices[i]
		}
		// percent drop from previous to current
		prev := prices[i-1]
		if prev > 0 && (prev-prices[i]) >= 0.10*prev {
			crash = true
		}
	}
	if !crash {
		return false
	}
	last := prices[len(prices)-1]
	if last >= 0.95*max {
		return true
	}
	return false
}
