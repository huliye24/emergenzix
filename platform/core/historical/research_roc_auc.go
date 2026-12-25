package historical

import (
    "fmt"
    "math"
    "sort"
)

// RocAucResult holds the result of a ROC AUC calculation.
// AUC is the fraction of correctly ranked positive‑negative pairs
// with half credit for ties. Denominator is nPos*nNeg.
// Ties counts the number of positive‑negative pairs that have identical scores.
// NPositive and NNegative provide the counts per class.
// If either class is absent, the result is nil and an error is returned.
// If input is invalid (mismatched lengths, non‑finite scores, or
// labels other than 0 or 1), an error is returned.
//
// AUC is computed using a rank‑sum O(n log n) algorithm.
// It follows the Wilcoxon‑Mann‑Whitney formulation.
//
// Example usage:
//  res, err := RocAuc(scores, labels)
//  if err != nil { … }

type RocAucResult struct {
    AUC         float64
    NPositive   int
    NNegative   int
    Denominator int
    Ties        int
}

// RocAuc computes the ROC AUC for binary‑outcome model scores.
// Scores and labels must have equal length. Labels must be 0 or 1.
// Returns a RocAucResult or an error for invalid input.
const MaxROCAUCN = 1_000_000

func RocAuc(scores, labels []float64) (*RocAucResult, error) {
    if len(scores) != len(labels) {
        return nil, fmt.Errorf("mismatched lengths: %d scores, %d labels", len(scores), len(labels))
    }
    n := len(scores)
    if n == 0 {
        return nil, fmt.Errorf("no data provided")
    }
    if n > MaxROCAUCN {
        return nil, fmt.Errorf("sample size exceeds MaxROCAUCN")
    }
    // Count positives and negatives, validate labels.
    nPos, nNeg := 0, 0
    for _, l := range labels {
        if l == 0 {
            nNeg++
        } else if l == 1 {
            nPos++
        } else {
            return nil, fmt.Errorf("invalid label %v; only 0 or 1 allowed", l)
        }
    }
    if nPos == 0 || nNeg == 0 {
        return nil, fmt.Errorf("both classes must be present to compute AUC")
    }
    // Validate scores
    for _, s := range scores {
        if math.IsNaN(s) || math.IsInf(s, 0) {
            return nil, fmt.Errorf("score is non‑finite: %v", s)
        }
    }
    // Build slice of indices sorted by score descending.
    indices := make([]int, n)
    for i := range indices {
        indices[i] = i
    }
    sort.Slice(indices, func(i, j int) bool {
        return scores[indices[i]] > scores[indices[j]]
    })
    // Iterate and compute wins and ties as int64, checking overflow bounds.
    var wins, ties, positivesSoFar int64
    i := 0
    for i < n {
        // group of equal scores
        j := i
        for j < n && scores[indices[i]] == scores[indices[j]] {
            j++
        }
        // count positives and negatives in group
        var posInGroup, negInGroup int64
        for k := i; k < j; k++ {
            if labels[indices[k]] == 1 {
                posInGroup++
            } else {
                negInGroup++
            }
        }
        // each negative in this group pairs with all positives seen so far
        if negInGroup > 0 && positivesSoFar > (int64(^uint64(0)>>1)-wins)/negInGroup {
            return nil, fmt.Errorf("ROC wins overflow")
        }
        wins += negInGroup * positivesSoFar
        if posInGroup > 0 && negInGroup > (int64(^uint64(0)>>1)-ties)/posInGroup {
            return nil, fmt.Errorf("ROC ties overflow")
        }
        ties += posInGroup * negInGroup
        positivesSoFar += posInGroup
        i = j
    }
    denom64 := int64(nPos) * int64(nNeg)
    maxInt := int64(^uint(0) >> 1)
    if denom64 > maxInt {
        return nil, fmt.Errorf("ROC pair denominator overflow")
    }
    denom := int(denom64)
    auc := (float64(wins) + 0.5*float64(ties)) / float64(denom)
    return &RocAucResult{AUC: auc, NPositive: nPos, NNegative: nNeg, Denominator: denom, Ties: int(ties)}, nil
}
