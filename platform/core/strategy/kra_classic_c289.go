package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC289 is an offline research primitive for the "trading-session
// reference price" hypothesis. The latest UTC-day session is treated as the
// current trading session and its first bar's open is the reference anchor.
// Using only complete bars up to the latest supplied bar, it classifies the
// latest displacement from the anchor as continuation (moving further away)
// or reversion (moving back toward or through the anchor) and proposes an
// entry in the corresponding direction.
//
// This is a deterministic synthetic hypothesis, not a verified reproduction of
// any external strategy. Session boundaries are a fixed UTC-day convention
// because the issue does not fix exchange session hours. Costs, funding and
// slippage are intentionally not modelled; RiskUSDT is always zero.
type KRAClassicC289 struct{}

const (
	kraC289MinSessionBars = 3
	kraC289MsPerUTCDay    = int64(86_400_000)
)

// Evaluate returns an entry decision when the latest session close shows
// measurable continuation or reversion relative to the session anchor, and
// nil when evidence is insufficient or invalid. Bars must be complete,
// OHLC-valid and ordered by non-overlapping time. The input slice is not
// modified.
func (k *KRAClassicC289) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if len(bars) < kraC289MinSessionBars || !kraC289ValidBars(bars) {
		return nil
	}
	n := len(bars)
	last := n - 1
	sessionDay := bars[last].OpenTime / kraC289MsPerUTCDay
	start := last
	for start > 0 && bars[start-1].OpenTime/kraC289MsPerUTCDay == sessionDay {
		start--
	}
	if last-start+1 < kraC289MinSessionBars {
		return nil
	}
	anchor := bars[start].Open
	prevDev := bars[last-1].Close - anchor
	lastDev := bars[last].Close - anchor
	prevSign := kraC289Sign(prevDev)
	lastSign := kraC289Sign(lastDev)
	if prevSign == 0 || lastSign == 0 {
		// No measurable displacement on one side of the comparison.
		return nil
	}
	var side domain.Side
	confidence := 0.0
	reason := ""
	switch {
	case prevSign == lastSign && math.Abs(lastDev) >= math.Abs(prevDev):
		side = kraC289Side(lastSign)
		confidence = 0.60
		reason = "C289 SessionAnchorContinuation"
	case prevSign == lastSign:
		side = kraC289Side(-lastSign)
		confidence = 0.55
		reason = "C289 SessionAnchorReversion"
	default:
		// Price crossed the anchor; treat it as reversion in the new direction.
		side = kraC289Side(lastSign)
		confidence = 0.55
		reason = "C289 SessionAnchorReversion"
	}
	if side == domain.Flat {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     reason,
	}
}

// kraC289Sign returns 1 for positive, -1 for negative and 0 for zero.
func kraC289Sign(v float64) int {
	switch {
	case v > 0:
		return 1
	case v < 0:
		return -1
	default:
		return 0
	}
}

// kraC289Side converts a direction sign into a domain side.
func kraC289Side(sign int) domain.Side {
	switch {
	case sign > 0:
		return domain.Long
	case sign < 0:
		return domain.Short
	default:
		return domain.Flat
	}
}

// kraC289ValidBars rejects non-finite, out-of-range, OHLC-inconsistent and
// timing-conflicting bars so callers fail closed on malformed evidence.
func kraC289ValidBars(bars []domain.Bar) bool {
	for i, b := range bars {
		for _, v := range []float64{b.Open, b.High, b.Low, b.Close, b.Volume, b.QuoteVolume, b.TakerBuyQuote} {
			if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
				return false
			}
		}
		if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 {
			return false
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
			return false
		}
		if b.OpenTime < 0 || b.CloseTime <= b.OpenTime {
			return false
		}
		if i > 0 {
			prev := bars[i-1]
			if b.OpenTime < prev.CloseTime || b.CloseTime <= prev.CloseTime {
				return false
			}
		}
	}
	return true
}
