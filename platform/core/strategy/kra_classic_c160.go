package strategy

// KRAClassicC160 is a deterministic offline research primitive for the
// "systematic shock identification" hypothesis (atomic task C160, issue #471).
//
// It is NOT a verified trading strategy and does NOT reproduce any named
// person's published method. Because the original source rules could not be
// objectively verified, this file implements one explicit, self-contained
// offline hypothesis:
//
//   - The caller supplies frozen bars for the target instrument plus peer
//     instruments in the same slice. Peer context is required; without it the
//     market/common component cannot be separated from an idiosyncratic move.
//   - If the target declines meaningfully and a strict majority of peers also
//     decline meaningfully, the event is classified as a market (systematic)
//     shock and a hypothetical short proposal is emitted.
//   - If the target declines but peers do not, the event is classified as a
//     single-asset anomaly and is placed in the reject/no-trade group (nil).
//   - Missing peer context, non-finite/out-of-range values, OHLC
//     inconsistencies, or conflicting timestamps return nil (UNKNOWN).
//
// All inputs are caller-supplied and never modified. The computation is
// deterministic, uses only the Go standard library and the domain package,
// and emits a Decision with RiskUSDT 0. The Decision is a diagnostic proposal
// only and grants no order authority.

import (
	"math"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	KRAC160kraC160MinBars    = 3
	KRAC160kraC160MinPeers   = 2
	KRAC160kraC160DeclinePct = 0.01
	KRAC160kraC160MaxPrice   = 1e12
	KRAC160kraC160MaxVolume  = 1e18
)

// KRAClassicC160 is a marker type for the systematic-shock primitive.
type KRAC160KRAClassicC160 struct{}

// Evaluate classifies a decline in instrument as either a systematic market
// shock (majority of peer instruments declining) or a single-asset anomaly.
// Bars must be sorted by CloseTime ascending within each instrument.
func (k *KRAC160KRAClassicC160) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if instrument == "" || len(bars) == 0 {
		return nil
	}

	// Group bars by instrument while verifying per-instrument ordering.
	byInstrument := make(map[string][]domain.Bar)
	lastClose := make(map[string]int64)
	for _, b := range bars {
		if !KRAC160kraC160ValidBar(b) {
			return nil
		}
		if prev, ok := lastClose[b.Instrument]; ok && b.CloseTime <= prev {
			return nil
		}
		lastClose[b.Instrument] = b.CloseTime
		byInstrument[b.Instrument] = append(byInstrument[b.Instrument], b)
	}

	target, ok := byInstrument[instrument]
	if !ok || len(target) < KRAC160kraC160MinBars {
		return nil
	}
	last := target[len(target)-1]
	targetReturn := (last.Close - target[0].Open) / target[0].Open
	// Require a meaningful, currently intact decline in the target.
	if targetReturn > -KRAC160kraC160DeclinePct || last.Close >= last.Open {
		return nil
	}

	peers, declining := 0, 0
	for sym, series := range byInstrument {
		if sym == instrument {
			continue
		}
		if len(series) < KRAC160kraC160MinBars {
			return nil // incomplete peer context -> UNKNOWN
		}
		r := (series[len(series)-1].Close - series[0].Open) / series[0].Open
		peers++
		if r <= -KRAC160kraC160DeclinePct {
			declining++
		}
	}
	if peers < KRAC160kraC160MinPeers {
		return nil // no market context -> UNKNOWN
	}
	// Single-asset anomaly: target falls but the broad market does not.
	if declining*2 <= peers {
		return nil
	}

	confidence := float64(declining) / float64(peers)
	if !KRAC160kraC160Finite(confidence) || confidence <= 0 || confidence > 1 {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       domain.Short,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     "C160 SystematicShock",
	}
}

func KRAC160kraC160ValidBar(b domain.Bar) bool {
	if b.Instrument == "" || b.CloseTime <= b.OpenTime {
		return false
	}
	for _, v := range []float64{b.Open, b.High, b.Low, b.Close} {
		if !KRAC160kraC160Finite(v) || v <= 0 || v > KRAC160kraC160MaxPrice {
			return false
		}
	}
	if b.High < b.Low || b.High < b.Open || b.High < b.Close || b.Low > b.Open || b.Low > b.Close {
		return false
	}
	if !KRAC160kraC160Finite(b.Volume) || b.Volume < 0 || b.Volume > KRAC160kraC160MaxVolume {
		return false
	}
	return true
}

func KRAC160kraC160Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
