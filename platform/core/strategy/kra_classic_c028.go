package strategy

// k028 is a research primitive to determine if multi‑period trend
// signals are consistent. The logic is intentionally simple and
// deterministic to enable offline simulation.
//
// Input data consist of zero‑indexed time series for a set of periods. Each
// period is identified by a string label (e.g. "1h", "4h", "1d"). The
// values array is expected to be ordered from oldest to newest.
//
// The function computes the signed slope of each series based on the first
// and last value. A positive slope indicates a bullish trend, negative a
// bearish trend, and zero is considered neutral. If all non‑zero slopes are
// either all positive or all negative, the function returns true. Mixed
// directions or any conflict results in false.
//
// The function does not perform any networking, it is fully deterministic
// and safe for offline unit testing.

// TrendData represents a single period’s price series.
// Period is an arbitrary label; Values must have at least two data points.
// Empty or single‑element Values cause the function to return false.

type T900x338TrendData struct {
	Period string
	Values []float64
}

// ConsistentTrend determines if all series have the same sign trend.
// It ignores series with zero slope.  If all series are zero‑slope, it
// returns true.
func T900x338ConsistentTrend(periods []T900x338TrendData) bool {
	if len(periods) == 0 {
		return false
	}
	var sign int = 0 // 0 unknown, 1 bullish, -1 bearish
	for _, pd := range periods {
		if len(pd.Values) < 2 {
			return false
		}
		first := pd.Values[0]
		last := pd.Values[len(pd.Values)-1]
		diff := last - first
		if diff == 0 {
			// zero slope ignored
			continue
		}
		currentSign := 1
		if diff < 0 {
			currentSign = -1
		}
		if sign == 0 {
			sign = currentSign
		} else if sign != currentSign {
			return false
		}
	}
	// If no non‑zero slopes, treat as consistent.
	return true
}
