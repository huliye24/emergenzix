package strategy

// CoveredCall simulates a classic covered call strategy (KRA C057).
// The strategy owns one unit of the underlying asset and sells a call option on it.
// Only static, deterministic, offline data are used; this file provides a minimal
// implementation suitable for unit tests.
//
// The struct holds:
//  S0      - initial underlying price
//  Path    - sequence of underlying prices over time; only the final price matters for payoff.
//  Strike  - strike price of the sold call
//  Premium - price received for the call (assumed to be paid upfront and non‑dilutive)
//
// The payoff is calculated as:
//   if finalPrice <= Strike:  Profit = (finalPrice + Premium) - S0
//   else:                    Profit = (Strike + Premium) - S0
// which is equivalent to (min(finalPrice, Strike) + Premium) - S0.
//
// This implementation intentionally keeps the API small to illustrate the concept
// and to satisfy the unit test requirements.

func KRAC057min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

// CoveredCall represents an offline covered call simulation.
// All fields are exported for convenience in test definitions.
// It deliberately does not expose any external dependencies.
//
// Example usage:
//   cc := CoveredCall{S0: 100, Path: []float64{108,112,117}, Strike: 110, Premium: 4}
//   pnl := cc.PnL() // returns 14
//
// NOTE: For unit testing, only the final element of Path is used.

type KRAC057CoveredCall struct {
	S0      float64
	Path    []float64
	Strike  float64
	Premium float64
}

// PnL returns the profit or loss of the covered call strategy based on the final price
// in the Path slice. If Path is empty, PnL returns zero. The function does not
// perform bounds checks beyond the simple empty slice guard.
func (c KRAC057CoveredCall) PnL() float64 {
	if len(c.Path) == 0 {
		return 0
	}
	final := c.Path[len(c.Path)-1]
	return KRAC057min(final, c.Strike) + c.Premium - c.S0
}
