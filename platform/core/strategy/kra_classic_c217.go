package strategy

// KRAClassicC217 is the offline research primitive for KRA C217
// ("RSI 逆向回归增强", RSI mean-reversion enhancement).
//
// The inspected KRA catalog lists an existing "baseline RSI/Bollinger"
// theory and an s05_rsi_reversion paper baseline control, but no RSI
// implementation exists in this strategy package tree. This file therefore
// defines a self-contained, deterministic simple-average RSI(14) baseline and
// adds the C217 enhancement: mean reversion is only proposed when a 14-bar
// RSI recovery happens in a non-trending (range) market state. In an up-trend
// (20-bar SMA rising and price above it) an overbought recovery is vetoed; in
// a down-trend (SMA falling and price below it) an oversold recovery is
// vetoed. That keeps the primitive from fighting a directional market while
// leaving the baseline RSI thresholds (30/70) fixed a priori.
//
// Timestamps are optional for caller-supplied synthetic fixtures; if any bar
// carries a CloseTime, every bar must have a positive, strictly increasing
// CloseTime. Invalid or insufficient input returns nil (fail closed). The
// input slice is never modified. No network, files, clock, account, order or
// live logic is used.

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	kraC217RSIPeriod    = 14
	kraC217RegimeWindow = 30
	kraC217MinBars      = kraC217RegimeWindow + 1
	kraC217Oversold     = 30.0
	kraC217Overbought   = 70.0
)

// KRAClassicC217 is a stateless strategy primitive.
type KRAClassicC217 struct{}

// Evaluate proposes a mean-reversion entry when the 14-bar RSI is recovering
// from an oversold/overbought extreme in a range market state.
func (k *KRAClassicC217) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if !kraC217ValidBars(bars, kraC217MinBars) {
		return nil
	}
	n := len(bars)
	if !kraC217RangeRegime(bars, n) {
		return nil
	}
	prevRSI := kraC217RSI(bars, n-1, kraC217RSIPeriod)
	currRSI := kraC217RSI(bars, n, kraC217RSIPeriod)
	if !kraC217Finite(prevRSI) || !kraC217Finite(currRSI) {
		return nil
	}
	switch {
	case prevRSI <= kraC217Oversold && currRSI > prevRSI:
		return &domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: instrument,
			Side:       domain.Long,
			RiskUSDT:   0,
			Confidence: 1.0,
			Reason:     "C217 RSI OversoldRecovery",
		}
	case prevRSI >= kraC217Overbought && currRSI < prevRSI:
		return &domain.Decision{
			Kind:       domain.DecisionEnter,
			Instrument: instrument,
			Side:       domain.Short,
			RiskUSDT:   0,
			Confidence: 1.0,
			Reason:     "C217 RSI OverboughtRecovery",
		}
	default:
		return nil
	}
}

func kraC217Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func kraC217ValidBars(bars []domain.Bar, min int) bool {
	if len(bars) < min {
		return false
	}
	hasTime := false
	for _, b := range bars {
		if b.CloseTime != 0 {
			hasTime = true
			break
		}
	}
	var prevTime int64
	for i, b := range bars {
		if !kraC217Finite(b.Open) || !kraC217Finite(b.High) || !kraC217Finite(b.Low) ||
			!kraC217Finite(b.Close) || !kraC217Finite(b.Volume) {
			return false
		}
		if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.Volume < 0 {
			return false
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close ||
			b.Low > b.Open || b.Low > b.Close {
			return false
		}
		if hasTime {
			if b.CloseTime <= 0 || (i > 0 && b.CloseTime <= prevTime) {
				return false
			}
			prevTime = b.CloseTime
		}
	}
	return true
}

// kraC217SMA returns the arithmetic mean of the closes in [end-window, end).
func kraC217SMA(bars []domain.Bar, end, window int) float64 {
	sum := 0.0
	for i := end - window; i < end; i++ {
		sum += bars[i].Close
	}
	return sum / float64(window)
}

// kraC217RSI computes a simple-average RSI over the period changes ending at
// index end-1. Flat windows return 50; windows with only gains/losses return
// 100/0 respectively.
func kraC217RSI(bars []domain.Bar, end, period int) float64 {
	var gains, losses float64
	for i := end - period; i < end; i++ {
		change := bars[i].Close - bars[i-1].Close
		if change > 0 {
			gains += change
		} else if change < 0 {
			losses -= change
		}
	}
	avgGain := gains / float64(period)
	avgLoss := losses / float64(period)
	if avgLoss == 0 {
		if avgGain == 0 {
			return 50
		}
		return 100
	}
	rs := avgGain / avgLoss
	return 100 - 100/(1+rs)
}

// kraC217RangeRegime reports whether the latest bar is not in a confirmed
// up-trend or down-trend as defined by the 30-bar SMA slope and location.
func kraC217RangeRegime(bars []domain.Bar, n int) bool {
	smaCurr := kraC217SMA(bars, n, kraC217RegimeWindow)
	smaPrev := kraC217SMA(bars, n-1, kraC217RegimeWindow)
	closePrice := bars[n-1].Close
	upTrend := smaCurr > smaPrev && closePrice > smaCurr
	downTrend := smaCurr < smaPrev && closePrice < smaCurr
	return !upTrend && !downTrend
}
