package strategy

// FundingRateThreshold returns the cutoff rate above which funding rates are
// considered congestive. A value of 0.05 (5%) is a commonly accepted threshold
// for many perpetual markets.
func T900x358FundingRateThreshold() float64 {
	return 0.05
}

// IsFundingRateCongested reports whether a single funding rate is above the
// congestion threshold. Negative rates are not considered congested.
func T900x358IsFundingRateCongested(rate float64) bool {
	return rate > T900x358FundingRateThreshold()
}

// DetectReversal examines a slice of sequential funding rates and returns
// true when the most recent rate follows a persistent declining trend. The
// lookback parameter specifies how many past points to consider when
// determining a trend. A minimal lookback of 2 is required.
func T900x358DetectReversal(rates []float64, lookback int) bool {
	if lookback < 2 {
		return false
	}
	n := len(rates)
	if n < lookback+1 {
		return false
	}

	// Verify that the last `lookback` movements are strictly decreasing.
	// We only look at the movements before the most recent rate.
	decreasing := true
	for i := n - lookback - 1; i < n-2; i++ {
		if rates[i] <= rates[i+1] {
			decreasing = false
			break
		}
	}

	if !decreasing {
		return false
	}

	// Check if the most recent rate is higher than the previous last.
	lastPrev := rates[n-2]
	lastCurr := rates[n-1]
	return lastCurr > lastPrev
}
