package strategy

import (
	"math"
	"strings"
)

// ChainVintageCase is a single frozen offline hypothesis (#393), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Point-in-time network activity change and subsequent fractional return. Snapshot identifies source and immutable vintage. Descriptive only.
type ChainVintageCase struct {
	Snapshot                                                   string
	FrozenAt, Available, AsOf                                  int64
	Known                                                      bool
	Prior, Current, ConfirmedAt, ReturnStart, Forward, Revised float64
}
type ChainVintageResult struct{ ActivityChange, CrossProduct float64 }

func (x ChainVintageCase) Evaluate() (ChainVintageResult, bool) {
	var r ChainVintageResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Prior, x.Current, x.ConfirmedAt, x.ReturnStart, x.Forward, x.Revised} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Prior < 1e-12 || x.Current < 0 || x.ConfirmedAt <= 0 || x.ConfirmedAt > float64(x.FrozenAt) || x.ReturnStart <= x.ConfirmedAt || x.ReturnStart > float64(x.Available) || x.Revised != 0 {
		return r, false
	}
	r.ActivityChange = (x.Current - x.Prior) / x.Prior
	r.CrossProduct = r.ActivityChange * x.Forward
	return r, true
}
