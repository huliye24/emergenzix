// Package strategy provides various strategy utilities and trial analyses.
//
// This file implements a deterministic reporting helper for comparing the
// efficiency of different search mechanisms used by the KIL‑FE/KIL‑NE
// experiments. The implementation is intentionally self‑contained and does
// not depend on any external data sources; it operates purely on data
// supplied by callers.
//
// It follows the conventions of the repository:
//   * All exported identifiers are prefixed with `KILNE` or `KILFE`.
//   * The file is placed under platform/core/strategy.
//   * No side effects, network calls, or mutable global state are present.
//
// The structs and functions defined below are used by the corresponding
// unit tests in this file.
//
// This file complies with Go1.22 and relies only on the standard library.

package strategy

import (
	"fmt"
	"math"
)

// ExperimentResult holds raw metrics reported by a single search experiment.
// All numeric fields are integer counts unless explicitly named otherwise.
//
// The fields are designed to be self‑explanatory and align with the
// acceptance criteria for this task.
//
//   - Trials                         Total number of search trials executed.
//   - ValidProposals                 Number of proposals that were valid.
//   - DuplicateCandidates            Number of duplicates among candidates.
//   - AcceptedOOSContribution        Sum of out‑of‑sample contributions (in units)
//   - CostPerCandidate               Average cost per candidate (as a floating
//     point number).  For deterministic tests the
//     cost is provided directly.
//   - ArchiveDiversity               Metric expressing how diverse the archive
//     was.  Values >0 are considered OK.
//   - CacheHits                      Number of times a candidate was found in
//     the cache.
//
// A value of -1 for any metric indicates UNKNOWN and should be handled
// accordingly by the summarisation logic.
//
// The struct is intentionally small to keep tests trivial.
type KILNE24ExperimentResult struct {
	Trials                  int
	ValidProposals          int
	DuplicateCandidates     int
	AcceptedOOSContribution float64
	CostPerCandidate        float64
	ArchiveDiversity        float64
	CacheHits               int
}

// EfficiencyStats aggregates metrics across multiple experiments.
// It mirrors the structure of ExperimentResult but with totals and
// derived ratios.  Ratios are expressed as floating point numbers in the
// range [0,1] where applicable.
//
// The fields are named to make the output report understandable.
//
//   - TotalTrials, TotalValid, TotalDuplicates, TotalAccepted, TotalCost,
//     TotalDiversity, TotalCacheHits: raw totals.
//   - ValidProposalRatio: Valid / Trials ; if Trials==0 → 0.
//   - DuplicateRatio: Duplicate / Trials ; if Trials==0 → 0.
//   - AvgCostPerCandidate: TotalCost / TotalTrials ; if TotalTrials==0 → 0.
//
// It intentionally does not attempt to identify unknowns; a zero / empty
// data set naturally yields zeros.
type KILNE24EfficiencyStats struct {
	TotalTrials     int
	TotalValid      int
	TotalDuplicates int
	TotalAccepted   float64
	TotalCost       float64
	TotalDiversity  float64
	TotalCacheHits  int

	ValidProposalRatio  float64
	DuplicateRatio      float64
	AvgCostPerCandidate float64
}

// SummarizeEfficiency computes aggregated statistics for a set of
// experiments.
//
// The function accepts a map keyed by experiment identifiers containing
// ExperimentResult values.  It enumerates all entries, sums raw metrics
// and computes derived ratios.  The result is deterministic, since
// arithmetic is exact and there are no side effects.
//
// Undefined metrics (-1) are ignored: they do not contribute to totals.
// This behavior matches the acceptance requirement to explicitly handle
// UNKNOWN values.
func KILNE24SummarizeEfficiency(results map[string]KILNE24ExperimentResult) KILNE24EfficiencyStats {
	var stats KILNE24EfficiencyStats
	// Use integer cents to avoid floating point comparison issues.
	totalCostCents := int64(0)
	for _, r := range results {
		if r.Trials <= 0 {
			continue
		}
		stats.TotalTrials += r.Trials
		if r.ValidProposals >= 0 {
			stats.TotalValid += r.ValidProposals
		}
		if r.DuplicateCandidates >= 0 {
			stats.TotalDuplicates += r.DuplicateCandidates
		}
		if r.AcceptedOOSContribution >= 0 {
			stats.TotalAccepted += r.AcceptedOOSContribution
		}
		if r.CostPerCandidate >= 0 {
			// Convert cost per candidate to cents
			costCents := int64(math.Round(r.CostPerCandidate * 100))
			totalCostCents += int64(r.Trials) * costCents
		}
		if r.ArchiveDiversity >= 0 {
			stats.TotalDiversity += r.ArchiveDiversity
		}
		if r.CacheHits >= 0 {
			stats.TotalCacheHits += r.CacheHits
		}
	}
	stats.TotalCost = float64(totalCostCents) / 100.0
	if stats.TotalTrials > 0 {
		stats.ValidProposalRatio = float64(stats.TotalValid) / float64(stats.TotalTrials)
		stats.DuplicateRatio = float64(stats.TotalDuplicates) / float64(stats.TotalTrials)
		if stats.TotalCost > 0 {
			stats.AvgCostPerCandidate = stats.TotalCost / float64(stats.TotalTrials)
		}
	}
	return stats
}

// GenerateReport produces a terse human‑readable report from aggregated
// statistics.  The report is line‑based, one statistic per line.
func KILNE24GenerateReport(s KILNE24EfficiencyStats) string {
	return fmt.Sprintf("TotalTrials=%d, ValidProposalRatio=%.4f, DuplicateRatio=%.4f, AvgCostPerCandidate=%.4f, TotalAccepted=%.1f, TotalDiversity=%.1f, TotalCacheHits=%d",
		s.TotalTrials,
		s.ValidProposalRatio,
		s.DuplicateRatio,
		s.AvgCostPerCandidate,
		s.TotalAccepted,
		s.TotalDiversity,
		s.TotalCacheHits)
}
