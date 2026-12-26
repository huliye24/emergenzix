package strategy

import (
	"math"
	"strings"
)

// CommonShockCase is a single frozen offline hypothesis (#471), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Aligned fractional drops on a frozen index and member. Isolated losses are excluded.
type CommonShockCase struct {
	Snapshot                                string
	FrozenAt, Available, AsOf               int64
	Known                                   bool
	Member, Index, Threshold, ResidualLimit float64
}
type CommonShockResult struct {
	Common, Reject bool
	Residual       float64
}

func (x CommonShockCase) Evaluate() (CommonShockResult, bool) {
	var r CommonShockResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Member, x.Index, x.Threshold, x.ResidualLimit} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Threshold <= 0 || x.ResidualLimit <= 0 || x.Member < -1 || x.Index < -1 {
		return r, false
	}
	r.Residual = x.Member - x.Index
	r.Common = x.Member <= -x.Threshold && x.Index <= -x.Threshold && math.Abs(r.Residual) <= x.ResidualLimit
	r.Reject = x.Member <= -x.Threshold && !r.Common
	return r, true
}
