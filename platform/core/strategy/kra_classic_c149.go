package strategy

import "github.com/huliye24/emergenzix/platform/core/domain"

// EvaluateFlightPattern searches a slice of market bars for a
// "flight volume extreme reversal" pattern, defined as:
//   - a price drop of at least 5% compared to the previous bar
//   - a trade volume at least twice the average volume of the slice
//   - a rebound of at least 3% within the next three bars
//
// If a qualifying drop is found the function returns (true, rebound)
// where rebound indicates whether the subsequent rebound occurred.
// If no qualifying drop is found, (false, false) is returned.
func KRAC149EvaluateFlightPattern(bars []domain.Bar) (found bool, rebound bool) {
	if len(bars) < 2 {
		return false, false
	}

	// compute average volume over the whole slice (avoid divide by zero)
	var totalVol float64
	for _, b := range bars {
		totalVol += b.Volume
	}
	avgVol := totalVol / float64(len(bars))

	for i := 1; i < len(bars); i++ {
		prev := bars[i-1]
		curr := bars[i]

		// price drop relative to previous bar
		if prev.Close == 0 {
			continue
		}
		priceDropPct := (prev.Close - curr.Close) / prev.Close
		if priceDropPct < 0.05 {
			continue
		}

		// volume threshold
		if curr.Volume < 2*avgVol {
			continue
		}

		// drop found
		found = true

		// look for rebound within next 3 bars
		for j := i + 1; j <= i+3 && j < len(bars); j++ {
			reb := (bars[j].Close - curr.Close) / curr.Close
			if reb >= 0.03 {
				rebound = true
				break
			}
		}

		// once we evaluate one qualifying drop, return immediately
		return found, rebound
	}

	return false, false
}
