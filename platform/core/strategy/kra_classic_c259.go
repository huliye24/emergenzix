package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// kraC259MinBars is the minimum number of completed bars needed to describe a
// range, a breakout attempt and two failure confirmation bars.
const kraC259MinBars = 5

// KRAClassicC259 is an offline research primitive for the "failed breakout
// exit" hypothesis. It only inspects caller-supplied completed bars and never
// places orders, reads clocks, or accesses accounts.
//
// Structural invalidation is defined as follows:
//   - the range is built from all bars before the attempt bar (at least two
//     range bars) using their highest high and lowest low,
//   - an upward attempt wicks above the range high but closes back inside the
//     range, then two consecutive bars close strictly lower and remain below
//     the range high -> the long breakout thesis is invalidated (Side Long),
//   - a downward attempt is the exact mirror -> the short breakdown thesis is
//     invalidated (Side Short).
//
// The returned Decision is DecisionExit, RiskUSDT is 0, and the Side is the
// position being exited. Missing liquidity (zero volume), non-finite or
// out-of-range prices, inconsistent OHLC, time conflicts and insufficient
// history all yield nil (UNKNOWN / fail closed).
type KRAClassicC259 struct{}

// Evaluate returns a failed-breakout exit decision when the supplied bars
// confirm structural invalidation, or nil otherwise. Bars are expected to be
// ordered by CloseTime ascending and must not be modified by the caller.
func (k *KRAClassicC259) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if instrument == "" || len(bars) < kraC259MinBars {
		return nil
	}
	if !kraC259ValidBars(bars, instrument) {
		return nil
	}
	n := len(bars)
	base := bars[:n-3]
	attempt := bars[n-3]
	fail1 := bars[n-2]
	fail2 := bars[n-1]

	rangeHigh, rangeLow := kraC259Range(base)
	height := rangeHigh - rangeLow
	if !(height > 0) || !kraC259Finite(height) {
		return nil
	}

	var side domain.Side
	var depth float64
	switch {
	case attempt.High > rangeHigh &&
		attempt.Close <= rangeHigh &&
		fail1.Close < attempt.Close && fail2.Close < fail1.Close &&
		fail1.Close < rangeHigh && fail2.Close < rangeHigh:
		side = domain.Long
		depth = (rangeHigh - fail2.Close) / height
	case attempt.Low < rangeLow &&
		attempt.Close >= rangeLow &&
		fail1.Close > attempt.Close && fail2.Close > fail1.Close &&
		fail1.Close > rangeLow && fail2.Close > rangeLow:
		side = domain.Short
		depth = (fail2.Close - rangeLow) / height
	default:
		return nil
	}

	confidence := 0.5 + 0.5*kraC259Clamp(depth, 0, 1)
	if !kraC259Finite(confidence) {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionExit,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     "C259 FailedBreakoutExit",
	}
}

// kraC259Finite reports whether v is neither NaN nor an infinity.
func kraC259Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// kraC259ValidBars validates the complete evidence set without mutating it.
// Bars must carry strictly increasing CloseTime values, valid positive OHLC,
// positive volume (missing liquidity is treated as UNKNOWN) and either an
// empty or matching Instrument label.
func kraC259ValidBars(bars []domain.Bar, instrument string) bool {
	for i, b := range bars {
		if b.Instrument != "" && b.Instrument != instrument {
			return false
		}
		if !kraC259Finite(b.Open) || !kraC259Finite(b.High) ||
			!kraC259Finite(b.Low) || !kraC259Finite(b.Close) ||
			!kraC259Finite(b.Volume) {
			return false
		}
		if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.Volume <= 0 {
			return false
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close ||
			b.Low > b.Open || b.Low > b.Close {
			return false
		}
		if b.CloseTime <= 0 || (b.OpenTime > 0 && b.CloseTime <= b.OpenTime) {
			return false
		}
		if i > 0 && b.CloseTime <= bars[i-1].CloseTime {
			return false
		}
	}
	return true
}

// kraC259Range returns the highest high and lowest low of the bars.
func kraC259Range(bars []domain.Bar) (high, low float64) {
	high, low = bars[0].High, bars[0].Low
	for _, b := range bars[1:] {
		if b.High > high {
			high = b.High
		}
		if b.Low < low {
			low = b.Low
		}
	}
	return high, low
}

// kraC259Clamp bounds v to [lo, hi].
func kraC259Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
