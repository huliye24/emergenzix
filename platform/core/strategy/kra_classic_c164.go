package strategy

import (
	"math"
	"strings"
)

// StagedBudgetCase is a single frozen offline hypothesis (#476), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Two equal risk tranches versus full initial budget. Returns per risk unit include all costs. Second tranche requires non-losing confirmation.
type StagedBudgetCase struct {
	Snapshot                         string
	FrozenAt, Available, AsOf        int64
	Known                            bool
	Risk, FirstMove, Confirmed, Rest float64
}
type StagedBudgetResult struct{ Single, Staged, Deployed float64 }

func (x StagedBudgetCase) Evaluate() (StagedBudgetResult, bool) {
	var r StagedBudgetResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Risk, x.FirstMove, x.Confirmed, x.Rest} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Risk <= 0 || x.Confirmed != 0 && x.Confirmed != 1 {
		return r, false
	}
	r.Single = x.Risk * (x.FirstMove + x.Rest)
	r.Deployed = x.Risk / 2
	if x.FirstMove >= 0 && x.Confirmed == 1 {
		r.Deployed = x.Risk
	}
	r.Staged = x.Risk*x.FirstMove/2 + r.Deployed*x.Rest
	return r, true
}
