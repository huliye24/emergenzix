package strategy

// KRAClassicC139 is a deterministic offline research primitive for the
// "short-term volume continuation" hypothesis (atomic task C139, issue #453).
//
// The AI-adapted interview that inspired the card is not the original author's
// interview; source rules are UNVERIFIED and are treated here as an explicit
// offline hypothesis, not a reproduction of any named person's strategy. The
// primitive pre-registers three conditions and then validates the subsequent
// path:
//
//   - Consolidation: the fixed quiet window immediately before the shock bar
//     must have narrow bar ranges relative to the shock bar.
//   - Price shock: the shock bar's open-to-close return magnitude must meet
//     the fixed threshold.
//   - Volume shock: the shock bar's volume must be a fixed multiple of the
//     average volume over the quiet window.
//
// Execution latency is modeled explicitly: the shock bar is the second-to-last
// bar and the last bar is the one-bar latency/confirmation bar. A false
// breakout on that latency bar (close back inside the shock bar, or an
// undercut of the shock bar extreme) rejects the candidate (nil). Only after a
// surviving latency bar is a hypothetical Decision emitted at the last closed
// bar; no future data is used.
//
// Non-finite/out-of-range values, OHLC inconsistencies, wrong-instrument bars,
// duplicate/out-of-order timestamps, insufficient history, or zero prior
// volume return nil. Inputs are never modified. Only the Go standard library
// and domain types are used; the Decision has RiskUSDT 0 and grants no order
// authority.

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	KRAC139kraC139ConsolBars     = 3
	KRAC139kraC139MinBars        = KRAC139kraC139ConsolBars + 2 // quiet window + shock + latency
	KRAC139kraC139ShockPct       = 0.02
	KRAC139kraC139VolumeMultiple = 2.0
	KRAC139kraC139QuietRatio     = 0.5
	KRAC139kraC139MaxPrice       = 1e12
	KRAC139kraC139MaxVolume      = 1e18
)

// KRAClassicC139 is a marker type for the volume-shock continuation primitive.
type KRAC139KRAClassicC139 struct{}

// Evaluate validates a pre-registered price/volume/consolidation setup on the
// second-to-last bar and its one-bar latency confirmation on the last bar.
// Bars must be sorted by CloseTime ascending and belong to instrument.
func (k *KRAC139KRAClassicC139) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if instrument == "" || len(bars) < KRAC139kraC139MinBars {
		return nil
	}
	if !KRAC139kraC139ValidSeries(bars, instrument) {
		return nil
	}

	n := len(bars)
	shock := bars[n-2]
	confirm := bars[n-1]
	prior := bars[n-2-KRAC139kraC139ConsolBars : n-2]

	sumVolume := 0.0
	maxRange := 0.0
	for _, b := range prior {
		sumVolume += b.Volume
		if r := b.High - b.Low; r > maxRange {
			maxRange = r
		}
	}
	avgVolume := sumVolume / float64(len(prior))
	if avgVolume <= 0 {
		return nil
	}

	shockReturn := (shock.Close - shock.Open) / shock.Open
	absShock := shockReturn
	if absShock < 0 {
		absShock = -absShock
	}
	if absShock < KRAC139kraC139ShockPct {
		return nil
	}
	shockRange := shock.High - shock.Low
	if shockRange <= 0 {
		return nil
	}
	if shock.Volume < KRAC139kraC139VolumeMultiple*avgVolume {
		return nil
	}
	if maxRange > KRAC139kraC139QuietRatio*shockRange {
		return nil // prior window was not consolidated
	}

	isLong := shockReturn > 0
	if isLong {
		// False breakout: latency bar closes back at/below the shock open or
		// undercuts the shock low.
		if confirm.Close <= shock.Open || confirm.Low < shock.Low {
			return nil
		}
	} else {
		if confirm.Close >= shock.Open || confirm.High > shock.High {
			return nil
		}
	}

	side := domain.Short
	if isLong {
		side = domain.Long
	}
	confidence := KRAC139kraC139Clamp01((shock.Volume / avgVolume) / 4.0)
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       side,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     "C139 VolumeShockContinue",
	}
}

func KRAC139kraC139ValidSeries(bars []domain.Bar, instrument string) bool {
	prevClose := int64(0)
	for i, b := range bars {
		if b.Instrument != instrument || b.CloseTime <= b.OpenTime {
			return false
		}
		if i > 0 && b.CloseTime <= prevClose {
			return false
		}
		for _, v := range []float64{b.Open, b.High, b.Low, b.Close} {
			if !KRAC139kraC139Finite(v) || v <= 0 || v > KRAC139kraC139MaxPrice {
				return false
			}
		}
		if b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
			return false
		}
		if !KRAC139kraC139Finite(b.Volume) || b.Volume < 0 || b.Volume > KRAC139kraC139MaxVolume {
			return false
		}
		prevClose = b.CloseTime
	}
	return true
}

func KRAC139kraC139Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func KRAC139kraC139Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
