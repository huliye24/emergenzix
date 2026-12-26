package strategy

import (
	"math"
	"strings"
)

// PriorRangeBreakCase is a single frozen offline hypothesis (#467), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Frozen prior range times a caller coefficient around the open. Compare a separate fixed volatility width. Conflicting extremes stay ambiguous.
type PriorRangeBreakCase struct {
	Snapshot                                                       string
	FrozenAt, Available, AsOf                                      int64
	Known                                                          bool
	PriorHigh, PriorLow, Open, Fraction, High, Low, BenchmarkWidth float64
}
type PriorRangeBreakResult struct {
	Upper, Lower                               float64
	Up, Down, Conflict, ControlUp, ControlDown bool
}

func (x PriorRangeBreakCase) Evaluate() (PriorRangeBreakResult, bool) {
	var r PriorRangeBreakResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.PriorHigh, x.PriorLow, x.Open, x.Fraction, x.High, x.Low, x.BenchmarkWidth} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.PriorLow <= 0 || x.PriorHigh <= x.PriorLow || x.Open <= 0 || x.Fraction <= 0 || x.High < x.Open || x.Low > x.Open || x.Low <= 0 || x.BenchmarkWidth <= 0 {
		return r, false
	}
	w := (x.PriorHigh - x.PriorLow) * x.Fraction
	r.Upper = x.Open + w
	r.Lower = x.Open - w
	r.Up = x.High >= r.Upper
	r.Down = x.Low <= r.Lower
	r.Conflict = r.Up && r.Down
	r.ControlUp = x.High >= x.Open+x.BenchmarkWidth
	r.ControlDown = x.Low <= x.Open-x.BenchmarkWidth
	return r, true
}
