package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// K011 implements a MACD trend confirmation helper. It calculates a fast
// EMA, a slow EMA, and a signal line from the difference of the two EMA
// series. The Positions method returns the final fast EMA, the final signal
// EMA and a flag indicating an upward trend. The trend flag is true when the
// final fast EMA is greater than the final signal EMA.
//
// The struct is intentionally minimal; it does not track state across
// calls and can be reused safely by multiple goroutines.
//
// A minimal implementation keeps neutral edge-case handling: if the number
// of bars is insufficient for any of the requested periods the method
// returns zero values and a false trend flag.
//
// Note: The algorithm uses the standard EMA recurrence:
//   EMA[i] = Close[i]*α + EMA[i‑1]*(1‑α),  α = 2/(n+1).
// The first EMA value is set to the first close price.
// The MACD is computed as the point‑wise difference of the fast and
// slow EMA streams. The signal line EMA is computed over that difference.

// K011 holds the EMA periods used by the algorithm.
type T900x323K011 struct {
	Fast   int
	Slow   int
	Signal int
}

// Positions calculates the fast EMA, signal EMA, and trend flag for the
// provided slice of market bars. It uses the Close field of each bar. If
// any period is zero, or if the input slice does not contain enough
// entries to satisfy the longest period, the function returns zeros and
// false for trend.
func (k *T900x323K011) Positions(bars []domain.Bar) (fastEMA float64, signalEMA float64, trend bool) {
	if len(bars) == 0 || k.Fast <= 0 || k.Slow <= 0 || k.Signal <= 0 {
		return 0, 0, false
	}
	maxPeriod := T900x323max(k.Fast, k.Slow, k.Signal)
	if len(bars) < maxPeriod {
		return 0, 0, false
	}
	closes := make([]float64, len(bars))
	for i, b := range bars {
		closes[i] = b.Close
	}
	emaFast := T900x323emaSeries(closes, k.Fast)
	emaSlow := T900x323emaSeries(closes, k.Slow)
	diff := make([]float64, len(closes))
	for i := range closes {
		diff[i] = emaFast[i] - emaSlow[i]
	}
	signal := T900x323emaSeries(diff, k.Signal)
	fastEMA = emaFast[len(emaFast)-1]
	signalEMA = signal[len(signal)-1]
	trend = diff[len(diff)-1] > 0
	return
}

// emaSeries returns a slice of EMA values for the given period. The first
// EMA value equals the first input value. This helper is intentionally
// lightweight and does not attempt to warm‑up beyond this simple
// recurrence.
func T900x323emaSeries(values []float64, period int) []float64 {
	if period <= 0 || len(values) == 0 {
		return make([]float64, len(values))
	}
	alpha := 2.0 / (float64(period) + 1.0)
	ema := make([]float64, len(values))
	ema[0] = values[0]
	for i := 1; i < len(values); i++ {
		ema[i] = values[i]*alpha + ema[i-1]*(1-alpha)
	}
	return ema
}

func T900x323max(a, b, c int) int {
	if a > b {
		if a > c {
			return a
		}
		return c
	}
	if b > c {
		return b
	}
	return c
}
