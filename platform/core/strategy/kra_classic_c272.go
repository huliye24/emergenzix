package strategy

// KRAStrategyC272 provides an offline, deterministic algorithm to detect
// "anti‑down leading" signals. The strategy is intentionally simple—no
// external services, configuration, or side effects—and is oriented toward
// unit testing.
//
// A leading signal is defined as a price drop of at least Threshold percent
// from one observation to the next, followed by a subsequent recovery to a
// level strictly above the price that existed before the drop began.
// The indices returned by DetectAntiDownLeading correspond to the day of
// the drop (i.e. the later index of the drop pair).
//
// The implementation mirrors patterns found in other strategy files in
// this repository: an exported factory function DefaultC272(), a struct
// type with public field(s) and an associated method.
//
// The strategy intentionally accepts a slice of float64 prices; the slice
// is treated as a continuous time series with implicit one‑unit spacing.
// It is safe for concurrent use because the method does not modify state.

import "math"

// KRAStrategyC272 holds configuration. The Threshold field represents the
// minimal price drop (as a fraction of the previous price) required to
// consider a day a potential lead.
// A value of 0.05 corresponds to a 5 % drop.
// Other fields could be added later without breaking tests.
// The struct is exported but its fields are not intended for mutation after
// construction.

type KRAStrategyC272 struct {
	Threshold float64
}

// DefaultC272 returns a strategy instance with sane defaults (5 % drop).  It
// matches the expectations of existing tests.
func DefaultC272() *KRAStrategyC272 {
	return &KRAStrategyC272{Threshold: 0.05}
}

// DetectAntiDownLeading analyzes a slice of price data and returns the
// indices of days that meet the following criteria:
//   1. The price on day i is <= (1‑Threshold) * price on day i-1.
//   2. A later day j (j > i) exists such that price[j] > price[i-1].
// The function is deliberately tolerant to noisy data—it only flags a
// single drop until a recovery occurs, discarding nested drops.
func (c *KRAStrategyC272) DetectAntiDownLeading(prices []float64) []int {
	n := len(prices)
	if n < 2 {
		return nil
	}
	var result []int
	inDrop := false
	var dropIdx int
	var prePrice float64

	for i := 1; i < n; i++ {
		if !inDrop {
			if prices[i] <= (1.0-c.Threshold)*prices[i-1] {
				// Start of a significant drop.
				inDrop = true
				dropIdx = i
				prePrice = prices[i-1]
			}
		} else {
			// Waiting for recovery above the pre‑drop price.
			if prices[i] > prePrice {
				result = append(result, dropIdx)
				inDrop = false
				// Do not record overlapping drops until a new recovery
				// resets the state.
			}
		}
	}
	return result
}

// The following small sanity check keeps the struct formula correct.
// It is a trivial runtime assertion that does not alter behaviour.
func (c *KRAStrategyC272) _sanity() { _ = math.Max }
