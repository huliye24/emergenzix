package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KraClassicC135 represents a middle‑line direction detection heuristic.
// The rule is deterministic and purely based on the provided daily data
// and a set of 4‑hour bars. It does not modify any global state.
//
// DetectMiddleLineDirection returns the inferred Side (Long/Short) and
// true if a decision can be made. If the input is insufficient or the
// daily close is exactly on the computed mid‑line, the function returns
// Flat and false to signal “unknown” per the acceptance criteria.
func KRAC135DetectMiddleLineDirection(daily domain.Bar, fourH []domain.Bar) (domain.Side, bool) {
	if len(fourH) == 0 {
		return domain.Flat, false
	}
	var minLow, maxHigh float64
	for i, b := range fourH {
		if i == 0 || b.Low < minLow {
			minLow = b.Low
		}
		if i == 0 || b.High > maxHigh {
			maxHigh = b.High
		}
	}
	// mid‑line is the average of the extreme bounds.
	mid := (minLow + maxHigh) / 2
	if daily.Close > mid {
		return domain.Long, true
	}
	if daily.Close < mid {
		return domain.Short, true
	}
	// Exact match results in no direction.
	return domain.Flat, false
}

// KraClassicC135Input packages the input parameters used by the helper
// for unit‑testing and possible external calls.
type KRAC135KraClassicC135Input struct {
	Daily domain.Bar
	FourH []domain.Bar
}

// EvaluateMiddleLineDirection is a convenience wrapper matching the
// signature expected by strategy routing code; it simply forwards to
// DetectMiddleLineDirection.
func KRAC135EvaluateMiddleLineDirection(in KRAC135KraClassicC135Input) (domain.Side, bool) {
	return KRAC135DetectMiddleLineDirection(in.Daily, in.FourH)
}
