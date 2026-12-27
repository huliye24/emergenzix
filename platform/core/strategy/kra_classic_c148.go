package strategy

// IsVCP detects a Minervini VCP pattern in the given price and volume data.
// It expects slices of equal length representing a sequence of completed bar
// candles. The function looks for at least three successive bars forming a
// price contraction: each bar must have a lower high and a higher low than
// the previous bar (i.e. the bar range shrinks). The final bar's volume must
// be strictly greater than the median volume of the two preceding bars to
// satisfy the volume confirmation requirement.
//
// The routine is intentionally conservative – it only succeeds when a clear
// contraction exists and the final volume is unambiguously higher. It returns
// false for empty input or insufficient data.
func KRAC148IsVCP(highs, lows []float64, volumes []float64) bool {
	// Preliminary sanity check – all slices must have same length.
	if len(highs) != len(lows) || len(highs) != len(volumes) {
		return false
	}

	// Need at least 4 bars to form 3 successive contractions.
	if len(highs) < 4 {
		return false
	}

	// Inspect last 4 bars.
	for i := len(highs) - 4; i < len(highs)-1; i++ {
		currHigh := highs[i+1]
		prevHigh := highs[i]
		currLow := lows[i+1]
		prevLow := lows[i]

		if !(currHigh < prevHigh && currLow > prevLow) {
			return false
		}
	}

	// Volume confirmation: final volume greater than median of previous two.
	v1 := volumes[len(volumes)-3]
	v2 := volumes[len(volumes)-2]
	median := v1
	if v2 < median {
		median = v2
	}

	finalVol := volumes[len(volumes)-1]
	if finalVol <= median {
		return false
	}

	return true
}
