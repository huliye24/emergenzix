package strategy

import (
	"math"
	"strings"
)

// MarginRiskCase is a single frozen offline hypothesis (#403), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Notional, equity, loss budget and fees use one quote currency. LossFraction is unlevered.
type MarginRiskCase struct {
	Snapshot                                                   string
	FrozenAt, Available, AsOf                                  int64
	Known                                                      bool
	Notional, Leverage, LossFraction, Fee, Equity, Budget, Cap float64
}
type MarginRiskResult struct {
	Margin, PlannedLoss float64
	WithinLimits        bool
}

func (x MarginRiskCase) Evaluate() (MarginRiskResult, bool) {
	var r MarginRiskResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Notional, x.Leverage, x.LossFraction, x.Fee, x.Equity, x.Budget, x.Cap} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Notional <= 0 || x.Leverage < 1 || x.LossFraction < 0 || x.LossFraction > 1 || x.Fee < 0 || x.Equity <= 0 || x.Budget <= 0 || x.Cap <= 0 {
		return r, false
	}
	r.Margin = x.Notional / x.Leverage
	r.PlannedLoss = x.Notional*x.LossFraction + x.Fee
	r.WithinLimits = r.Margin+x.Fee <= x.Equity && r.PlannedLoss <= x.Budget && x.Notional <= x.Cap
	return r, true
}
