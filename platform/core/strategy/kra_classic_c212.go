package strategy

// KRAClassicC212 models a simplified option expiry pressure scenario.
// The struct stores the price, bid/ask spread and a flag indicating whether trades
// were executed.  It is intentionally lightweight for deterministic offline
// diagnostics.

import "math/rand"

// Simulation holds state for a single faux‑expiry block.
// All fields are exported for tests.
//
//  Price – the underlying price in base units.
//  Spread – bid‑ask spread in base units.
//  Executed – true if trade matched; false if no liquidity.
//  Outcome – string describing the simulated outcome ("jump", "ull", "noaction").
//  Risked – amount risked if trade executed.
//
// The fields are kept simple; real systems would use timestamps, depth, etc.
type KRAClassicC212 struct {
	Price    float64
	Spread   float64
	Executed bool
	Outcome  string
	Risked   float64
}

// NewSimulation creates a simulation with the provided price and spread.  The
// outcome is computed deterministically based on simple heuristics to keep the
// tests reproducible.
func NewSimulation(price, spread float64, risk float64) *KRAClassicC212 {
	// Deterministic pseudo‑random decision for whether a trade executes.
	// Use a predictable seed to avoid flakiness.
	rand.Seed(42)
	executed := rand.Float64() < 0.8

	outcome := "noaction"
	if executed {
		// Simple rule: if spread is above threshold, we consider it an inability to trade.
		if spread > 0.05 {
			outcome = "noaction"
		} else {
			// Compute a price jump: +/- 10% of price.
			jump := price * 0.10
			if rand.Float64() < 0.5 {
				price += jump
			} else {
				price -= jump
			}
			outcome = "jump"
		}
	}

	return &KRAClassicC212{
		Price:    price,
		Spread:   spread,
		Executed: executed,
		Outcome:  outcome,
		Risked:   risk,
	}
}
