package strategy

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// KRAClassicC121 implements an offline strong-asset screen over a single
// caller-supplied bar series. It measures time-series relative strength,
// quote-currency liquidity and historical close-to-close volatility using
// only the most recent closed bars in the slice.
//
// A frozen asset pool is screened by invoking Evaluate once per pool member at
// the same decision time and retaining the returned Long decisions. Because
// the fixed API receives one instrument series, relative strength is measured
// against the asset's own earlier half-window rather than a peer index.
//
// Thresholds below are synthetic, fail-closed research defaults. They are not
// calibrated to real markets and no execution, sizing or order logic exists
// here. Evaluate returns nil unless every screen condition holds.
const (
	KRAC121kraC121Lookback              = 20
	KRAC121kraC121Half                  = KRAC121kraC121Lookback / 2
	KRAC121kraC121MinRelativeStrength   = 0.02
	KRAC121kraC121MinAverageQuoteVolume = 1_000_000.0
	KRAC121kraC121MaxReturnVolatility   = 0.05
	KRAC121kraC121MaxPrice              = 1e12
	KRAC121kraC121MaxAmount             = 1e18
)

// KRAClassicC121 is a stateless screen marker.
type KRAC121KRAClassicC121 struct{}

// Evaluate screens the asset represented by bars. bars must contain at least
// kraC121Lookback chronologically ordered, complete bars; only the latest
// window is used. A passing screen returns an Enter/Long Decision with zero
// RiskUSDT. Callers own risk sizing and execution.
func (k *KRAC121KRAClassicC121) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if len(bars) < KRAC121kraC121Lookback {
		return nil
	}
	if !KRAC121kraC121ValidSeries(bars, instrument) {
		return nil
	}
	window := bars[len(bars)-KRAC121kraC121Lookback:]
	rs, liquidity, volatility, ok := KRAC121kraC121Metrics(window)
	if !ok {
		return nil
	}
	if rs < KRAC121kraC121MinRelativeStrength {
		return nil
	}
	if liquidity < KRAC121kraC121MinAverageQuoteVolume {
		return nil
	}
	if volatility > KRAC121kraC121MaxReturnVolatility {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       domain.Long,
		RiskUSDT:   0,
		Confidence: 1.0,
		Reason:     "C121 StrongAssetScreen",
	}
}

// kraC121Metrics computes relative strength as the recent half-window average
// close versus the prior half-window average close, liquidity as the average
// QuoteVolume per bar, and volatility as the population standard deviation of
// close-to-close log returns over one complete window.
func KRAC121kraC121Metrics(window []domain.Bar) (rs, liquidity, volatility float64, ok bool) {
	if len(window) != KRAC121kraC121Lookback {
		return 0, 0, 0, false
	}
	var priorSum, recentSum, quoteSum float64
	for i, b := range window {
		if !KRAC121kraC121Finite(b.Close) || b.Close <= 0 {
			return 0, 0, 0, false
		}
		if !KRAC121kraC121Finite(b.QuoteVolume) || b.QuoteVolume < 0 {
			return 0, 0, 0, false
		}
		if i < KRAC121kraC121Half {
			priorSum += b.Close
		} else {
			recentSum += b.Close
		}
		quoteSum += b.QuoteVolume
	}
	priorAvg := priorSum / float64(KRAC121kraC121Half)
	recentAvg := recentSum / float64(KRAC121kraC121Half)
	if priorAvg <= 0 || recentAvg <= 0 {
		return 0, 0, 0, false
	}
	rs = recentAvg/priorAvg - 1
	liquidity = quoteSum / float64(KRAC121kraC121Lookback)

	var returnSum, returnSquareSum float64
	returns := 0
	for i := 1; i < len(window); i++ {
		r := math.Log(window[i].Close / window[i-1].Close)
		if !KRAC121kraC121Finite(r) {
			return 0, 0, 0, false
		}
		returnSum += r
		returnSquareSum += r * r
		returns++
	}
	if returns == 0 {
		return 0, 0, 0, false
	}
	mean := returnSum / float64(returns)
	variance := returnSquareSum/float64(returns) - mean*mean
	if variance < 0 {
		variance = 0
	}
	volatility = math.Sqrt(variance)
	if !KRAC121kraC121Finite(rs) || !KRAC121kraC121Finite(liquidity) || !KRAC121kraC121Finite(volatility) {
		return 0, 0, 0, false
	}
	return rs, liquidity, volatility, true
}

func KRAC121kraC121ValidSeries(bars []domain.Bar, instrument string) bool {
	var previousCloseTime int64
	for i, b := range bars {
		if b.OpenTime < 0 || b.CloseTime <= b.OpenTime || b.CloseTime <= 0 {
			return false
		}
		if i > 0 && b.CloseTime <= previousCloseTime {
			return false
		}
		previousCloseTime = b.CloseTime
		if b.Instrument != "" && instrument != "" && b.Instrument != instrument {
			return false
		}
		prices := [...]float64{b.Open, b.High, b.Low, b.Close}
		for _, p := range prices {
			if !KRAC121kraC121Finite(p) || p <= 0 || p > KRAC121kraC121MaxPrice {
				return false
			}
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
			return false
		}
		if !KRAC121kraC121Finite(b.Volume) || b.Volume < 0 || b.Volume > KRAC121kraC121MaxAmount {
			return false
		}
		if !KRAC121kraC121Finite(b.QuoteVolume) || b.QuoteVolume < 0 || b.QuoteVolume > KRAC121kraC121MaxAmount {
			return false
		}
	}
	return true
}

func KRAC121kraC121Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
