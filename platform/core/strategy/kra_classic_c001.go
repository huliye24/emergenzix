package strategy

import (
	"errors"
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

type KRAC001KRAClassicC001 struct {
	EntryLookback int
	ExitLookback  int
	ATRPeriod     int
}

type KRAC001KRAClassicC001Result struct {
	Side     string
	Entry    float64
	N        float64
	Stop     float64
	PrevHigh float64
	PrevLow  float64
	Baseline string
	Breakout bool
}

func KRAC001krC001Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// Analyze implements a compact offline Turtle System 1 breakout with an ATR
// volatility unit. The last bar is the decision bar; previous bars are a
// frozen lookback window and are never resorted or repaired.
func (k *KRAC001KRAClassicC001) Analyze(bars []domain.Bar, instrument string) (KRAC001KRAClassicC001Result, error) {
	out := KRAC001KRAClassicC001Result{}
	if k == nil || k.EntryLookback <= 0 || k.ExitLookback <= 0 || k.ATRPeriod <= 0 || len(bars) < k.EntryLookback+k.ATRPeriod+1 {
		return out, errors.New("insufficient or invalid System 1 inputs")
	}
	for _, b := range bars {
		if !KRAC001krC001Finite(b.High) || !KRAC001krC001Finite(b.Low) || !KRAC001krC001Finite(b.Close) || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.High < b.Low {
			return out, errors.New("invalid input bar")
		}
	}
	start := len(bars) - 1 - k.EntryLookback
	if start < k.ATRPeriod {
		return out, errors.New("insufficient ATR history")
	}
	prevHigh, prevLow := math.Inf(-1), math.Inf(1)
	for _, b := range bars[start : len(bars)-1] {
		if !KRAC001krC001Finite(b.High) || !KRAC001krC001Finite(b.Low) || !KRAC001krC001Finite(b.Close) || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.High < b.Low {
			return out, errors.New("invalid lookback bar")
		}
		if b.High > prevHigh {
			prevHigh = b.High
		}
		if b.Low < prevLow {
			prevLow = b.Low
		}
	}
	last := bars[len(bars)-1]
	if !KRAC001krC001Finite(last.High) || !KRAC001krC001Finite(last.Low) || !KRAC001krC001Finite(last.Close) || last.High <= 0 || last.Low <= 0 || last.Close <= 0 || last.High < last.Low {
		return out, errors.New("invalid decision bar")
	}
	trSum := 0.0
	for i := len(bars) - k.ATRPeriod; i < len(bars); i++ {
		b, prev := bars[i], bars[i-1]
		if !KRAC001krC001Finite(prev.Close) || prev.Close <= 0 {
			return out, errors.New("invalid ATR history")
		}
		tr := math.Max(b.High-b.Low, math.Max(math.Abs(b.High-prev.Close), math.Abs(b.Low-prev.Close)))
		if !KRAC001krC001Finite(tr) {
			return out, errors.New("ATR overflow")
		}
		trSum += tr
	}
	n := trSum / float64(k.ATRPeriod)
	out.PrevHigh, out.PrevLow, out.N = prevHigh, prevLow, n
	out.Baseline = k.DonchianBaseline(bars)
	switch {
	case last.Close > prevHigh:
		out.Side = "long"
		out.Entry = last.Close
		out.Stop = last.Close - 2*n
		out.Breakout = true
	case last.Close < prevLow:
		out.Side = "short"
		out.Entry = last.Close
		out.Stop = last.Close + 2*n
		out.Breakout = true
	default:
		return out, nil
	}
	return out, nil
}

func (k *KRAC001KRAClassicC001) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	res, err := k.Analyze(bars, instrument)
	if err != nil || !res.Breakout {
		return nil
	}
	side := domain.Long
	if res.Side == "short" {
		side = domain.Short
	}
	return &domain.Decision{Kind: domain.DecisionEnter, Instrument: instrument, Side: side,
		RiskUSDT: 0, Confidence: 1, Stop: res.Stop, Reason: "C001 Turtle System1 " + res.Side}
}

// DonchianBaseline is the simple Donchian breakout reference used for the
// same-bar comparison; it intentionally has no volatility stop.
func (k *KRAC001KRAClassicC001) DonchianBaseline(bars []domain.Bar) string {
	if k == nil || len(bars) < k.EntryLookback+1 {
		return ""
	}
	start := len(bars) - 1 - k.EntryLookback
	hi, lo := math.Inf(-1), math.Inf(1)
	for _, b := range bars[start : len(bars)-1] {
		if b.High > hi {
			hi = b.High
		}
		if b.Low < lo {
			lo = b.Low
		}
	}
	if bars[len(bars)-1].Close > hi {
		return "long"
	}
	if bars[len(bars)-1].Close < lo {
		return "short"
	}
	return ""
}
