package strategy

// KRAClassicC245 is an offline momentum-trigger probe with frozen volume and
// price-advance criteria.
//
// Hypothesis (offline diagnostic, not a verified live strategy): a bar that
// closes beyond the prior five-bar high/low by at least the frozen advance
// threshold, on volume at least 1.5x the prior five-bar average, is a valid
// momentum trigger. If the bar only wicks beyond the range and closes back
// inside it, the trigger is treated as a false breakout and no decision is
// emitted.
//
// The input must be sorted by CloseTime ascending and is never modified.
// Invalid or non-finite bars, inconsistent high/low ranges, non-positive
// prices, negative volume, or conflicting timestamps produce a nil Decision.
// A nil Decision means no signal / flat.

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	kraC245VolumeWindow   = 5
	kraC245VolumeMultiple = 1.5
	kraC245MinAdvance     = 0.002
)

// KRAClassicC245 is the strategy marker type.
type KRAClassicC245 struct{}

// Evaluate checks the latest bar against the frozen volume and price-advance
// criteria and returns a long or short momentum entry when both hold.
func (k *KRAClassicC245) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if len(bars) < kraC245VolumeWindow+1 || !kraC245ValidBars(bars) {
		return nil
	}
	n := len(bars)
	current := bars[n-1]
	windowStart := n - 1 - kraC245VolumeWindow

	averageVolume := 0.0
	priorHigh := bars[windowStart].High
	priorLow := bars[windowStart].Low
	for i := windowStart; i < n-1; i++ {
		b := bars[i]
		averageVolume += b.Volume
		if b.High > priorHigh {
			priorHigh = b.High
		}
		if b.Low < priorLow {
			priorLow = b.Low
		}
	}
	averageVolume /= float64(kraC245VolumeWindow)
	if !kraC245Finite(averageVolume) || averageVolume <= 0 || current.Volume <= 0 {
		return nil
	}
	// Frozen volume criterion.
	if current.Volume < kraC245VolumeMultiple*averageVolume {
		return nil
	}
	// Frozen false-breakout rejection: wick beyond the range but close back
	// inside it.
	if kraC245FalseBreakout(current, priorHigh, priorLow) {
		return nil
	}

	volumeScore := kraC245Clamp01((current.Volume/averageVolume - kraC245VolumeMultiple) / kraC245VolumeMultiple)

	longEdge := priorHigh * (1 + kraC245MinAdvance)
	if current.Close > longEdge && current.Close > current.Open {
		advanceScore := kraC245Clamp01((current.Close-priorHigh)/priorHigh/kraC245MinAdvance - 1)
		confidence := kraC245Clamp01(0.5 + 0.25*volumeScore + 0.25*advanceScore)
		return &domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: instrument,
			Side:       domain.Long,
			RiskUSDT:   0,
			Confidence: confidence,
			Reason:     "C245 MomentumLong",
		}
	}

	shortEdge := priorLow * (1 - kraC245MinAdvance)
	if current.Close < shortEdge && current.Close < current.Open {
		advanceScore := kraC245Clamp01((priorLow-current.Close)/priorLow/kraC245MinAdvance - 1)
		confidence := kraC245Clamp01(0.5 + 0.25*volumeScore + 0.25*advanceScore)
		return &domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: instrument,
			Side:       domain.Short,
			RiskUSDT:   0,
			Confidence: confidence,
			Reason:     "C245 MomentumShort",
		}
	}
	return nil
}

func kraC245FalseBreakout(current domain.Bar, priorHigh, priorLow float64) bool {
	up := current.High > priorHigh && current.Close <= priorHigh
	down := current.Low < priorLow && current.Close >= priorLow
	return up || down
}

func kraC245Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func kraC245Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func kraC245ValidBars(bars []domain.Bar) bool {
	prevCloseTime := int64(0)
	for i, b := range bars {
		if !kraC245Finite(b.Open) || !kraC245Finite(b.High) || !kraC245Finite(b.Low) ||
			!kraC245Finite(b.Close) || !kraC245Finite(b.Volume) ||
			!kraC245Finite(b.QuoteVolume) || !kraC245Finite(b.TakerBuyQuote) {
			return false
		}
		if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 {
			return false
		}
		if b.Volume < 0 || b.QuoteVolume < 0 || b.TakerBuyQuote < 0 {
			return false
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
			return false
		}
		if b.CloseTime <= 0 {
			return false
		}
		if b.OpenTime != 0 && b.OpenTime >= b.CloseTime {
			return false
		}
		if i > 0 && b.CloseTime <= prevCloseTime {
			return false
		}
		prevCloseTime = b.CloseTime
	}
	return true
}
