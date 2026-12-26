package strategy

import (
	"math"
	"strings"
)

// RebalanceDriftCase is a single frozen offline hypothesis (#370), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Unlevered fractions. Turnover is single-leg absolute change. Returns and fees are fractions of starting wealth.
type RebalanceDriftCase struct {
	Snapshot                                             string
	FrozenAt, Available, AsOf                            int64
	Known                                                bool
	Held, Target, Band, Calendar, ForwardReturn, FeeRate float64
}
type RebalanceDriftResult struct{ ScheduledTurn, DriftTurn, ScheduledNet, DriftNet float64 }

func (x RebalanceDriftCase) Evaluate() (RebalanceDriftResult, bool) {
	var r RebalanceDriftResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Held, x.Target, x.Band, x.Calendar, x.ForwardReturn, x.FeeRate} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Held < 0 || x.Held > 1 || x.Target < 0 || x.Target > 1 || x.Band <= 0 || x.Band > 1 || x.Calendar != 0 && x.Calendar != 1 || x.FeeRate < 0 || x.ForwardReturn < -1 {
		return r, false
	}
	delta := x.Target - x.Held
	r.ScheduledTurn = math.Abs(delta) * x.Calendar
	w := x.Held
	if math.Abs(delta) >= x.Band {
		r.DriftTurn = math.Abs(delta)
		w = x.Target
	}
	r.ScheduledNet = (x.Held+x.Calendar*delta)*x.ForwardReturn - r.ScheduledTurn*x.FeeRate
	r.DriftNet = w*x.ForwardReturn - r.DriftTurn*x.FeeRate
	return r, true
}
