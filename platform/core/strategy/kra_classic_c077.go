package strategy

import (
	"math"
	"strings"
	"time"
)

// WeekendLiquidityCase is a single frozen offline hypothesis (#390), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// UTC weekday of observation. Volatility, fees and return are fractions. Depth is in quote units.
type WeekendLiquidityCase struct {
	Snapshot                                 string
	FrozenAt, Available, AsOf                int64
	Known                                    bool
	Volatility, Depth, Fees, Gross, Slippage float64
}
type WeekendLiquidityResult struct {
	Weekend                bool
	Net, Depth, Volatility float64
}

func (x WeekendLiquidityCase) Evaluate() (WeekendLiquidityResult, bool) {
	var r WeekendLiquidityResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.Volatility, x.Depth, x.Fees, x.Gross, x.Slippage} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Volatility < 0 || x.Depth < 0 || x.Fees < 0 || x.Slippage < 0 {
		return r, false
	}
	day := time.Unix(x.Available, 0).UTC().Weekday()
	r.Weekend = day == time.Saturday || day == time.Sunday
	r.Net = x.Gross - x.Fees - x.Slippage
	r.Depth = x.Depth
	r.Volatility = x.Volatility
	return r, true
}
