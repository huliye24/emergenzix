package historical

import (
	"errors"
	"fmt"
	"math"
	"sort"
)

// SpearmanRankIC computes the Spearman rank correlation coefficient (rho) for two
// equally‑sized finite arrays of scores and corresponding realized target
// values. It implements the classic definition using average ranks for ties.
//
// The function returns the correlation coefficient rho, the sample size n,
// the total number of tied pairs found across both vectors, and an error when
// the input is invalid.
//
// Rules implemented:
//   - n >= 2, otherwise error.
//   - vectors must have identical length.
//   - No NaN or +/-Inf values allowed, error.
//   - If a vector has zero variance (i.e. all entries identical), correlation
//     is undefined – an error is returned.
//   - The ranking is performed independently for each vector. For a tie of
//     m equal values, each receives the average of their ordinal positions.
//   - The correlation is the Pearson correlation of the rank vectors in the
//     original paired order.
//   - O(n log n) time via sorting.
func T900x162SpearmanRankIC(scores, targets []float64) (rho float64, n int, tieCount int, err error) {
	if len(scores) != len(targets) {
		return 0, 0, 0, errors.New("scores and targets must have the same length")
	}
	n = len(scores)
	if n < 2 {
		return 0, 0, 0, errors.New("sample size must be at least two")
	}

	// Helper to rank a slice, returning ranks in original order. It also
	// reports the number of tied pairs in that vector.
	rank := func(vals []float64) ([]float64, int, error) {
		type item struct{ val, idx float64 }
		arr := make([]item, n)
		for i, v := range vals {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, 0, fmt.Errorf("value %g is NaN or Inf", v)
			}
			arr[i] = item{val: v, idx: float64(i)}
		}
		sort.Slice(arr, func(i, j int) bool { return arr[i].val < arr[j].val })

		ranks := make([]float64, n)
		ties := 0
		i := 0
		for i < n {
			j := i + 1
			for j < n && arr[j].val == arr[i].val {
				j++
			}
			avg := float64(i+j+1) / 2.0 // ranks are 1-indexed
			for k := i; k < j; k++ {
				ranks[int(arr[k].idx)] = avg
			}
			if groupSize := j - i; groupSize > 1 {
				ties += groupSize * (groupSize - 1) / 2
			}
			i = j
		}
		return ranks, ties, nil
	}

	rScore, tiesScore, er := rank(scores)
	if er != nil {
		return 0, 0, 0, er
	}
	rTarget, tiesTarget, er := rank(targets)
	if er != nil {
		return 0, 0, 0, er
	}

	tieCount = tiesScore + tiesTarget

	// Compute mean of ranks:
	sumScore, sumTarget := 0.0, 0.0
	for i := 0; i < n; i++ {
		sumScore += rScore[i]
		sumTarget += rTarget[i]
	}
	meanScore := sumScore / float64(n)
	meanTarget := sumTarget / float64(n)

	// Compute covariance and variances using ranks
	cov := 0.0
	varSqScore := 0.0
	varSqTarget := 0.0
	for i := 0; i < n; i++ {
		ds := rScore[i] - meanScore
		dt := rTarget[i] - meanTarget
		cov += ds * dt
		varSqScore += ds * ds
		varSqTarget += dt * dt
	}

	// Zero variance check
	if varSqScore == 0 || varSqTarget == 0 {
		return 0, 0, 0, errors.New("zero rank variance; correlation undefined")
	}
	denomVar := math.Sqrt(varSqScore * varSqTarget)
	if denomVar == 0 || math.IsNaN(denomVar) || math.IsInf(denomVar, 0) {
		return 0, 0, 0, errors.New("zero rank variance; correlation undefined")
	}
	rho = cov / denomVar
	if math.IsNaN(rho) || math.IsInf(rho, 0) {
		return 0, 0, 0, errors.New("non-finite rank correlation")
	}
	return rho, n, tieCount, nil
}
