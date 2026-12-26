package strategy

import (
	"math"
	"strings"
)

// CollarPayoffCase is a single frozen offline hypothesis (#372), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Expiry payoff per unit with equal total premium budgets for both structures, including fees.
type CollarPayoffCase struct {
	Snapshot                                       string
	FrozenAt, Available, AsOf                      int64
	Known                                          bool
	Spot, Terminal, Put, Call, CollarCost, PutCost float64
}
type CollarPayoffResult struct{ Collar, Protected, UpsideForgone float64 }

func (x CollarPayoffCase) Evaluate() (CollarPayoffResult, bool) {
	var r CollarPayoffResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Spot, x.Terminal, x.Put, x.Call, x.CollarCost, x.PutCost} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Put <= 0 || x.Put > x.Spot || x.Call <= x.Spot || x.Terminal < 0 || x.CollarCost < 0 || x.CollarCost != x.PutCost {
		return r, false
	}
	r.Protected = math.Max(x.Terminal, x.Put) - x.Spot - x.PutCost
	r.UpsideForgone = math.Max(0, x.Terminal-x.Call)
	r.Collar = r.Protected - r.UpsideForgone
	return r, true
}
