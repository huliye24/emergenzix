package strategy

// KRAClassicC235 is the offline research primitive for KRA C235
// ("外包线幅度分层", outside-bar amplitude stratification).
//
// Hypothesis: an outside bar (High above the previous High and Low below the
// previous Low) is acted on only when its High-Low amplitude sits in the top
// quartile of the strictly prior trailing window. The amplitude cut-offs are
// fixed a priori (median and 75th percentile) and are computed causally from
// completed bars only, so the rule does not choose a post-hoc "best"
// threshold. The bar direction (Close vs Open) selects the side.
//
// Timestamps are optional for caller-supplied synthetic fixtures; if any bar
// carries a CloseTime, every bar must have a positive, strictly increasing
// CloseTime. Invalid or insufficient input returns nil (fail closed). The
// input slice is never modified. No network, files, clock, account, order or
// live logic is used.

import (
	"math"
	"sort"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	kraC235Window   = 20
	kraC235MinBars  = kraC235Window + 1
	kraC235TopLayer = 2
)

// KRAClassicC235 is a stateless strategy primitive.
type KRAClassicC235 struct{}

// Evaluate returns a decision when the latest completed bar is an outside bar
// whose amplitude is in the top quantile layer of the trailing window.
func (k *KRAClassicC235) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if !kraC235ValidBars(bars, kraC235MinBars) {
		return nil
	}
	n := len(bars)
	current := bars[n-1]
	previous := bars[n-2]
	if !(current.High > previous.High && current.Low < previous.Low) {
		return nil
	}
	ranges := kraC235TrailingRanges(bars, n-1, kraC235Window)
	if kraC235Layer(current.High-current.Low, ranges) != kraC235TopLayer {
		return nil
	}
	side := domain.Flat
	switch {
	case current.Close > current.Open:
		side = domain.Long
	case current.Close < current.Open:
		side = domain.Short
	default:
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Confidence: 1.0,
		Reason:     "C235 OutsideBarAmplitudeExpansion",
	}
}

func kraC235Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func kraC235ValidBars(bars []domain.Bar, min int) bool {
	if len(bars) < min {
		return false
	}
	hasTime := false
	for _, b := range bars {
		if b.CloseTime != 0 {
			hasTime = true
			break
		}
	}
	var prevTime int64
	for i, b := range bars {
		if !kraC235Finite(b.Open) || !kraC235Finite(b.High) || !kraC235Finite(b.Low) ||
			!kraC235Finite(b.Close) || !kraC235Finite(b.Volume) {
			return false
		}
		if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.Volume < 0 {
			return false
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close ||
			b.Low > b.Open || b.Low > b.Close {
			return false
		}
		if hasTime {
			if b.CloseTime <= 0 || (i > 0 && b.CloseTime <= prevTime) {
				return false
			}
			prevTime = b.CloseTime
		}
	}
	return true
}

func kraC235TrailingRanges(bars []domain.Bar, end, window int) []float64 {
	ranges := make([]float64, 0, window)
	for i := end - window; i < end; i++ {
		ranges = append(ranges, bars[i].High-bars[i].Low)
	}
	return ranges
}

func kraC235Quantile(sorted []float64, q float64) float64 {
	n := len(sorted)
	idx := int(math.Ceil(q*float64(n))) - 1
	if idx < 0 {
		idx = 0
	}
	if idx >= n {
		idx = n - 1
	}
	return sorted[idx]
}

func kraC235Layer(currentRange float64, trailing []float64) int {
	sorted := append([]float64(nil), trailing...)
	sort.Float64s(sorted)
	median := kraC235Quantile(sorted, 0.5)
	upper := kraC235Quantile(sorted, 0.75)
	switch {
	case currentRange >= upper:
		return 2
	case currentRange >= median:
		return 1
	default:
		return 0
	}
}
