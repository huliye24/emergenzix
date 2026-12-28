package strategy

// KRAClassicC096Strategy implements the KRA C096 logic for evaluating profit
// drawdown distributions from a slice of equity values. It is intentionally
// simple, deterministic and self‑contained so it can be used in offline
// diagnostic tests.
//
// Usage:
//   strat := NewKRAClassicC096Strategy()
//   result := strat.Evaluate([]float64{100, 120, 110, 140, 130})
//
// The Evaluate method walks the slice, keeping track of the running maximum
// equity (maxFloat) and the final equity.  The drawdown is the difference
// between the running maximum and the final equity.  In case the equity
// starts at zero the logic still works.  Empty input results in zeroed
// metrics.

import "math"

// C096Result holds the computed metrics for a single run.
// All values are expressed in the same units as the input equity.
type KRAC096C096Result struct {
	Initial     float64 // equity at start of the run
	MaxProfit   float64 // highest equity value reached during the run
	Final       float64 // equity at the end of the run
	Drawdown    float64 // MaxProfit – Final
	DrawdownRel float64 // Drawdown / MaxProfit
	// ExtremeFailure indicates whether the final equity fell below zero
	ExtremeFailure bool
}

// KRAClassicC096Strategy is a thin wrapper around the evaluation logic.  It
// exists so that the API mirrors other strategy types in the codebase.
// No internal state is needed for this implementation.
type KRAC096KRAClassicC096Strategy struct{}

// NewKRAClassicC096Strategy constructs a fresh strategy instance.
func KRAC096NewKRAClassicC096Strategy() *KRAC096KRAClassicC096Strategy {
	return &KRAC096KRAClassicC096Strategy{}
}

// Evaluate processes the given equity trajectory and returns a C096Result.
// The slice must be in chronological order.
func (k *KRAC096KRAClassicC096Strategy) Evaluate(equity []float64) KRAC096C096Result {
	if len(equity) == 0 {
		return KRAC096C096Result{}
	}
	res := KRAC096C096Result{Initial: equity[0]}
	maxProfit := equity[0]
	for _, v := range equity {
		if v > maxProfit {
			maxProfit = v
		}
	}
	res.MaxProfit = maxProfit
	res.Final = equity[len(equity)-1]
	res.Drawdown = maxProfit - res.Final
	if maxProfit != 0 {
		res.DrawdownRel = res.Drawdown / maxProfit
	} else {
		res.DrawdownRel = math.NaN()
	}
	res.ExtremeFailure = res.Final < 0
	return res
}
