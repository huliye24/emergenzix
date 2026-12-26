package strategy

import (
	"math"
	"strings"
)

// CausalSwitchCase is a single frozen offline hypothesis (#330), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// The regime was known before the return window. Both candidate returns include costs in the same units.
type CausalSwitchCase struct {
	Snapshot                                                          string
	FrozenAt, Available, AsOf                                         int64
	Known                                                             bool
	Strength, Threshold, TrendNet, ReversionNet, LabelAt, WindowStart float64
}
type CausalSwitchResult struct {
	SwitchNet, FixedNet float64
	Trend               bool
}

func (x CausalSwitchCase) Evaluate() (CausalSwitchResult, bool) {
	var r CausalSwitchResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Strength, x.Threshold, x.TrendNet, x.ReversionNet, x.LabelAt, x.WindowStart} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Strength < 0 || x.Threshold <= 0 || x.LabelAt < 1 || x.LabelAt > float64(x.FrozenAt) || x.LabelAt >= x.WindowStart || x.WindowStart > float64(x.Available) {
		return r, false
	}
	r.Trend = x.Strength >= x.Threshold
	r.FixedNet = x.TrendNet
	r.SwitchNet = x.ReversionNet
	if r.Trend {
		r.SwitchNet = x.TrendNet
	}
	return r, true
}
