package strategy

import (
	"math"
	"strings"
)

// LeverageDriftCase is a single frozen offline hypothesis (#420), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Exposure and marked equity are quote units. The fixed alternative caps gross exposure. Contraction never increases it.
type LeverageDriftCase struct {
	Snapshot                                                      string
	FrozenAt, Available, AsOf                                     int64
	Known                                                         bool
	Initial, Exposure, EquityBefore, EquityAfter, Limit, Fraction float64
}
type LeverageDriftResult struct{ Before, Unconstrained, Fixed, Contracted float64 }

func (x LeverageDriftCase) Evaluate() (LeverageDriftResult, bool) {
	var r LeverageDriftResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Initial, x.Exposure, x.EquityBefore, x.EquityAfter, x.Limit, x.Fraction} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Initial < 0 || x.Exposure < 0 || x.EquityBefore < 1e-12 || x.EquityAfter < 1e-12 || x.Limit <= 0 || x.Fraction < 0 || x.Fraction > 1 {
		return r, false
	}
	r.Before = x.Initial / x.EquityBefore
	r.Unconstrained = x.Exposure / x.EquityAfter
	r.Fixed = math.Min(x.Limit, r.Unconstrained)
	r.Contracted = r.Fixed * x.Fraction
	return r, true
}
