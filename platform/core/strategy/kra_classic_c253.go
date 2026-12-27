package strategy

import (
	"math"
	"sort"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

const (
	// kraC253MinBars requires at least three aligned closes per member series.
	kraC253MinBars = 3
	// kraC253MinMembersPerSector requires at least two members per sector so a
	// sector's equal-weight strength is not a single-asset snapshot.
	kraC253MinMembersPerSector = 2
	// kraC253MinSectors requires at least two sectors to rank.
	kraC253MinSectors = 2
	// kraC253Saturation is the lead over the runner-up sector that maps to full
	// confidence (10 percentage points).
	kraC253Saturation = 0.10
	// kraC253TieEpsilon treats near-equal sector strengths as a tie so that
	// floating-point return arithmetic cannot manufacture a unique leader.
	kraC253TieEpsilon = 1e-9
)

// KRAClassicC253 is an offline research primitive for "crypto sector strength
// ranking". Sector membership is not inferred: the caller must supply the
// historically available members in SectorMembers. The primitive never looks
// ahead to classify assets into sectors, and a member listed in two sectors
// yields nil instead of guessing.
//
// Each member's return is measured from first to last close of the aligned
// series. A sector's strength is the equal-weight mean of its member returns.
// Evaluate returns a DecisionEnter Long for instrument only when its sector is
// the unique top-ranked sector (strictly stronger than every other sector);
// confidence grows with the lead over the runner-up sector. RiskUSDT is 0.
// Missing membership or bars, ambiguous classification, misaligned series,
// insufficient history, non-finite/out-of-range evidence and zero volume all
// yield nil (UNKNOWN / fail closed).
type KRAClassicC253 struct {
	// SectorMembers maps a sector label to the member symbols available as of
	// the evaluation timestamp. It is caller-supplied and frozen.
	SectorMembers map[string][]string
}

// Evaluate returns a long decision when instrument belongs to the uniquely
// strongest sector, or nil otherwise. Input bars are never modified.
func (k *KRAClassicC253) Evaluate(bars []domain.Bar, instrument string) *domain.Decision {
	if k == nil || instrument == "" || len(k.SectorMembers) == 0 || len(bars) == 0 {
		return nil
	}

	sectors := make([]string, 0, len(k.SectorMembers))
	for sector := range k.SectorMembers {
		sectors = append(sectors, sector)
	}
	sort.Strings(sectors)
	if len(sectors) < kraC253MinSectors {
		return nil
	}

	memberSector := make(map[string]string)
	sectorMembers := make(map[string][]string, len(sectors))
	for _, sector := range sectors {
		if sector == "" {
			return nil
		}
		for _, member := range k.SectorMembers[sector] {
			if member == "" {
				return nil
			}
			if previous, ok := memberSector[member]; ok {
				if previous != sector {
					return nil // ambiguous historical classification
				}
				continue // duplicate within the same sector
			}
			memberSector[member] = sector
			sectorMembers[sector] = append(sectorMembers[sector], member)
		}
		if len(sectorMembers[sector]) < kraC253MinMembersPerSector {
			return nil
		}
	}

	candidateSector, ok := memberSector[instrument]
	if !ok {
		return nil
	}

	series := make(map[string][]domain.Bar)
	for _, b := range bars {
		if _, needed := memberSector[b.Instrument]; !needed {
			continue
		}
		if !kraC253ValidBar(b) {
			return nil
		}
		series[b.Instrument] = append(series[b.Instrument], b)
	}
	targetSeries, ok := series[instrument]
	if !ok || len(targetSeries) < kraC253MinBars {
		return nil
	}
	n := len(targetSeries)

	for _, sector := range sectors {
		for _, member := range sectorMembers[sector] {
			s := series[member]
			if len(s) != n {
				return nil
			}
			for i := 0; i < n; i++ {
				if i > 0 && s[i].CloseTime <= s[i-1].CloseTime {
					return nil
				}
				if s[i].CloseTime != targetSeries[i].CloseTime {
					return nil
				}
			}
		}
	}

	strength := make(map[string]float64, len(sectors))
	for _, sector := range sectors {
		sum := 0.0
		for _, member := range sectorMembers[sector] {
			s := series[member]
			r := s[n-1].Close/s[0].Close - 1
			if !kraC253Finite(r) {
				return nil
			}
			sum += r
		}
		v := sum / float64(len(sectorMembers[sector]))
		if !kraC253Finite(v) {
			return nil
		}
		strength[sector] = v
	}

	candidateStrength := strength[candidateSector]
	runnerUp := math.Inf(-1)
	for _, sector := range sectors {
		if sector == candidateSector {
			continue
		}
		if candidateStrength-strength[sector] <= kraC253TieEpsilon {
			return nil
		}
		if strength[sector] > runnerUp {
			runnerUp = strength[sector]
		}
	}
	if math.IsInf(runnerUp, -1) {
		return nil
	}

	lead := candidateStrength - runnerUp
	confidence := 0.5 + 0.5*kraC253Clamp(lead/kraC253Saturation, 0, 1)
	if !kraC253Finite(confidence) {
		return nil
	}
	return &domain.Decision{
		Kind:       domain.DecisionEnter,
		Instrument: instrument,
		Side:       domain.Long,
		RiskUSDT:   0,
		Confidence: confidence,
		Reason:     "C253 SectorStrengthLeader",
	}
}

// kraC253Finite reports whether v is neither NaN nor an infinity.
func kraC253Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// kraC253ValidBar validates one completed bar without mutating it.
func kraC253ValidBar(b domain.Bar) bool {
	if b.Instrument == "" {
		return false
	}
	if !kraC253Finite(b.Open) || !kraC253Finite(b.High) ||
		!kraC253Finite(b.Low) || !kraC253Finite(b.Close) ||
		!kraC253Finite(b.Volume) {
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

// kraC253Clamp bounds v to [lo, hi].
func kraC253Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
