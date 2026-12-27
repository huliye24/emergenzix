package strategy

// KRAClassicC154 is a deterministic offline research primitive for the
// "Larry Williams volatility-expansion breakout" hypothesis (atomic task C154,
// issue #467).
//
// Source provenance is UNVERIFIED: the tenth source for this card could not be
// confirmed and is kept UNKNOWN, and no rule below is claimed to reproduce the
// original published strategy or its win rate. This file is an explicit,
// self-contained offline hypothesis:
//
//   - A frozen lookback window of completed bars immediately before the signal
//     bar supplies the prior high, prior low, and average bar range.
//   - The signal bar must expand relative to the frozen prior average range
//     (volatility expansion) and must close outside the prior range by a fixed
//     fraction of the prior span (breakout).
//   - Only the upper/lower breakout side is proposed; the signal bar is always
//     the last supplied (completed) bar, so no future data is used.
//   - The returned Decision has RiskUSDT 0 and confidence derived from how far
//     the close extends beyond the breakout threshold.
//
// Non-finite/out-of-range values, OHLC inconsistencies, wrong-instrument bars,
// duplicate/out-of-order timestamps, or insufficient history return nil. Inputs
// are never modified. Only the Go standard library and domain types are used;
// the Decision is a diagnostic proposal and grants no order authority.

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	KRAC154kraC154MinBars     = 4
	KRAC154kraC154Lookback    = 3
	KRAC154kraC154BreakFactor = 0.5
	KRAC154kraC154MaxPrice    = 1e12
	KRAC154kraC154MaxVolume   = 1e18
)

// KRAClassicC154 is a marker type for the volatility-expansion breakout
// primitive.
type KRAC154KRAClassicC154 struct{}

// Evaluate emits a hypothetical breakout Decision when the last completed bar
// expands and closes beyond the frozen prior range. Bars must be sorted by
// CloseTime ascending and belong to instrument.
func (k *KRAC154KRAClassicC154) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if instrument == "" || len(bars) < KRAC154kraC154MinBars {
		return nil
	}
	if !KRAC154kraC154ValidSeries(bars, instrument) {
		return nil
	}

	n := len(bars)
	// Frozen prior window strictly precedes the signal bar (no lookahead).
	window := bars[n-1-KRAC154kraC154Lookback : n-1]
	priorHigh := window[0].High
	priorLow := window[0].Low
	sumRange := 0.0
	for _, b := range window {
		if b.High > priorHigh {
			priorHigh = b.High
		}
		if b.Low < priorLow {
			priorLow = b.Low
		}
		sumRange += b.High - b.Low
	}
	priorSpan := priorHigh - priorLow
	priorAvgRange := sumRange / float64(len(window))
	if priorSpan <= 0 || priorAvgRange <= 0 {
		return nil
	}

	signal := bars[n-1]
	signalRange := signal.High - signal.Low
	if signalRange <= 0 || signalRange <= priorAvgRange {
		return nil // volatility expansion required
	}
	buffer := KRAC154kraC154BreakFactor * priorSpan
	upper := priorHigh + buffer
	lower := priorLow - buffer
	isLong := signal.Close > upper
	isShort := signal.Close < lower
	if isLong == isShort {
		return nil // no breakout (or ambiguous)
	}

	side := domain.Long
	level := upper
	if isShort {
		side = domain.Short
		level = lower
	}
	excess := signal.Close - level
	if excess < 0 {
		excess = -excess
	}
	confidence := KRAC154kraC154Clamp(0.5+0.5*(excess/buffer), 0, 1)
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     "C154 VolExpansionBreakout",
	}
}

func KRAC154kraC154ValidSeries(bars []domain.Bar, instrument string) bool {
	prevClose := int64(0)
	for i, b := range bars {
		if b.Instrument != instrument || b.CloseTime <= b.OpenTime {
			return false
		}
		if i > 0 && b.CloseTime <= prevClose {
			return false
		}
		for _, v := range []float64{b.Open, b.High, b.Low, b.Close} {
			if !KRAC154kraC154Finite(v) || v <= 0 || v > KRAC154kraC154MaxPrice {
				return false
			}
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
			return false
		}
		if !KRAC154kraC154Finite(b.Volume) || b.Volume < 0 || b.Volume > KRAC154kraC154MaxVolume {
			return false
		}
		prevClose = b.CloseTime
	}
	return true
}

func KRAC154kraC154Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func KRAC154kraC154Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
