package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC284 is an offline research primitive for the "weak-market rally
// short" hypothesis. A weak asset is defined by a close below its 20-bar simple
// moving average while that average is falling and the close is below the value
// twenty bars earlier. A one-bar rally is then followed by a down bar, at which
// point the primitive proposes a short entry to test downside continuation.
//
// It is a deterministic synthetic hypothesis, not a verified reproduction of
// any external strategy. The weak-asset filter and the rally/resume pattern are
// fixed conventions; costs, funding and slippage are not modelled and RiskUSDT
// is always zero.
type KRAClassicC284 struct{}

const (
	kraC284SMALen      = 20
	kraC284SlopeGap    = 5
	kraC284MinBars     = kraC284SMALen + kraC284SlopeGap
	kraC284ReasonShort = "C284 WeakAssetRallyShort"
	kraC284Confidence  = 0.60
)

// Evaluate returns a short entry decision when the latest bars show a weak
// asset resuming downward after a one-bar rally, and nil otherwise. Bars must
// be complete, OHLC-valid and ordered by non-overlapping time. The input slice
// is not modified.
func (k *KRAClassicC284) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if len(bars) < kraC284MinBars || !kraC284ValidBars(bars) {
		return nil
	}
	n := len(bars)
	last := n - 1
	closeNow := bars[last].Close
	smaStart := last - kraC284SMALen + 1
	smaNow := kraC284MeanClose(bars, smaStart, last+1)
	smaPrevEnd := last - kraC284SlopeGap + 1
	smaPrev := kraC284MeanClose(bars, smaPrevEnd-kraC284SMALen, smaPrevEnd)
	if !(closeNow < smaNow && smaNow < smaPrev && closeNow < bars[smaStart].Close) {
		return nil
	}
	preBounce := bars[last-2]
	bounce := bars[last-1]
	resume := bars[last]
	if !(bounce.Close > bounce.Open && bounce.Close > preBounce.Close) {
		return nil
	}
	if !(resume.Close < resume.Open && resume.Close < bounce.Close) {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       domain.Short,
		RiskUSDT:   0,
		Confidence: kraC284Confidence,
		Reason:     kraC284ReasonShort,
	}
}

// kraC284MeanClose returns the arithmetic mean of closes in [start, end).
func kraC284MeanClose(bars []domain.Bar, start, end int) float64 {
	if start < 0 || end > len(bars) || start >= end {
		return 0
	}
	sum := 0.0
	for i := start; i < end; i++ {
		sum += bars[i].Close
	}
	return sum / float64(end-start)
}

// kraC284ValidBars rejects non-finite, out-of-range, OHLC-inconsistent and
// timing-conflicting bars so callers fail closed on malformed evidence.
func kraC284ValidBars(bars []domain.Bar) bool {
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
