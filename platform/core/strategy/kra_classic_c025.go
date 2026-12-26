package strategy

import (
	"math"
	"strings"
)

// WilliamsRangeCase is a single frozen offline hypothesis (#339), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Closed price location in [-100,0]. Frozen RSI and lower Bollinger reference are independent comparators.
type WilliamsRangeCase struct {
	Snapshot                                         string
	FrozenAt, Available, AsOf                        int64
	Known                                            bool
	High, Low, Close, RSI, Lower, Threshold, NextNet float64
}
type WilliamsRangeResult struct {
	PercentR, Outcome                float64
	Oversold, RSIOversold, BelowBand bool
}

func (x WilliamsRangeCase) Evaluate() (WilliamsRangeResult, bool) {
	var r WilliamsRangeResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.High, x.Low, x.Close, x.RSI, x.Lower, x.Threshold, x.NextNet} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.Low <= 0 || x.High <= x.Low || x.Close < x.Low || x.Close > x.High || x.RSI < 0 || x.RSI > 100 || x.Lower <= 0 || x.Threshold > 0 || x.Threshold < -100 {
		return r, false
	}
	r.PercentR = -100 * ((x.High - x.Close) / (x.High - x.Low))
	r.Oversold = r.PercentR <= x.Threshold
	r.RSIOversold = x.RSI <= 30
	r.BelowBand = x.Close <= x.Lower
	r.Outcome = x.NextNet
	return r, true
}
