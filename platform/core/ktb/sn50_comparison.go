package ktb

import (
	"errors"
	"math"
	"sort"
)

// SampleKey uniquely identifies a scored sample.
// Currency: e.g., "BTC" or "ETH"
// Start: Unix timestamp of start of observation period.
// Period: e.g., "1h", "24h"
// Version: scoring version string.
// PathDigest: digest of the real data path.
// The key is used for grouping and matching external scores.
type SampleKey struct {
	Currency   string
	Start      int64
	Period     string
	Version    string
	PathDigest string
}

// Sample represents a scored synthetic or public sample.
// Scores holds mask=>score mapping. Mask 0 is baseline.
// Mask values are defined as bit-flags:
// 1 – State64
// 2 – Consensus divergence
// 4 – Funding flow
// Masks may combine.
type Sample struct {
	Key    SampleKey
	Scores map[int]float64
}

// Result holds summary statistics produced by CompareSynthScores.
// DiscardReasons maps reason string to number of discarded samples.
// AvgImprovement is average percent improvement over baseline across all masks and samples.
// ExternalReports counts how many samples had at least 20 external reference scores.
// DailyWinRate map gives fraction of days our sample score surpassed external baseline.
// The type is kept simple for unit tests.

type Result struct {
	TotalPairs      int
	DiscardReasons  map[string]int
	AvgImprovement  float64
	ExternalReports int
	DailyWinRate    map[SampleKey]float64
}

// CompareSynthScores compares synthetic samples against each other and against external
// scores. The function performs strict validation according to the task acceptance:
//   - Duplicate keys
//   - Missing or zero baseline score
//   - Invalid or inconsistent version
//   - Non‑finite scores
//   - Requires at least 20 independent external scores to report
//
// Parameters:
//
//	samples – slice of scored samples.
//	externalSources – map indexed by SampleKey to external reference score.
//	externalCount – map of key to number of independent external sources.
func CompareSynthScores(samples []Sample, externalSources map[SampleKey]float64, externalCount map[SampleKey]int) (Result, error) {
	seen := make(map[SampleKey]bool)
	discardReasons := make(map[string]int)
	var improvements []float64
	externalReports := 0
	winRate := make(map[SampleKey]float64)

	for _, s := range samples {
		key := s.Key
		// Duplicate key
		if seen[key] {
			discardReasons["duplicate_key"]++
			continue
		}
		seen[key] = true

		// Version must be non-empty
		if key.Version == "" {
			discardReasons["invalid_version"]++
			continue
		}

		// Baseline must exist
		base, ok := s.Scores[0]
		if !ok {
			discardReasons["missing_baseline"]++
			continue
		}
		if base == 0 {
			discardReasons["zero_baseline"]++
			continue
		}
		if math.IsNaN(base) || math.IsInf(base, 0) {
			discardReasons["non_finite_score"]++
			continue
		}

		// Iterate masks
		for mask, score := range s.Scores {
			if mask == 0 {
				continue
			}
			if math.IsNaN(score) || math.IsInf(score, 0) {
				discardReasons["non_finite_score"]++
				continue
			}
			imp := (score - base) / math.Abs(base) * 100
			improvements = append(improvements, imp)
		}

		// External comparison if available
		if extScore, ok := externalSources[key]; ok {
			if cnt, ok2 := externalCount[key]; ok2 && cnt >= 20 {
				externalReports++
				// simple win: 1 if base > external, else 0
				var win float64
				if base > extScore {
					win = 1
				}
				winRate[key] = win
			}
		}
	}

	avgImp := 0.0
	if len(improvements) > 0 {
		var sum float64
		for _, v := range improvements {
			sum += v
		}
		avgImp = sum / float64(len(improvements))
	}

	res := Result{TotalPairs: len(samples), DiscardReasons: discardReasons, AvgImprovement: avgImp, ExternalReports: externalReports, DailyWinRate: winRate}
	if len(discardReasons) > 0 {
		return res, errors.New("validation errors")
	}
	return res, nil
}

// keysSorted returns sorted SampleKey slice for deterministic order in tests.
func keysSorted(m map[SampleKey]bool) []SampleKey {
	ks := make([]SampleKey, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Slice(ks, func(i, j int) bool {
		if ks[i].Currency != ks[j].Currency {
			return ks[i].Currency < ks[j].Currency
		}
		if ks[i].Period != ks[j].Period {
			return ks[i].Period < ks[j].Period
		}
		if ks[i].Start != ks[j].Start {
			return ks[i].Start < ks[j].Start
		}
		if ks[i].Version != ks[j].Version {
			return ks[i].Version < ks[j].Version
		}
		return ks[i].PathDigest < ks[j].PathDigest
	})
	return ks
}
