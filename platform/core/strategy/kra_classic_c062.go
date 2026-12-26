package strategy

import (
	"math"
	"strings"
)

// SettlementStudyCase is a single frozen offline hypothesis (#374), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// One fixed matched settlement window. Rates are signed credits per notional. Realized rates stay out of forecast.
type SettlementStudyCase struct {
	Snapshot                                                                 string
	FrozenAt, Available, AsOf                                                int64
	Known                                                                    bool
	AnnouncedAt, SettleAt, Forecast, Actual, Notional, PrePnL, PostPnL, Cost float64
}
type SettlementStudyResult struct{ ExpectedCredit, Cash, Net, Surprise float64 }

func (x SettlementStudyCase) Evaluate() (SettlementStudyResult, bool) {
	var r SettlementStudyResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.AnnouncedAt, x.SettleAt, x.Forecast, x.Actual, x.Notional, x.PrePnL, x.PostPnL, x.Cost} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.AnnouncedAt <= 0 || x.AnnouncedAt > float64(x.FrozenAt) || x.SettleAt <= x.AnnouncedAt || x.SettleAt > float64(x.Available) || x.Notional <= 0 || x.Cost < 0 || math.Abs(x.Actual) > 1 || math.Abs(x.Forecast) > 1 {
		return r, false
	}
	r.ExpectedCredit = x.Forecast * x.Notional
	r.Cash = x.Actual * x.Notional
	r.Surprise = r.Cash - r.ExpectedCredit
	r.Net = x.PrePnL + x.PostPnL + r.Cash - x.Cost
	return r, true
}
