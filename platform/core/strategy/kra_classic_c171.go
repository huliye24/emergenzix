package strategy

import (
	"math"
	"strings"
)

// EventMomentumCase is a single frozen offline hypothesis (#482), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Pre and post windows share one public release. After-cost outcomes are fractions. Window selection must predate publication.
type EventMomentumCase struct {
	Snapshot                                                                string
	FrozenAt, Available, AsOf                                               int64
	Known                                                                   bool
	Publish, PreEnd, PostStart, PreGross, PostGross, Fee, Funding, Slippage float64
}
type EventMomentumResult struct{ Before, After, Change float64 }

func (x EventMomentumCase) Evaluate() (EventMomentumResult, bool) {
	var r EventMomentumResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Publish, x.PreEnd, x.PostStart, x.PreGross, x.PostGross, x.Fee, x.Funding, x.Slippage} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Publish <= float64(x.FrozenAt) || x.PreEnd <= 0 || x.PreEnd >= x.Publish || x.PostStart < x.Publish || x.PostStart > float64(x.Available) || x.Fee < 0 || x.Slippage < 0 {
		return r, false
	}
	cost := x.Fee + x.Funding + x.Slippage
	r.Before = x.PreGross - cost
	r.After = x.PostGross - cost
	r.Change = r.After - r.Before
	return r, true
}
