package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC257 is an offline research primitive for the "strong-asset shallow
// pullback" hypothesis. A strong asset is required to be above its 10-bar
// simple moving average and above the close ten bars before the pullback
// window. Pullback depth is measured as the retracement of closes from the
// window peak to the subsequent trough, divided by an ex-ante ATR computed
// only from bars strictly before the pullback window. Only shallow pullbacks
// (at most half an ATR) followed by an up bar reclaiming the window peak
// produce a long entry. Deep pullbacks and direct breakouts without a prior
// pullback produce no decision.
//
// This is a deterministic synthetic hypothesis, not a verified reproduction of
// any external strategy. Costs, funding and slippage are not modelled and
// RiskUSDT is always zero.
type KRAClassicC257 struct{}

const (
	kraC257MinBars        = 15
	kraC257ATRLen         = 10
	kraC257TrendLen       = 10
	kraC257PullbackBars   = 3
	kraC257ShallowMaxATR  = 0.5
	kraC257ReasonLong     = "C257 StrongAssetShallowPullback"
	kraC257ConfidenceLong = 0.60
)

// Evaluate returns a long entry decision for a strong asset resuming from a
// shallow, ex-ante-ATR-scaled pullback, and nil otherwise. Bars must be
// complete, OHLC-valid and ordered by non-overlapping time. The input slice is
// not modified.
func (k *KRAClassicC257) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if len(bars) < kraC257MinBars || !kraC257ValidBars(bars) {
		return nil
	}
	n := len(bars)
	preIdx := n - kraC257PullbackBars - 2
	atr := kraC257ATR(bars, preIdx, kraC257ATRLen)
	if atr <= 0 {
		return nil
	}
	preClose := bars[preIdx].Close
	trendSMA := kraC257MeanClose(bars, preIdx-kraC257TrendLen+1, preIdx+1)
	if preClose <= bars[preIdx-kraC257TrendLen].Close || preClose <= trendSMA {
		return nil
	}
	pbStart := n - kraC257PullbackBars - 1
	pbEnd := n - 2
	peakIdx := pbStart
	for i := pbStart + 1; i <= pbEnd; i++ {
		if bars[i].Close > bars[peakIdx].Close {
			peakIdx = i
		}
	}
	troughIdx := peakIdx
	for i := peakIdx + 1; i <= pbEnd; i++ {
		if bars[i].Close < bars[troughIdx].Close {
			troughIdx = i
		}
	}
	depth := (bars[peakIdx].Close - bars[troughIdx].Close) / atr
	if depth <= 0 || depth > kraC257ShallowMaxATR {
		return nil
	}
	trigger := bars[n-1]
	if trigger.Close <= trigger.Open || trigger.Close <= bars[peakIdx].Close {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       domain.Long,
		RiskUSDT:   0,
		Confidence: kraC257ConfidenceLong,
		Reason:     kraC257ReasonLong,
	}
}

// kraC257ATR returns the simple average true range over the length bars ending
// at index end (inclusive). The first usable bar is index 1 because true range
// needs the previous close.
func kraC257ATR(bars []domain.Bar, end, length int) float64 {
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

// kraC257MeanClose returns the arithmetic mean of closes in [start, end).
func kraC257MeanClose(bars []domain.Bar, start, end int) float64 {
	if start < 0 || end > len(bars) || start >= end {
		return 0
	}
	sum := 0.0
	for i := start; i < end; i++ {
		sum += bars[i].Close
	}
	return sum / float64(end-start)
}

// kraC257ValidBars rejects non-finite, out-of-range, OHLC-inconsistent and
// timing-conflicting bars so callers fail closed on malformed evidence.
func kraC257ValidBars(bars []domain.Bar) bool {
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
