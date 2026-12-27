package strategy

import (
	"math"
	"sort"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	// kraC255MinBars requires at least three aligned closes per series.
	kraC255MinBars = 3
	// kraC255MinMembers requires the target plus at least one sector peer.
	kraC255MinMembers = 2
	// kraC255Saturation is the excess return (over both baselines) that maps
	// to full confidence (10 percentage points).
	kraC255Saturation = 0.10
)

// KRAClassicC255 is an offline research primitive for "sector leader relative
// strength". Caller-supplied bars carry several instruments: every non-BTC
// instrument is treated as a sector member for the frozen as-of membership
// supplied by the caller, and "BTC"/"BTCUSDT" is the benchmark baseline. The
// primitive itself never infers or backfills membership, so using a
// future-classified universe would violate the research gate.
//
// Series must be aligned on the same CloseTime grid and at least three bars
// long. Returns are measured from first to last close. A DecisionEnter Long is
// returned only when the target is the strictly strongest member, and also
// exceeds both the equal-weight sector return and the BTC return. RiskUSDT is
// 0. Insufficient or misaligned series, missing BTC baseline, non-finite or
// invalid bars and zero volume all yield nil (UNKNOWN / fail closed).
type KRAClassicC255 struct{}

// Evaluate returns a long decision for a strict sector leader, or nil. Input
// bars are never modified.
func (k *KRAClassicC255) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if instrument == "" || kraC255IsBTC(instrument) || len(bars) == 0 {
		return nil
	}
	series := make(map[string][]domain.Bar)
	for _, b := range bars {
		if b.Instrument == "" || !kraC255ValidBar(b) {
			return nil
		}
		series[b.Instrument] = append(series[b.Instrument], b)
	}
	target, ok := series[instrument]
	if !ok || len(target) < kraC255MinBars {
		return nil
	}
	btcKey := ""
	if _, ok := series["BTCUSDT"]; ok {
		btcKey = "BTCUSDT"
	} else if _, ok := series["BTC"]; ok {
		btcKey = "BTC"
	}
	if btcKey == "" {
		return nil
	}
	n := len(target)

	names := make([]string, 0, len(series))
	for name := range series {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		s := series[name]
		if len(s) != n {
			return nil
		}
		for i := 0; i < n; i++ {
			if i > 0 && s[i].CloseTime <= s[i-1].CloseTime {
				return nil
			}
			if s[i].CloseTime != target[i].CloseTime {
				return nil
			}
		}
	}

	members := make([]string, 0, len(names))
	for _, name := range names {
		if !kraC255IsBTC(name) {
			members = append(members, name)
		}
	}
	if len(members) < kraC255MinMembers {
		return nil
	}
	returns := make(map[string]float64, len(members))
	for _, name := range members {
		s := series[name]
		r := s[n-1].Close/s[0].Close - 1
		if !kraC255Finite(r) {
			return nil
		}
		returns[name] = r
	}
	targetReturn, ok := returns[instrument]
	if !ok {
		return nil
	}

	sum := 0.0
	for _, name := range members {
		if name != instrument && returns[name] >= targetReturn {
			return nil
		}
		sum += returns[name]
	}
	equalWeight := sum / float64(len(members))
	btc := series[btcKey]
	btcReturn := btc[n-1].Close/btc[0].Close - 1
	if !kraC255Finite(equalWeight) || !kraC255Finite(btcReturn) {
		return nil
	}
	if !(targetReturn > equalWeight) || !(targetReturn > btcReturn) {
		return nil
	}

	excess := targetReturn - math.Max(equalWeight, btcReturn)
	confidence := 0.5 + 0.5*kraC255Clamp(excess/kraC255Saturation, 0, 1)
	if !kraC255Finite(confidence) {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       domain.Long,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     "C255 SectorLeaderRelativeStrength",
	}
}

// kraC255IsBTC reports whether name is a BTC benchmark series label.
func kraC255IsBTC(name string) bool {
	return name == "BTC" || name == "BTCUSDT"
}

// kraC255Finite reports whether v is neither NaN nor an infinity.
func kraC255Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// kraC255ValidBar validates one completed bar without mutating it.
func kraC255ValidBar(b domain.Bar) bool {
	if b.Instrument == "" {
		return false
	}
	if !kraC255Finite(b.Open) || !kraC255Finite(b.High) ||
		!kraC255Finite(b.Low) || !kraC255Finite(b.Close) ||
		!kraC255Finite(b.Volume) {
		return false
	}
	if b.Open <= 0 || b.High <= 0 || b.Low <= 0 || b.Close <= 0 || b.Volume <= 0 {
		return false
	}
	if b.High < b.Low || b.High < b.Open || b.High < b.Close ||
		b.Low > b.Open || b.Low > b.Close {
		return false
	}
	if b.CloseTime <= 0 || (b.OpenTime > 0 && b.CloseTime <= b.OpenTime) {
		return false
	}
	return true
}

// kraC255Clamp bounds v to [lo, hi].
func kraC255Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
