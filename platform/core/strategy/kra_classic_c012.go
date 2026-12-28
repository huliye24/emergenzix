package strategy

import (
	"errors"
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

type T900x325C012Result struct {
	EMA            float64
	ATR            float64
	Upper          float64
	Lower          float64
	Signal         string
	DonchianUpper  float64
	DonchianLower  float64
	BollingerUpper float64
	BollingerLower float64
	Status         string
}

// C012Keltner builds causal EMA/ATR Keltner bands and reports Donchian and
// Bollinger comparison bands from the same frozen prefix.
func T900x325C012Keltner(bars []domain.Bar, emaPeriod, atrPeriod int, mult float64) (T900x325C012Result, error) {
	out := T900x325C012Result{Status: "UNKNOWN"}
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if emaPeriod <= 0 || atrPeriod <= 0 || emaPeriod > 100000 || atrPeriod > 100000 || mult <= 0 || !finite(mult) || len(bars) < atrPeriod+1 || len(bars) < emaPeriod {
		return out, errors.New("invalid Keltner configuration or history")
	}
	for _, b := range bars {
		if !finite(b.High) || !finite(b.Low) || !finite(b.Close) || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.High < b.Low {
			return out, errors.New("invalid bar")
		}
	}
	alpha := 2.0 / float64(emaPeriod+1)
	ema := 0.0
	for i := 0; i < emaPeriod; i++ {
		ema += bars[i].Close / float64(emaPeriod)
	}
	for i := emaPeriod; i < len(bars); i++ {
		ema = alpha*bars[i].Close + (1-alpha)*ema
	}
	trSum := 0.0
	for i := len(bars) - atrPeriod + 1; i < len(bars); i++ {
		prevClose := bars[i-1].Close
		tr := math.Max(bars[i].High-bars[i].Low, math.Max(math.Abs(bars[i].High-prevClose), math.Abs(bars[i].Low-prevClose)))
		trSum += tr
	}
	atr := trSum / float64(atrPeriod)
	out.EMA, out.ATR = ema, atr
	out.Upper, out.Lower = ema+mult*atr, ema-mult*atr
	lastClose := bars[len(bars)-1].Close
	switch {
	case lastClose > out.Upper:
		out.Signal = "long"
	case lastClose < out.Lower:
		out.Signal = "short"
	default:
		out.Signal = "flat"
	}
	// Comparison mechanism 1: Donchian over atrPeriod.
	hi, lo := math.Inf(-1), math.Inf(1)
	for _, b := range bars[len(bars)-atrPeriod:] {
		hi = math.Max(hi, b.High)
		lo = math.Min(lo, b.Low)
	}
	out.DonchianUpper, out.DonchianLower = hi, lo
	// Comparison mechanism 2: Bollinger over atrPeriod.
	sum, sumSq := 0.0, 0.0
	for _, b := range bars[len(bars)-atrPeriod:] {
		sum += b.Close
		sumSq += b.Close * b.Close
	}
	mean := sum / float64(atrPeriod)
	variance := sumSq/float64(atrPeriod) - mean*mean
	if variance < 0 {
		variance = 0
	}
	sd := math.Sqrt(variance)
	out.BollingerUpper, out.BollingerLower = mean+2*sd, mean-2*sd
	if !finite(ema) || !finite(atr) || !finite(out.Upper) || !finite(out.Lower) {
		return T900x325C012Result{Status: "UNKNOWN"}, errors.New("Keltner arithmetic overflow")
	}
	out.Status = "OK"
	return out, nil
}
