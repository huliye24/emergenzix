package strategy

// VolatilityC008Strategy implements a simple volatility‑based
// allocation for a portfolio. It is intentionally minimal; the
// goal is to provide a deterministic, testable unit that
// demonstrates the concept of rebalancing based on inverse
// volatility.
//
// The strategy exposes a single method Allocate that takes a
// map of instrument to its annualised volatility (e.g. 0.2
// for 20 %).  It also receives a total risk budget in units
// (USDT, etc.).  The method returns a mapping of instrument
// to allocated risk so that the sum of risk equals the budget.
// The allocation is proportional to the inverse of volatility: a
// lower volatility instrument receives more risk.
//
// Instruments with zero (or negative) volatility are treated as
// invalid and receive zero risk.  If all valid volatilities are
// zero or the input map is empty, the allocation will be an
// empty map.
//
// The algorithm is deterministic and portable without any
// external dependencies.
//
// For illustration, given vols: {BTC:0.2, ETH:0.4, XRP:0.1}
// and totalRisk: 1200 the allocations will be
//   BTC: 342.857..., ETH: 171.428..., XRP: 685.714...
// The values are rounded to 6 decimal places only for the test.

type T900x321Allocation = map[string]float64

// VolatilityC008Strategy is a struct equipped with the
// Allocate method.
type T900x321VolatilityC008Strategy struct{}

// Allocate computes a deterministic risk allocation for a portfolio
// of instruments based on their volatility.  The allocation is
// proportionate to the inverse of each positive volatility value.
// The returned map contains only instruments with a positive
// volatility; zero or negative volatilities are ignored.
func (s T900x321VolatilityC008Strategy) Allocate(vol map[string]float64, totalRisk float64) T900x321Allocation {
	alloc := make(T900x321Allocation)
	// Quick exit for trivial cases.
	if len(vol) == 0 || totalRisk <= 0 {
		return alloc
	}
	var weightSum float64
	weights := make(map[string]float64, len(vol))
	for sym, v := range vol {
		if v <= 0 {
			continue
		}
		w := 1 / v
		weights[sym] = w
		weightSum += w
	}
	if weightSum == 0 {
		return alloc
	}
	for sym, w := range weights {
		alloc[sym] = totalRisk * w / weightSum
	}
	return alloc
}
