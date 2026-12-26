package strategy

import (
	"math"
	"strings"
)

// RelativeStrengthCase is a single frozen offline hypothesis (#436), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Frozen member and benchmark prices. Volatility is population SD of three closed fractional returns. Liquidity is quote volume.
type RelativeStrengthCase struct {
	Snapshot                                                             string
	FrozenAt, Available, AsOf                                            int64
	Known                                                                bool
	Start, End, IndexStart, IndexEnd, A, B, C, Volume, Minimum, MemberAt float64
}
type RelativeStrengthResult struct {
	Excess, Volatility float64
	Liquid             bool
}

func (x RelativeStrengthCase) Evaluate() (RelativeStrengthResult, bool) {
	var r RelativeStrengthResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Start, x.End, x.IndexStart, x.IndexEnd, x.A, x.B, x.C, x.Volume, x.Minimum, x.MemberAt} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Start < 1e-12 || x.IndexStart < 1e-12 || x.End <= 0 || x.IndexEnd <= 0 || x.Minimum <= 0 || x.Volume < 0 || x.MemberAt <= 0 || x.MemberAt > float64(x.FrozenAt) {
		return r, false
	}
	r.Excess = x.End/x.Start - x.IndexEnd/x.IndexStart
	m := (x.A + x.B + x.C) / 3
	r.Volatility = math.Sqrt(((x.A-m)*(x.A-m) + (x.B-m)*(x.B-m) + (x.C-m)*(x.C-m)) / 3)
	r.Liquid = x.Volume >= x.Minimum
	return r, true
}
