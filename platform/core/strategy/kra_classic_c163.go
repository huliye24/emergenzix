package strategy

// FundingRate represents a funding rate sample at a timestamp.
// The Rate is expressed as a decimal: e.g., -0.0001 for a 1‑basis‑point negative rate.
// Timestamp is a Unix millisecond value, not used in the core logic but useful for
// debugging and future extensions.
//
// Source: KRA C163 – negative funding rate reverse confirmation.
// Simplified offline diagnostic: returns true when all supplied rates are
// strictly negative.
type KRAC163FundingRate struct {
	Timestamp int64
	Rate      float64
}

// CheckNegativeFundingRates validates that all supplied funding rates are
// strictly negative. It returns false for an empty slice as there is no
// evidence.
func KRAC163CheckNegativeFundingRates(rates []KRAC163FundingRate) bool {
	if len(rates) == 0 {
		return false
	}
	for _, r := range rates {
		if r.Rate >= 0 {
			return false
		}
	}
	return true
}

// LongestNegativeBlock returns the length of the longest continuous block of
// negative rates in the slice. If no negative rates are present it returns 0.
func KRAC163LongestNegativeBlock(rates []KRAC163FundingRate) int {
	maxLen := 0
	curLen := 0
	for _, r := range rates {
		if r.Rate < 0 {
			curLen++
			if curLen > maxLen {
				maxLen = curLen
			}
		} else {
			curLen = 0
		}
	}
	return maxLen
}
