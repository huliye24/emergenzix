package strategy

// KRAClassicC128 implements a simple down‑trend rebound short candidate
// strategy.  It analyses a sequence of historical prices and determines
// whether the latest price represents a rebound after a preceding down
// trend.  The strategy is intentionally lightweight and deterministic so it
// can be used in offline diagnostics and unit tests.
//
// The implementation follows the naming convention used elsewhere in the
// repository (prefix kataClassic (KRA) and identifier C128).
//
// The decision engine exposes three methods:
//   * Evaluate returns whether the current price set satisfies the
//     down‑trend‑rebound pattern.
//   * NextPlan provides a deterministic string describing the intended
//     short signal.
//   * ReasonForRejection explains why Evaluate returned false.
//
// The logic is:
//   1. At least 3 data points are required to infer a trend.
//   2. Prior to the last candle the prices must be strictly decreasing.
//   3. The final candle must be higher than its predecessor.
//   4. The rebound magnitude must exceed a configurable minimal %.
//
// The struct holds the raw price history and any configuration.
import (
	"fmt"
)

// KRAClassicC128 holds the price data and configuration.
type KRAC128KRAClassicC128 struct {
	// Prices are chronological, oldest first.
	Prices []float64
	// MinReboundPct is the minimal percent rebound required.
	MinReboundPct float64
}

// NewKRAClassicC128 constructs a new instance with the given price data.
// The default MinReboundPct is 1%.
func KRAC128NewKRAClassicC128(prices []float64) *KRAC128KRAClassicC128 {
	return &KRAC128KRAClassicC128{Prices: prices, MinReboundPct: 1.0}
}

// Evaluate returns true if the price history matches the down‑trend
// rebound short‑candidate pattern.
func (k *KRAC128KRAClassicC128) Evaluate() bool {
	p := k.Prices
	if len(p) < 3 {
		return false
	}
	// Check strict down trend up to the penultimate candle.
	for i := 0; i < len(p)-2; i++ {
		if p[i] <= p[i+1] {
			return false
		}
	}
	// Rebound in the last candle
	if p[len(p)-1] <= p[len(p)-2] {
		return false
	}
	// Compute rebound percent
	pct := (p[len(p)-1] - p[len(p)-2]) / p[len(p)-2] * 100
	if pct < k.MinReboundPct {
		return false
	}
	return true
}

// NextPlan returns a deterministic description of the short signal when
// Evaluate is true.  It is intentionally simple so that tests can assert
// on the value.
func (k *KRAC128KRAClassicC128) NextPlan() string {
	if !k.Evaluate() {
		return "no short signal"
	}
	return fmt.Sprintf("short at %.2f", k.Prices[len(k.Prices)-1])
}

// ReasonForRejection explains why Evaluate returned false.
func (k *KRAC128KRAClassicC128) ReasonForRejection() string {
	p := k.Prices
	if len(p) < 3 {
		return "insufficient data"
	}
	for i := 0; i < len(p)-2; i++ {
		if p[i] <= p[i+1] {
			return "price not strictly decreasing"
		}
	}
	if p[len(p)-1] <= p[len(p)-2] {
		return "no rebound in last candle"
	}
	pct := (p[len(p)-1] - p[len(p)-2]) / p[len(p)-2] * 100
	if pct < k.MinReboundPct {
		return fmt.Sprintf("rebound %.1f%% below threshold %.1f%%", pct, k.MinReboundPct)
	}
	return "unknown"
}

// End of file
