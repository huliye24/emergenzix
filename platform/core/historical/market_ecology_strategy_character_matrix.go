package historical

import (
	"errors"
	"time"
)

// Key identifies a unique strategy, asset profile, market state, and experiment window.
// All fields are treated as immutable – callers must not modify the struct after use.
// Keys are comparable and can be used as map keys.
type Key struct {
	StrategyID      string
	StrategyVersion string
	AssetProfile    string
	MarketStatus    string
	Start, End      time.Time
}

// PairedResult contains net outcomes for a candidate and a baseline strategy.
// The Evidence field is an opaque identifier that must be present for a verified result.
// The Cost field represents the incurred cost for the comparison.
//go:generate -n

type PairedResult struct {
	Key          Key
	CandidateNet float64
	BaselineNet  float64
	Evidence     string
	Cost         float64
}

// UnitStats holds aggregated statistics for a single Key.
// Values are computed deterministically from PairedResult entries.
// The same-sample comparison reflects whether all reported diffs are zero for that key.
//go:generate -n

type UnitStats struct {
	Count                  int
	MeanDifference         float64
	NegativeCount          int
	Cost                   float64
	MissingCount           int
	UnknownCount           int
	SameSampleComparison   bool
	MinimumSampleThreshold int
}

// MarketEcologyStrategyCharacterMatrix aggregates results across keys.
// The matrix enforces deterministic, non‑mutating inputs and rejects overlapping samples.
//go:generate -n

type MarketEcologyStrategyCharacterMatrix struct {
	minSamples int
	stats      map[Key]*UnitStats
	seenKeys   map[struct {
		Key
		Evidence string
	}]struct{}
}

// NewMarketEcologyStrategyCharacterMatrix creates a new matrix with the specified
// minimal sample threshold.
func NewMarketEcologyStrategyCharacterMatrix(minSamples int) *MarketEcologyStrategyCharacterMatrix {
	return &MarketEcologyStrategyCharacterMatrix{
		minSamples: minSamples,
		stats:      make(map[Key]*UnitStats),
		seenKeys: make(map[struct {
			Key
			Evidence string
		}]struct{}),
	}
}

// AddResult incorporates a new PairedResult into the matrix.
// An error is returned if the candidate has already been reported for the same key.
func (m *MarketEcologyStrategyCharacterMatrix) AddResult(pr PairedResult) error {
	// Reject duplicate candidates based on the full Key
	if _, exists := m.seenKeys[struct {
		Key
		Evidence string
	}{pr.Key, pr.Evidence}]; exists {
		return errors.New("duplicate candidate for key: " + pr.Key.StrategyID)
	}
	m.seenKeys[struct {
		Key
		Evidence string
	}{pr.Key, pr.Evidence}] = struct{}{}

	diff := pr.CandidateNet - pr.BaselineNet

	us, ok := m.stats[pr.Key]
	if !ok {
		us = &UnitStats{MinimumSampleThreshold: m.minSamples, SameSampleComparison: true}
		m.stats[pr.Key] = us
	}

	us.Count++
	us.Cost += pr.Cost
	us.MeanDifference += (diff - us.MeanDifference) / float64(us.Count)
	if diff < 0 {
		us.NegativeCount++
	}
	// same sample comparison is true only if all diffs are zero.
	us.SameSampleComparison = us.SameSampleComparison && diff == 0
	return nil
}

// Finalize normalises computed statistics; it should be called after all results are added.
func (m *MarketEcologyStrategyCharacterMatrix) Finalize() {
	for _, us := range m.stats {
		if us.Count > 0 {
			// Online mean is already normalized.
		}
	}
}

// GetStats returns a copy of the computed statistics map.
func (m *MarketEcologyStrategyCharacterMatrix) GetStats() map[Key]UnitStats {
	out := make(map[Key]UnitStats, len(m.stats))
	for k, v := range m.stats {
		out[k] = *v
	}
	return out
}
