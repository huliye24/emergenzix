package strategy

import "math"

// KraClassicC281TradeResult represents a single trade outcome with profit and loss values.
// Profit and Loss are expressed in the same monetary unit (e.g., BTC or USD).
// A KraClassicC281TradeResult may have zero profit or zero loss – both values are allowed.
//
// The struct is deliberately minimal to simplify testing and ensure deterministic
// behavior in offline simulations.
//
// Example:
//  tr := KraClassicC281TradeResult{Profit: 50.0, Loss: 20.0}
//  r := tr.Ratio() // => 2.5
//
// The package conventions favour value semantics: the struct is copied on
// assignment.
//
// No external dependencies are required beyond the standard library.
//
// Author: Codex
// Version: 1.0

// KraClassicC281TradeResult holds the profit and loss amounts for a single trade.
//
// Fields are exported to allow construction in tests.
//
// The Zero value represents a trade of no profit/no loss.
//
// The ratio is defined as Profit / Loss when Loss != 0; otherwise the
// ratio is
//   - positive infinity if Profit > 0
//   - zero if Profit == 0
//   - negative infinity if Profit < 0 (rare but defined for completeness).
//
// Ratio should be interpreted as a multiplicative factor; a ratio >= 1 means
// profit at least cancels loss.
type KraClassicC281TradeResult struct {
	Profit float64
	Loss   float64
}

// Ratio returns the profit‑to‑loss ratio according to the rules described
// above.
func (tr KraClassicC281TradeResult) Ratio() float64 {
	if tr.Loss == 0 {
		if tr.Profit > 0 {
			return math.Inf(1)
		}
		if tr.Profit < 0 {
			return math.Inf(-1)
		}
		return 0
	}
	return tr.Profit / tr.Loss
}

// FilterPnLDistribution returns a new slice containing only trades whose
// profit‑to‑loss ratio is at least minRatio.
//
// The function preserves the original order of trades that satisfy the
// criterion.
//
// Parameters:
//   trades   – slice of KraClassicC281TradeResult to filter.
//   minRatio – minimal allowed ratio. Any trade with Ratio() >= minRatio
//              is retained. The comparison uses the math rules for infinities.
//
// The implementation is O(n) in the number of trades.
func FilterPnLDistribution(trades []KraClassicC281TradeResult, minRatio float64) []KraClassicC281TradeResult {
	var out []KraClassicC281TradeResult
	out = make([]KraClassicC281TradeResult, 0, len(trades))
	for _, tr := range trades {
		if tr.Ratio() >= minRatio {
			out = append(out, tr)
		}
	}
	return out
}

// DistributionStats provides aggregate statistics of a collection of
// TradeResults. This helper is useful for further analysis but is not
// required by the task. It calculates the mean ratio and the count of
// trades.
//
// If the slice is empty, Total is zero and MeanRatio is 0.
//
// The function is pure – no side effects.
func DistributionStats(trades []KraClassicC281TradeResult) (total int, meanRatio float64) {
	total = len(trades)
	if total == 0 {
		return 0, 0
	}
	sum := 0.0
	for _, tr := range trades {
		r := tr.Ratio()
		if math.IsInf(r, 1) {
			// Infinite ratios dominate; the mean is set to Infinity.
			return total, math.Inf(1)
		}
		if math.IsInf(r, -1) {
			// Negative infinite – treat as very small.
			sum += -1e9
		} else {
			sum += r
		}
	}
	meanRatio = sum / float64(total)
	return
}

// ConstructTradeResult is a convenience helper used in tests and
// quick examples. It returns a KraClassicC281TradeResult initialized with the provided
// profit and loss.
func ConstructTradeResult(profit, loss float64) KraClassicC281TradeResult {
	return KraClassicC281TradeResult{Profit: profit, Loss: loss}
}
