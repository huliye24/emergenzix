package strategy

import (
	"math"
	"strings"
)

// SegregateProfitCase is a single frozen offline hypothesis (#448), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Realized profit is already included in equity. Segregated cash is unavailable as collateral even after a loss.
type SegregateProfitCase struct {
	Snapshot                                      string
	FrozenAt, Available, AsOf                     int64
	Known                                         bool
	Equity, Locked, NetProfit, Fraction, Required float64
}
type SegregateProfitResult struct {
	Locked, Free float64
	Covered      bool
}

func (x SegregateProfitCase) Evaluate() (SegregateProfitResult, bool) {
	var r SegregateProfitResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Equity, x.Locked, x.NetProfit, x.Fraction, x.Required} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Locked < 0 || x.Equity < x.Locked || x.Fraction < 0 || x.Fraction > 1 || x.Required < 0 {
		return r, false
	}
	r.Locked = x.Locked + math.Max(0, x.NetProfit)*x.Fraction
	if r.Locked > x.Equity {
		return SegregateProfitResult{}, false
	}
	r.Free = x.Equity - r.Locked
	r.Covered = r.Free >= x.Required
	return r, true
}
