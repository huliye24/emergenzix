package historical

import (
    "errors"
    "math"
)

// TransitionEntropyResult holds per-row counts, per-row entropy and overall weighted entropy.
// Rows with zero outbound counts have Entropy set to NaN.
// The function returns an error if inputs are invalid.
//
// The vocabulary size is assumed to be the max of number of rows or cols and must be <=256.
// Counts must be nonnegative and the overall total must be >0.
// The function works with integer counts and computes conditional entropy per source state.
// Overall entropy is weighted by the frequency of each source state.
func ComputeTransitionEntropy(counts [][]int) (*TransitionEntropyResult, error) {
    nRows := len(counts)
    if nRows == 0 {
        return nil, errors.New("counts matrix has zero rows")
    }
    // Determine number of columns and vocab size
    nCols := 0
    for _, row := range counts {
        if len(row) > nCols {
            nCols = len(row)
        }
        if len(row) == 0 {
            return nil, errors.New("counts matrix has zero columns")
        }
    }
    vocab := nRows
    if nCols > vocab {
        vocab = nCols
    }
    if vocab > 256 {
        return nil, errors.New("vocabulary size exceeds 256")
    }
    if nRows > 256 {
        return nil, errors.New("vocabulary size exceeds 256")
    }
    for _, row := range counts {
        if len(row) != nRows {
            return nil, errors.New("counts matrix must be square")
        }
    }
    // Validate entries and compute totals
    rowTotals := make([]int, nRows)
    total := 0
    for i, row := range counts {
        if i >= vocab {
            return nil, errors.New("row index out of vocabulary bounds")
        }
        for j, val := range row {
            if val < 0 {
                return nil, errors.New("negative count")
            }
            if j >= vocab {
                return nil, errors.New("count index out of vocabulary bounds")
            }
            const maxInt = int(^uint(0) >> 1)
            if val > maxInt-rowTotals[i] || val > maxInt-total {
                return nil, errors.New("transition count total overflow")
            }
            rowTotals[i] += val
            total += val
        }
    }
    if total == 0 {
        return nil, errors.New("total count is zero")
    }
    // per-row entropy
    rowEntropies := make([]float64, nRows)
    for i, row := range counts {
        rtotal := rowTotals[i]
        if rtotal == 0 {
            rowEntropies[i] = math.NaN()
            continue
        }
        ent := 0.0
        for _, val := range row {
            if val == 0 {
                continue
            }
            p := float64(val) / float64(rtotal)
            ent -= p * math.Log2(p)
        }
        rowEntropies[i] = ent
    }
    // overall weighted entropy
    overall := 0.0
    totalFloat := float64(total)
    for i, rtotal := range rowTotals {
        if rtotal == 0 {
            continue
        }
        weight := float64(rtotal) / totalFloat
        overall += weight * rowEntropies[i]
    }
    return &TransitionEntropyResult{
        RowTotals:    rowTotals,
        RowEntropies: rowEntropies,
        TotalEntropy: overall,
    }, nil
}

// TransitionEntropyResult aggregates results.
type TransitionEntropyResult struct {
    RowTotals    []int
    RowEntropies []float64
    TotalEntropy float64
}
