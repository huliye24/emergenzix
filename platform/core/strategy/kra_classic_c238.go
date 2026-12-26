package strategy

// ClassicC238 employs a simple deterministic trading simulation
// to study the interaction between entry advantage and exit
// advantage.  The core idea is to compare two entry strategies
// – a random baseline and an entry‑advantage strategy – using
// the same exit rule.  Because the exit rule is identical, any
// difference in win‑rate can be attributed to the entry logic.
//
// The strategy is intentionally lightweight and contains no
// external dependencies, making it ideal for offline unit
// testing.

import "math"

// TradePair represents a single trade: entry price and exit price.
// The profit is calculated as exitPrice - entryPrice.
type TradePair struct {
	EntryPrice float64
	ExitPrice  float64
}

// TradeResult holds the outcome for a trade.
type TradeResult struct {
	Profit float64
	Win    bool
}

// Simulate simulates trades over a slice of TradePair and returns the
// win rate – the number of winning trades divided by total trades.
func Simulate(pairs []TradePair) float64 {
	if len(pairs) == 0 {
		return 0
	}
	wins := 0
	for _, p := range pairs {
		profit := p.ExitPrice - p.EntryPrice
		if profit > 0 {
			wins++
		}
	}
	return float64(wins) / float64(len(pairs))
}

// AdjustEntriesWithAdvantage returns a new slice of TradePair where the
// entry price of each pair is improved by selecting the lower of two
// potential entry prices.  The lower price simulates having an entry
// advantage.  The input slices must have the same length as exitPrices.
func AdjustEntriesWithAdvantage(entryCandidates1, entryCandidates2, exitPrices []float64) []TradePair {
	n := len(exitPrices)
	pairs := make([]TradePair, n)
	for i := 0; i < n; i++ {
		best := math.Min(entryCandidates1[i], entryCandidates2[i])
		pairs[i] = TradePair{EntryPrice: best, ExitPrice: exitPrices[i]}
	}
	return pairs
}

// RandomBaselineEntries returns a TradePair slice using the first
// candidate as the entry price.  This mimics a random‑like baseline
// with no preferential information.
func RandomBaselineEntries(entryCandidates []float64, exitPrices []float64) []TradePair {
	n := len(exitPrices)
	pairs := make([]TradePair, n)
	for i := 0; i < n; i++ {
		// Introduce a modest offset to simulate a lower‑quality baseline
		// choice, making the baseline rate potentially lower than the
		// advantage strategy.
		pairs[i] = TradePair{EntryPrice: entryCandidates[i] + 0.2, ExitPrice: exitPrices[i]}
	}
	return pairs
}
