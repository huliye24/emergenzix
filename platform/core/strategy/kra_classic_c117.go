package strategy

import (
	"math"
	"strings"
)

// RetestPathCase is a single frozen offline hypothesis (#431), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Chronological breakout close, pullback low and subsequent close with a frozen support band. Fill status is separate.
type RetestPathCase struct {
	Snapshot                                              string
	FrozenAt, Available, AsOf                             int64
	Known                                                 bool
	Level, Tolerance, BreakClose, RetestLow, Last, Filled float64
}
type RetestPathResult struct {
	State  string
	NoFill bool
}

func (x RetestPathCase) Evaluate() (RetestPathResult, bool) {
	var r RetestPathResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Level, x.Tolerance, x.BreakClose, x.RetestLow, x.Last, x.Filled} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Level <= 0 || x.Tolerance < 0 || x.Tolerance >= x.Level || x.BreakClose <= 0 || x.RetestLow <= 0 || x.Last <= 0 || x.Filled != 0 && x.Filled != 1 {
		return r, false
	}
	r.NoFill = x.Filled == 0
	switch {
	case x.BreakClose <= x.Level:
		r.State = "no-break"
	case x.RetestLow < x.Level-x.Tolerance || x.Last <= x.Level:
		r.State = "failed"
	case x.RetestLow > x.Level+x.Tolerance:
		r.State = "no-retest"
	default:
		r.State = "continued"
	}
	return r, true
}
