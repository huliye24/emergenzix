package strategy

import (
	"math"
	"strings"
)

// ShortChannelCase is a single frozen offline hypothesis (#316), not an order or a verified historical rule.
// Times are UTC seconds. Known requires complete source evidence. A false result is UNKNOWN.
// Unverified long channel hypothesis. Prior ranges exclude current bar. Same-bar stop/entry conflicts remain unresolved. N is precomputed volatility in price units.
type ShortChannelCase struct {
	Snapshot                                                   string
	FrozenAt, Available, AsOf                                  int64
	Known                                                      bool
	PriorHigh, ExitLow, N, Open, High, Low, Close, PreviousWon float64
}
type ShortChannelResult struct {
	Breakout, Filtered, FalseBreak, Conflict, Exit bool
	Gap, Stop                                      float64
}

func (x ShortChannelCase) Evaluate() (ShortChannelResult, bool) {
	var r ShortChannelResult
	if !x.Known || strings.TrimSpace(x.Snapshot) == "" || x.FrozenAt <= 0 || x.Available < x.FrozenAt || x.AsOf < x.Available || x.AsOf > 253402300799 {
		return r, false
	}
	for _, v := range [...]float64{x.PriorHigh, x.ExitLow, x.N, x.Open, x.High, x.Low, x.Close, x.PreviousWon} {
		if math.IsNaN(v) || math.Abs(v) > 1e15 {
			return r, false
		}
	}
	if x.N <= 0 || x.ExitLow <= 0 || x.PriorHigh <= x.ExitLow || x.Low <= 0 || x.High < math.Max(x.Open, x.Close) || x.Low > math.Min(x.Open, x.Close) || x.PreviousWon != 0 && x.PreviousWon != 1 {
		return r, false
	}
	r.Breakout = x.High > x.PriorHigh
	r.Gap = math.Max(0, x.Open-x.PriorHigh)
	r.Filtered = r.Breakout && x.PreviousWon == 1
	r.Stop = math.Max(x.Open, x.PriorHigh) - 2*x.N
	r.Exit = x.Low < x.ExitLow
	r.FalseBreak = r.Breakout && x.Close <= x.PriorHigh
	r.Conflict = r.Breakout && (r.Exit || x.Low <= r.Stop)
	return r, true
}
