package strategy

import (
	"math"
	"strings"
)

// OpeningRangeCase is a single frozen offline hypothesis (#327), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Daily UTC session starts at midnight. Range ends before breakout. Price units per unit traded, all-in round trip cost.
type OpeningRangeCase struct {
	Snapshot                               string
	FrozenAt, Available, AsOf              int64
	Known                                  bool
	RangeEnd, High, Low, Open, Close, Cost float64
}
type OpeningRangeResult struct {
	Breakout, Gap bool
	NetIfFilled   float64
}

func (x OpeningRangeCase) Evaluate() (OpeningRangeResult, bool) {
	var r OpeningRangeResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.RangeEnd, x.High, x.Low, x.Open, x.Close, x.Cost} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.RangeEnd < 1 || x.RangeEnd >= 86400 || x.RangeEnd != math.Trunc(x.RangeEnd) || x.RangeEnd > float64(x.FrozenAt%86400) || x.FrozenAt/86400 != x.Available/86400 || x.FrozenAt >= x.Available || x.High <= x.Low || x.Low <= 0 || x.Open <= 0 || x.Close <= 0 || x.Cost < 0 {
		return r, false
	}
	r.Gap = x.Open > x.High
	r.Breakout = x.Close > x.High
	if r.Breakout || r.Gap {
		r.NetIfFilled = x.Close - math.Max(x.Open, x.High) - x.Cost
	}
	return r, true
}
