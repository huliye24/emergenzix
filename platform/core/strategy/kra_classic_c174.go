package strategy

import (
	"math"
	"strings"
)

// DepthWithdrawalCase is a single frozen offline hypothesis (#486), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Depth quantities share the order unit. Spread is fractional. Zero depth or discontinuity leaves execution unconfirmed.
type DepthWithdrawalCase struct {
	Snapshot                                                     string
	FrozenAt, Available, AsOf                                    int64
	Known                                                        bool
	PriorDepth, Depth, PriorSpread, Spread, Continuous, Quantity float64
}
type DepthWithdrawalResult struct {
	LostFraction, Unfilled float64
	Wider, Interrupted     bool
}

func (x DepthWithdrawalCase) Evaluate() (DepthWithdrawalResult, bool) {
	var r DepthWithdrawalResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.PriorDepth, x.Depth, x.PriorSpread, x.Spread, x.Continuous, x.Quantity} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.PriorDepth < 1e-12 || x.Depth < 0 || x.PriorSpread < 0 || x.Spread < 0 || x.Quantity <= 0 || x.Continuous != 0 && x.Continuous != 1 {
		return r, false
	}
	r.LostFraction = math.Max(0, 1-x.Depth/x.PriorDepth)
	r.Wider = x.Spread > x.PriorSpread
	r.Interrupted = x.Continuous == 0 || x.Depth == 0
	r.Unfilled = math.Max(0, x.Quantity-x.Depth*x.Continuous)
	return r, true
}
