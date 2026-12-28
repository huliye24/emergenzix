package strategy

// WilliamsRSimple provides a basic Williams %R calculation for a given period.
func T900x339WilliamsRSimple(highs, lows, closes []float64, period int) float64 {
	if period <= 0 || len(highs) < period+1 || len(lows) < period+1 || len(closes) < period+1 {
		return 0
	}
	maxHigh := highs[len(highs)-period]
	minLow := lows[len(lows)-period]
	for i := len(highs) - period; i < len(highs); i++ {
		if highs[i] > maxHigh {
			maxHigh = highs[i]
		}
		if lows[i] < minLow {
			minLow = lows[i]
		}
	}
	closePrice := closes[len(closes)-1]
	if maxHigh-minLow == 0 {
		return 0
	}
	w := (maxHigh - closePrice) / (maxHigh - minLow) * -100
	return w
}

// IsReversal detects a Williams %R reversal across the boundary of the period.
// It returns true if the %R value jumps from overbought (>-70) to oversold (<-30)
// or vice versa.
func T900x339IsReversal(highs, lows, closes []float64, period int) bool {
	if len(highs) < period+2 || len(lows) < period+2 || len(closes) < period+2 {
		return false
	}
	prev := T900x339WilliamsRSimple(highs[:len(highs)-1], lows[:len(lows)-1], closes[:len(closes)-1], period)
	curr := T900x339WilliamsRSimple(highs, lows, closes, period)
	// overbought: > -70, oversold: < -30
	overbought := prev > -70 && curr < -30
	oversold := prev < -30 && curr > -70
	return overbought || oversold
}

// TestHelper returns the last two %R values for debugging.
func TestT900x339Helper(highs, lows, closes []float64, period int) (float64, float64) {
	prev := T900x339WilliamsRSimple(highs[:len(highs)-1], lows[:len(lows)-1], closes[:len(closes)-1], period)
	curr := T900x339WilliamsRSimple(highs, lows, closes, period)
	return prev, curr
}
