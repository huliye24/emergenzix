package strategy

import "math"

// ParabolicSAR computes the Parabolic SAR indicator for input high/low price series.
// It starts with the provided startFactor and increments it by increment up to
// maxFactor whenever a new extreme point is reached in the current trend.
// The returned slice has the same length as highs/lows and is indexed by the
// same bar number.
func T900x334ParabolicSAR(highs, lows []float64, startFactor, increment, maxFactor float64) []float64 {
	n := len(highs)
	if n == 0 || len(lows) != n {
		return nil
	}
	sar := make([]float64, n)
	sar[0] = lows[0]

	// Direction: true => uptrend, false => downtrend
	up := true
	ep := highs[0] // extreme point
	af := startFactor

	for i := 1; i < n; i++ {
		// Calculate provisional SAR
		curr := sar[i-1] + af*(ep-sar[i-1])
		// Check for reversal
		if up {
			if lows[i] < curr {
				// Reverse to downtrend
				up = false
				curr = ep
				af = startFactor
				ep = lows[i]
			} else {
				// Update extreme and factor if new high
				if highs[i] > ep {
					ep = highs[i]
					af = math.Min(af+increment, maxFactor)
				}
			}
		} else { // downtrend
			if highs[i] > curr {
				// Reverse to uptrend
				up = true
				curr = ep
				af = startFactor
				ep = highs[i]
			} else {
				// Update extreme and factor if new low
				if lows[i] < ep {
					ep = lows[i]
					af = math.Min(af+increment, maxFactor)
				}
			}
		}
		sar[i] = curr
	}

	return sar
}
