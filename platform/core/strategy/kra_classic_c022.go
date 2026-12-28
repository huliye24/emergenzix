package strategy

// This file implements helper functions for calculating the ADX/DMI
// trend strength based on a series of market bars. The implementation is
// deterministic and uses only standard library functions.

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// ADX calculates the Average Directional Index for the supplied bars over
// the specified period. It follows Wilder's smoothing method. If the input
// slice has fewer than period+1 bars, the function returns 0.
func T900x337ADX(bars []domain.Bar, period int) float64 {
	if len(bars) < period+1 {
		return 0
	}

	// Helper for calculating directional movement and true range.
	makeMovement := func(prev, curr domain.Bar) (pos, neg, tr float64) {
		hi := curr.High - curr.Low
		lowDiff := math.Abs(curr.High - prev.High)
		lowLowDiff := math.Abs(curr.Low - prev.Low)
		tr = math.Max(math.Max(hi, lowDiff), lowLowDiff)

		posDM := curr.High - prev.High
		if posDM < 0 {
			posDM = 0
		}
		if curr.Low-prev.Low > posDM {
			posDM = 0
		}

		negDM := prev.Low - curr.Low
		if negDM < 0 {
			negDM = 0
		}
		if curr.High-prev.High > negDM {
			negDM = 0
		}

		return posDM, negDM, tr
	}

	// Calculate first period sums.
	var sumPos, sumNeg, sumTR float64
	prev := bars[0]
	for i := 1; i <= period; i++ {
		pos, neg, tr := makeMovement(prev, bars[i])
		sumPos += pos
		sumNeg += neg
		sumTR += tr
		prev = bars[i]
	}

	// If true range sum is zero, all bars are flat and ADX is zero.
	if sumTR == 0 {
		return 0
	}

	// Compute DI+ and DI- for the first period.
	diPos := 100 * sumPos / sumTR
	diNeg := 100 * sumNeg / sumTR

	// Compute DX for each period and accumulate for ADX averaging.
	var dxSum float64
	var periodCount int
	// Reinitialize for cumulative sums.
	prev = bars[0]
	cumPos, cumNeg, cumTR := float64(0), float64(0), float64(0)
	for i := 1; i <= period; i++ {
		pos, neg, tr := makeMovement(prev, bars[i])
		cumPos += pos
		cumNeg += neg
		cumTR += tr

		// Skip if cumulative true range is zero.
		if cumTR == 0 {
			prev = bars[i]
			continue
		}

		diPos = 100 * cumPos / cumTR
		diNeg = 100 * cumNeg / cumTR

		if diPos+diNeg == 0 {
			prev = bars[i]
			continue
		}
		dx := 100 * math.Abs(diPos-diNeg) / (diPos + diNeg)
		dxSum += dx
		periodCount++
		prev = bars[i]
	}

	if periodCount == 0 {
		return 0
	}

	return dxSum / float64(periodCount)
}

// TrendStrength returns a string indicating whether the trend strength
// (as measured by ADX) is strong or weak. The threshold is 20, a common
// convention in technical analysis.
func T900x337TrendStrength(bars []domain.Bar, period int) string {
	adxVal := T900x337ADX(bars, period)
	if adxVal >= 20 {
		return "STRONG"
	}
	return "WEAK"
}
