package strategy

import (
	"math"
	"strings"
)

// TailPayoffCase is a single frozen offline hypothesis (#442), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Four consecutive equal-notional cash outcomes. Costs per trade include fees, funding and slippage. Left tail is the observed minimum.
type TailPayoffCase struct {
	Snapshot                  string
	FrozenAt, Available, AsOf int64
	Known                     bool
	A, B, C, D, Cost          float64
}
type TailPayoffResult struct {
	Mean, MaxDrawdown, Worst, WinSum, LossSum float64
	Wins, Losses                              int
}

func (x TailPayoffCase) Evaluate() (TailPayoffResult, bool) {
	var r TailPayoffResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.A, x.B, x.C, x.D, x.Cost} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Cost < 0 {
		return r, false
	}
	level, peak := 0., 0.
	for i, g := range []float64{x.A, x.B, x.C, x.D} {
		v := g - x.Cost
		level += v
		peak = math.Max(level, peak)
		r.MaxDrawdown = math.Max(r.MaxDrawdown, peak-level)
		if i == 0 || v < r.Worst {
			r.Worst = v
		}
		if v > 0 {
			r.Wins++
			r.WinSum += v
		} else if v < 0 {
			r.Losses++
			r.LossSum += v
		}
	}
	r.Mean = level / 4
	return r, true
}
