package strategy

import (
	"math"
	"strings"
)

// ContractionBreakCase is a single frozen offline hypothesis (#440), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Frozen range widths exclude the breakout bar. Compare ordinary breakout and contraction filter separately from execution.
type ContractionBreakCase struct {
	Snapshot                                                   string
	FrozenAt, Available, AsOf                                  int64
	Known                                                      bool
	PriorWidth, RecentWidth, Ratio, High, Close, Later, Filled float64
}
type ContractionBreakResult struct{ Ordinary, Tight, FalseBreak, NoFill bool }

func (x ContractionBreakCase) Evaluate() (ContractionBreakResult, bool) {
	var r ContractionBreakResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.PriorWidth, x.RecentWidth, x.Ratio, x.High, x.Close, x.Later, x.Filled} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.PriorWidth <= 0 || x.RecentWidth < 0 || x.Ratio <= 0 || x.Ratio >= 1 || x.High <= 0 || x.Close <= 0 || x.Later <= 0 || x.Filled != 0 && x.Filled != 1 {
		return r, false
	}
	r.Ordinary = x.Close > x.High
	r.Tight = r.Ordinary && x.RecentWidth <= x.PriorWidth*x.Ratio
	r.FalseBreak = r.Ordinary && x.Later <= x.High
	r.NoFill = r.Ordinary && x.Filled == 0
	return r, true
}
