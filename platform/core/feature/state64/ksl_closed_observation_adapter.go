package state64

import (
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"sort"
	"strings"
)

// BuildKSLClosedObservation adapts the existing descriptive State64 computation.
// The caller supplies completed bars and provenance; this function neither
// authenticates the source nor proves actual publication availability (Bar
// carries close time, not arrival time). Only closed eligible payloads are read.
// A successful observation conveys no account, order or execution authority.
func BuildKSLClosedObservation(instrument string, h4, d1 []domain.Bar, asOfMs int64, source, dataHash string) (domain.KSLClosedObservation, error) {
	var zero domain.KSLClosedObservation
	if instrument == "" || strings.TrimSpace(instrument) != instrument || asOfMs <= 0 {
		return zero, fmt.Errorf("invalid observation identity or cutoff")
	}
	// Validate routing for all supplied rows, but never validate numeric payload
	// of a future bar. Existing Compute selects/sorts its own eligible copy.
	check := func(rows []domain.Bar, interval string, step int64) error {
		seen := make(map[int64]bool)
		closes := make([]int64, 0, len(rows))
		var convention int64
		for _, b := range rows {
			if b.Instrument != instrument || b.Interval != interval {
				return fmt.Errorf("bar instrument or interval mismatch")
			}
			if b.CloseTime > asOfMs {
				continue
			}
			if b.OpenTime < 0 || b.CloseTime <= b.OpenTime || seen[b.CloseTime] {
				return fmt.Errorf("invalid or duplicate closed bar time")
			}
			// Existing historical inputs use both inclusive and exclusive close stamps;
			// do not rewrite either, and never advance the stated close timestamp.
			span := b.CloseTime - b.OpenTime
			if span != step && span != step-1 {
				return fmt.Errorf("invalid completed bar duration")
			}
			if convention != 0 && convention != span {
				return fmt.Errorf("mixed close timestamp convention")
			}
			convention = span
			seen[b.CloseTime] = true
			closes = append(closes, b.CloseTime)
			for _, v := range []float64{b.Open, b.High, b.Low, b.Close, b.Volume, b.QuoteVolume, b.TakerBuyQuote} {
				if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > math.MaxFloat64/32 {
					return fmt.Errorf("invalid numeric bar")
				}
			}
			if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.High < math.Max(b.Open, b.Close) || b.Low > math.Min(b.Open, b.Close) || b.High < b.Low || b.TakerBuyQuote > b.QuoteVolume {
				return fmt.Errorf("invalid closed bar values")
			}
		}
		sort.Slice(closes, func(i, j int) bool { return closes[i] < closes[j] })
		for j := 1; j < len(closes); j++ {
			if closes[j]-closes[j-1] != step {
				return fmt.Errorf("noncontiguous completed bar history")
			}
		}
		return nil
	}
	if err := check(h4, "4h", 14400000); err != nil {
		return zero, err
	}
	if err := check(d1, "1d", 86400000); err != nil {
		return zero, err
	}
	s, err := Compute(h4, d1, asOfMs)
	if err != nil {
		return zero, err
	}
	// CloseMs is the H4 event consumed by PAPER. A later daily close can
	// change the trend computed at asOfMs, but cannot be backdated to H4.
	if s.Last1DCloseMs > s.Last4HCloseMs {
		return zero, fmt.Errorf("daily close after observation close")
	}
	if math.IsNaN(s.ATR14) || math.IsInf(s.ATR14, 0) {
		return zero, fmt.Errorf("invalid computed state numeric result")
	}
	obs := domain.KSLClosedObservation{Instrument: instrument, AsOfMs: asOfMs, CloseMs: s.Last4HCloseMs, State: s.State, Label: s.Label, Side: s.Side(), Trend1D: s.Trend1D, Trend4H: s.Trend4H, Source: source, DataHash: dataHash, ContractVersion: domain.ContractVersionKslClosedObservation}
	if err := obs.Validate(); err != nil {
		return zero, err
	}
	return obs, nil
}
