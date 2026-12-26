package strategy

import (
	"math"
	"strings"
)

// ReflexiveStateCase is a single frozen offline hypothesis (#317), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Price, prior expectations, funding supply and fundamental deltas are aligned signed changes. No investor identity is inferred.
type ReflexiveStateCase struct {
	Snapshot                                            string
	FrozenAt, Available, AsOf                           int64
	Known                                               bool
	Price, Expectation, Supply, Fundamental, PriorPrice float64
}
type ReflexiveStateResult struct{ Phase string }

func (x ReflexiveStateCase) Evaluate() (ReflexiveStateResult, bool) {
	var r ReflexiveStateResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Price, x.Expectation, x.Supply, x.Fundamental, x.PriorPrice} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.PriorPrice == 0 || x.Expectation == 0 {
		return r, false
	}
	switch {
	case x.Price*x.PriorPrice < 0:
		r.Phase = "reversal"
	case x.Price*x.Expectation > 0 && x.Price*x.Supply > 0 && x.Price*x.Fundamental > 0:
		r.Phase = "reinforcement"
	case x.Price*x.Expectation > 0:
		r.Phase = "imbalance"
	default:
		r.Phase = "unconfirmed"
	}
	return r, true
}
