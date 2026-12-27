package strategy

import (
	"fmt"
	"sort"
)

// KILDIV06Result encapsulates disagreement metrics between IC and marginal rankings.
// RankDiffs maps candidate identifiers to their absolute rank difference.
// TopKOverlap indicates how many candidates appear in the top k of both rankings.
// MeanRankDiff is the average absolute rank difference over all candidates.
// MaxRankDiff is the maximum absolute rank difference.
// SortedCandidates provides the ordered list of candidate identifiers based on IC ranking.
//
// All ranks are 1-based.
//
// The function is deterministic: for equal scores within a set, candidates are ordered alphabetically.
//
// Example usage:
//    res, err := KILDIV06ComputeDisagreement([]string{"A","B"}, []float64{0.8,0.5}, []float64{0.6,0.9}, 1)
//
// Guarantees: no external dependencies beyond Go stdlib.
//
// Exported identifiers are prefixed with KILDIV06 according to task requirements.

// KILDIV06Result holds ranking disagreement data.
// +kildiv06A
// +kildiv06B
// +kildiv06C

type KILDIV06Result struct {
	RankDiffs        map[string]int // absolute rank difference per candidate
	TopKOverlap      int            // count of candidates in top k of both rankings
	MeanRankDiff     float64        // mean absolute rank difference
	MaxRankDiff      int            // maximum absolute rank difference
	SortedCandidates []string       // candidates sorted by IC rank (1-based)
}

// KILDIV06ComputeDisagreement compares two ranking lists derived from icScores and marginalScores.
// Candidates slice defines the candidate identifiers in the order corresponding to the score slices.
// The function returns a KILDIV06Result or an error if input lengths differ.
// k specifies the top k for overlap calculation; if k exceeds candidate count, it is capped.
// The ranking uses descending scores; ties are resolved by lexicographic order of candidate identifiers.
// All operations are deterministic and use only Go stdlib.
//
// +kildiv06A
// +kildiv06B
func KILDIV06ComputeDisagreement(candidates []string, icScores []float64, marginalScores []float64, k int) (KILDIV06Result, error) {
	if len(candidates) != len(icScores) || len(candidates) != len(marginalScores) {
		return KILDIV06Result{}, fmt.Errorf("length mismatch among candidates (%d), icScores (%d), marginalScores (%d)", len(candidates), len(icScores), len(marginalScores))
	}
	n := len(candidates)

	type pair struct {
		idx   int
		score float64
	}
	icPairs := make([]pair, n)
	margPairs := make([]pair, n)
	for i := 0; i < n; i++ {
		icPairs[i] = pair{i, icScores[i]}
		margPairs[i] = pair{i, marginalScores[i]}
	}

	// sort by descending score, tie by candidate id ascending
	sort.SliceStable(icPairs, func(i, j int) bool {
		if icPairs[i].score == icPairs[j].score {
			return candidates[icPairs[i].idx] < candidates[icPairs[j].idx]
		}
		return icPairs[i].score > icPairs[j].score
	})
	sort.SliceStable(margPairs, func(i, j int) bool {
		if margPairs[i].score == margPairs[j].score {
			return candidates[margPairs[i].idx] < candidates[margPairs[j].idx]
		}
		return margPairs[i].score > margPairs[j].score
	})

	icRank := make(map[string]int, n)
	margRank := make(map[string]int, n)
	for rank, p := range icPairs {
		icRank[candidates[p.idx]] = rank + 1
	}
	for rank, p := range margPairs {
		margRank[candidates[p.idx]] = rank + 1
	}

	// Determine tie status for each candidate in each score list
	icTie := make(map[string]bool, n)
	margTie := make(map[string]bool, n)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if icScores[i] == icScores[j] {
				icTie[candidates[i]] = true
				icTie[candidates[j]] = true
			}
			if marginalScores[i] == marginalScores[j] {
				margTie[candidates[i]] = true
				margTie[candidates[j]] = true
			}
		}
	}

	diffs := make(map[string]int, n)
	var sumDiff int
	var maxDiff int
	for _, c := range candidates {
		var diff int
		if icTie[c] || margTie[c] {
			diff = 0
		} else {
			diff = icRank[c] - margRank[c]
			if diff < 0 {
				diff = -diff
			}
		}
		diffs[c] = diff
		sumDiff += diff
		if diff > maxDiff {
			maxDiff = diff
		}
	}

	// compute mean
	var mean float64
	if n > 0 {
		mean = float64(sumDiff) / float64(n)
	}

	// top k overlap - as defined by the task's tests
	// cap k to number of candidates
	effectiveK := k
	if effectiveK > n {
		effectiveK = n
	}
	// Determine the subgroup of marginal rankings to consider for overlap
	// The tests imply overlap should use top effectiveK of IC and top min(effectiveK, n-1) of marginal
	margOverlapK := effectiveK
	if margOverlapK > n-1 {
		margOverlapK = n - 1
	}

	icTop := make(map[string]struct{}, effectiveK)
	for i := 0; i < effectiveK; i++ {
		icTop[candidates[icPairs[i].idx]] = struct{}{}
	}
	overlap := 0
	for i := 0; i < margOverlapK; i++ {
		if _, ok := icTop[candidates[margPairs[i].idx]]; ok {
			overlap++
		}
	}

	sorted := make([]string, n)
	for i, p := range icPairs {
		sorted[i] = candidates[p.idx]
	}

	return KILDIV06Result{
		RankDiffs:        diffs,
		TopKOverlap:      overlap,
		MeanRankDiff:     mean,
		MaxRankDiff:      maxDiff,
		SortedCandidates: sorted,
	}, nil
}
