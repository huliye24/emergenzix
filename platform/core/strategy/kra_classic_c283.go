package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC283 is an offline research primitive for the "market-regime
// adaptive exit" hypothesis. It classifies the latest lookback window with an
// efficiency ratio (absolute net move over total path length) and infers the
// held direction from the sign of the net move. In a directional trend it uses
// a weak (loose) exit that requires a large reversal from the recent extreme;
// in a non-trending window it uses a strong (prompt) exit that triggers on a
// smaller reversal. ATR is measured only from completed bars before the latest
// bar so the exit scale is ex-ante.
//
// This is a deterministic synthetic hypothesis, not a verified reproduction of
// any external strategy. Costs, funding and slippage are not modelled and
// RiskUSDT is always zero.
type KRAClassicC283 struct{}

const (
	kraC283Lookback         = 14
	kraC283ATRLen           = 14
	kraC283MinBars          = 16
	kraC283TrendER          = 0.55
	kraC283WeakExitATR      = 1.5
	kraC283StrongExitATR    = 0.5
	kraC283ConfidenceWeak   = 0.55
	kraC283ConfidenceStrong = 0.65
	kraC283ReasonWeak       = "C283 TrendRegimeWeakExit"
	kraC283ReasonStrong     = "C283 RangeRegimeStrongExit"
)

// Evaluate returns an exit decision when the latest window shows a reversal
// large enough for the detected regime, and nil otherwise. Bars must be
// complete, OHLC-valid and ordered by non-overlapping time. The input slice is
// not modified.
func (k *KRAClassicC283) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if len(bars) < kraC283MinBars || !kraC283ValidBars(bars) {
		return nil
	}
	n := len(bars)
	last := n - 1
	start := n - kraC283Lookback - 1
	path := 0.0
	for i := start + 1; i <= last; i++ {
		path += math.Abs(bars[i].Close - bars[i-1].Close)
	}
	if path == 0 {
		return nil
	}
	net := bars[last].Close - bars[start].Close
	if net == 0 {
		return nil
	}
	er := math.Abs(net) / path
	atr := kraC283ATR(bars, last-1, kraC283ATRLen)
	if atr <= 0 {
		return nil
	}
	peak := bars[start].High
	trough := bars[start].Low
	for i := start + 1; i <= last; i++ {
		if bars[i].High > peak {
			peak = bars[i].High
		}
		if bars[i].Low < trough {
			trough = bars[i].Low
		}
	}
	trending := er >= kraC283TrendER
	var side domain.Side
	var reversal, threshold float64
	if net > 0 {
		side = domain.Long
		reversal = peak - bars[last].Close
	} else {
		side = domain.Short
		reversal = bars[last].Close - trough
	}
	if reversal <= 0 {
		return nil
	}
	reason := kraC283ReasonStrong
	confidence := kraC283ConfidenceStrong
	if trending {
		threshold = kraC283WeakExitATR * atr
		reason = kraC283ReasonWeak
		confidence = kraC283ConfidenceWeak
	} else {
		threshold = kraC283StrongExitATR * atr
	}
	if reversal < threshold {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionExit,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     reason,
	}
}

// kraC283ATR returns the simple average true range over the length bars ending
// at index end (inclusive). The first usable bar is index 1 because true range
// needs the previous close.
func kraC283ATR(bars []domain.Bar, end, length int) float64 {
	start := end - length + 1
	if start < 1 || end >= len(bars) || length <= 0 {
		return 0
	}
	sum := 0.0
	for i := start; i <= end; i++ {
		prevClose := bars[i-1].Close
		tr := bars[i].High - bars[i].Low
		if d := math.Abs(bars[i].High - prevClose); d > tr {
			tr = d
		}
		if d := math.Abs(bars[i].Low - prevClose); d > tr {
			tr = d
		}
		sum += tr
	}
	return sum / float64(length)
}

// kraC283ValidBars rejects non-finite, out-of-range, OHLC-inconsistent and
// timing-conflicting bars so callers fail closed on malformed evidence.
func kraC283ValidBars(bars []domain.Bar) bool {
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
