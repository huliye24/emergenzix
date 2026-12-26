package strategy

import (
	"math"
	"strings"
)

// LagPairCase is a single frozen offline hypothesis (#353), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// The snapshot identifies a synchronized pair. Lead is the actual publication time, never an exchange timestamp substituted for it.
type LagPairCase struct {
	Snapshot                                                    string
	FrozenAt, Available, AsOf                                   int64
	Known                                                       bool
	Lead, Lag, TargetStart, TargetEnd, LeadReturn, TargetReturn float64
}
type LagPairResult struct {
	Product float64
	Agrees  bool
}

func (x LagPairCase) Evaluate() (LagPairResult, bool) {
	var r LagPairResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Lead, x.Lag, x.TargetStart, x.TargetEnd, x.LeadReturn, x.TargetReturn} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Lead < 1 || x.Lag <= 0 || x.Lead+x.Lag != x.TargetStart || x.Lead > float64(x.FrozenAt) || x.TargetEnd < x.TargetStart || x.TargetEnd > float64(x.Available) {
		return r, false
	}
	r.Product = x.LeadReturn * x.TargetReturn
	r.Agrees = r.Product > 0
	return r, true
}
