package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	// kraC258MinBars needs at least three impulse bars and two pullback bars.
	kraC258MinBars = 5
	// kraC258MaxVolumeRatio requires pullback volume to be at most 80% of the
	// impulse average volume to count as contraction.
	kraC258MaxVolumeRatio = 0.8
	// kraC258Saturation is the contraction fraction that maps to full
	// confidence (50% shrinkage).
	kraC258Saturation = 0.5
)

// KRAClassicC258 is an offline research primitive for the "pullback volume
// contraction" hypothesis. It checks whether a two-bar pullback against the
// preceding impulse occurs on contracting volume.
//
// The impulse is every bar except the final two. Its direction is the sign of
// impulseEnd.Close - impulseStart.Close. A valid uptrend pullback needs two
// consecutive lower closes that stay above the impulse starting close; the
// short side is the exact mirror. Pullback average volume must not exceed
// 80% of the impulse average volume.
//
// A confirmed continuation returns DecisionEnter in the impulse direction with
// RiskUSDT 0. Insufficient history, non-finite/out-of-range evidence, invalid
// OHLC, time conflicts and zero volume all yield nil (UNKNOWN / fail closed).
type KRAClassicC258 struct{}

// Evaluate returns a trend-continuation decision after a contracting-volume
// pullback, or nil otherwise. The input slice is never modified.
func (k *KRAClassicC258) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if instrument == "" || len(bars) < kraC258MinBars {
		return nil
	}
	if !kraC258ValidBars(bars, instrument) {
		return nil
	}
	n := len(bars)
	impulse := bars[:n-2]
	pullback := bars[n-2:]

	start := impulse[0].Close
	end := impulse[len(impulse)-1].Close
	impulseVolume := kraC258MeanVolume(impulse)
	pullbackVolume := kraC258MeanVolume(pullback)
	if !(impulseVolume > 0) || !kraC258Finite(impulseVolume) || !kraC258Finite(pullbackVolume) {
		return nil
	}
	if pullbackVolume > kraC258MaxVolumeRatio*impulseVolume {
		return nil
	}

	var side domain.Side
	switch {
	case end > start &&
		pullback[0].Close < end && pullback[1].Close < pullback[0].Close &&
		pullback[1].Close > start:
		side = domain.Long
	case end < start &&
		pullback[0].Close > end && pullback[1].Close > pullback[0].Close &&
		pullback[1].Close < start:
		side = domain.Short
	default:
		return nil
	}

	contraction := 1 - pullbackVolume/impulseVolume
	confidence := 0.5 + 0.5*kraC258Clamp(contraction/kraC258Saturation, 0, 1)
	if !kraC258Finite(confidence) {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     "C258 PullbackVolumeContraction",
	}
}

// kraC258Finite reports whether v is neither NaN nor an infinity.
func kraC258Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// kraC258ValidBars validates the complete evidence set without mutating it.
// Bars must carry strictly increasing CloseTime values, valid positive OHLC,
// positive volume (missing liquidity is treated as UNKNOWN) and either an
// empty or matching Instrument label.
func kraC258ValidBars(bars []domain.Bar, instrument string) bool {
	for i, b := range bars {
		if b.Instrument != "" && b.Instrument != instrument {
			return false
		}
		if !kraC258Finite(b.Open) || !kraC258Finite(b.High) ||
			!kraC258Finite(b.Low) || !kraC258Finite(b.Close) ||
			!kraC258Finite(b.Volume) {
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

// kraC258MeanVolume returns the arithmetic mean volume of bars.
func kraC258MeanVolume(bars []domain.Bar) float64 {
	if len(bars) == 0 {
		return 0
	}
	sum := 0.0
	for _, b := range bars {
		sum += b.Volume
	}
	return sum / float64(len(bars))
}

// kraC258Clamp bounds v to [lo, hi].
func kraC258Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
