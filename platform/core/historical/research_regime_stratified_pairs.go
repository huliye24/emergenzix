package historical

import (
	"errors"
)

// PairResult represents an evaluation of an opportunity in a specific regime bin.
// Valid Outcome values are "filled", "no_fill" or "skip". For "no_fill" and "skip" the NetDiff must be zero.
// NetDiff is an int64; may be positive, zero or negative.
// Each combination of Regime and Opportunity must be unique in the input slice.
type PairResult struct {
	Regime      string
	Opportunity string
	Outcome     string
	NetDiff     int64
}

// BinStat aggregates statistics for a regime bin.
// Count is the number of unique opportunities processed.
// MeanDiff is the arithmetic mean of NetDiff over all processed opportunities.
// PosCount, ZeroCount, NegCount are counts of net differences >0, ==0, <0 respectively.
// Known is true when at least one opportunity was processed for that bin.
type BinStat struct {
	Count      int
	MeanDiff   float64
	PosCount   int
	ZeroCount  int
	NegCount   int
	Known      bool
}

// StratifiedEvalSummary is the result of AttributeStratifiedEvaluation.
// It contains per-bin statistics and overall aggregated metrics.
// OverallCount is the total number of valid opportunities processed.
// WeightedMeanDifference is the overall mean of NetDiff across all opportunities.
// UnknownBins is a slice of regime IDs that were expected but had no data.
// In this implementation, UnknownBins is not computed as we cannot infer expected bins.
// It is retained for API compatibility.
// UnknownBins may be filled by callers if desired.
type StratifiedEvalSummary struct {
	BinStats               map[string]BinStat
	OverallCount           int
	WeightedMeanDifference float64
}

// AttributeStratifiedEvaluation validates the input slice of PairResult and
// aggregates statistics per regime bin. It returns an error if any input constraint is violated.
func AttributeStratifiedEvaluation(pairs []PairResult) (StratifiedEvalSummary, error) {
	var summary StratifiedEvalSummary
	summary.BinStats = make(map[string]BinStat)

	if len(pairs) == 0 {
		return summary, errors.New("no evaluation pairs provided")
	}

	seenOpp := make(map[string]struct{})
	// maps for per-bin counts and sums
	binCounts := make(map[string]int)
	binSums := make(map[string]int64)
	binPos := make(map[string]int)
	binZero := make(map[string]int)
	binNeg := make(map[string]int)

	for _, p := range pairs {
		// Validate required fields
		if p.Regime == "" {
			return summary, errors.New("Regime is required")
		}
		if p.Opportunity == "" {
			return summary, errors.New("Opportunity is required")
		}

		// Unique opportunity across all bins
		if _, exists := seenOpp[p.Opportunity]; exists {
			return summary, errors.New("duplicate Opportunity ID detected")
		}
		seenOpp[p.Opportunity] = struct{}{}

		// Validate outcome
		if p.Outcome != "filled" && p.Outcome != "no_fill" && p.Outcome != "skip" {
			return summary, errors.New("unknown Outcome value")
		}

		// no_fill or skip must have zero NetDiff
		if (p.Outcome == "no_fill" || p.Outcome == "skip") && p.NetDiff != 0 {
			return summary, errors.New("no_fill or skip must have NetDiff zero")
		}

		// Accumulate per-bin statistics with checked int64 addition.
		const maxInt64 = int64(^uint64(0) >> 1)
		const minInt64 = -maxInt64 - 1
		old := binSums[p.Regime]
		if (p.NetDiff > 0 && old > maxInt64-p.NetDiff) ||
			(p.NetDiff < 0 && old < minInt64-p.NetDiff) {
			return summary, errors.New("net outcome sum overflow")
		}
		binCounts[p.Regime]++
		binSums[p.Regime] = old + p.NetDiff
		switch {
		case p.NetDiff > 0:
			binPos[p.Regime]++
		case p.NetDiff == 0:
			binZero[p.Regime]++
		default:
			binNeg[p.Regime]++
		}
	}

	// Build BinStat map
	for regime, c := range binCounts {
		stat := BinStat{Count: c, Known: true}
		stat.MeanDiff = float64(binSums[regime]) / float64(c)
		stat.PosCount = binPos[regime]
		stat.ZeroCount = binZero[regime]
		stat.NegCount = binNeg[regime]
		summary.BinStats[regime] = stat
	}

	// Overall metrics
	summary.OverallCount = len(seenOpp)
	const maxInt64 = int64(^uint64(0) >> 1)
	const minInt64 = -maxInt64 - 1
	var totalSum int64
	for _, s := range binSums {
		if (s > 0 && totalSum > maxInt64-s) || (s < 0 && totalSum < minInt64-s) {
			return summary, errors.New("overall outcome sum overflow")
		}
		totalSum += s
	}
	if summary.OverallCount > 0 {
		summary.WeightedMeanDifference = float64(totalSum) / float64(summary.OverallCount)
	}

	return summary, nil
}
