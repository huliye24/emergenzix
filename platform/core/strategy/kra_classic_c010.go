package strategy

import (
	"math"
	"strings"
)

// ValueMomentumCase is a single frozen offline hypothesis (#322), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Caller supplies a verified point-in-time fundamental yield z-score, same-universe momentum z-score and frozen weight.
type ValueMomentumCase struct {
	Snapshot                            string
	FrozenAt, Available, AsOf           int64
	Known                               bool
	YieldZ, MomentumZ, Weight, Verified float64
}
type ValueMomentumResult struct{ Blend, MomentumOnly float64 }

func (x ValueMomentumCase) Evaluate() (ValueMomentumResult, bool) {
	var r ValueMomentumResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.YieldZ, x.MomentumZ, x.Weight, x.Verified} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Weight < 0 || x.Weight > 1 || x.Verified != 1 {
		return r, false
	}
	r.MomentumOnly = x.MomentumZ
	r.Blend = x.Weight*x.YieldZ + (1-x.Weight)*x.MomentumZ
	return r, true
}
