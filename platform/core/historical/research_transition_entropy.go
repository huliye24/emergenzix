package historical

import (
	"errors"
	"math"
	"sort"
)

// TransitionEntropyResult summarizes the frozen categorical transition matrix.
// RowDefined explicitly distinguishes zero outbound rows; legacy RowEntropies
// uses NaN for those rows, not invented zero. Entropy is measured in bits.
// Counts are exact machine int under checked totals, vocabulary is n×n.
type TransitionEntropyResult struct {
	Vocabulary, Total int
	RowTotals         []int
	RowDefined        []bool
	RowEntropies      []float64
	TotalEntropy      float64
}

func t900x178Sum(xs []float64) float64 {
	// Sort only scratch terms; compensated summation minimizes order-dependent
	// error and makes a consistent vocabulary permutation deterministic.
	sort.Float64s(xs)
	var sum, c float64
	for _, x := range xs {
		y := x - c
		t := sum + y
		c = (t - sum) - y
		sum = t
	}
	return sum
}
func t900x178Bound(v, max float64) (float64, bool) {
	const tol = 1e-12
	if math.IsInf(v, 0) || math.IsNaN(v) || v < -tol || v > max+tol {
		return 0, false
	}
	if v <= 0 {
		return 0, true
	}
	if v > max {
		return max, true
	}
	return v, true
}

// ComputeTransitionEntropy computes descriptive H(next|current), not evidence
// that the observations are stationary, Markov or predictive. No smoothing.
func ComputeTransitionEntropy(counts [][]int) (*TransitionEntropyResult, error) {
	bad := func() (*TransitionEntropyResult, error) {
		return nil, errors.New("invalid transition matrix or entropy range")
	}
	k := len(counts)
	if k < 1 || k > 256 {
		return bad()
	}
	res := &TransitionEntropyResult{Vocabulary: k, RowTotals: make([]int, k), RowDefined: make([]bool, k), RowEntropies: make([]float64, k)}
	maxInt := int(^uint(0) >> 1)
	for i, row := range counts {
		if len(row) != k {
			return bad()
		}
		for _, n := range row {
			if n < 0 || n > maxInt-res.Total || n > maxInt-res.RowTotals[i] {
				return bad()
			}
			res.Total += n
			res.RowTotals[i] += n
		}
	}
	if res.Total == 0 {
		return bad()
	}
	weighted := make([]float64, 0, k)
	max := math.Log2(float64(k))
	for i, row := range counts {
		total := res.RowTotals[i]
		if total == 0 {
			res.RowEntropies[i] = math.NaN()
			continue
		}
		res.RowDefined[i] = true
		terms := make([]float64, 0, k)
		for _, n := range row {
			if n == 0 {
				continue
			}
			p := float64(n) / float64(total)
			var term float64
			if n > total/2 {
				// The dominant probability may round to 1 even when a rare transition
				// exists. Use the exact integer complement and log1p in that regime.
				other := float64(total-n) / float64(total)
				term = -p * math.Log1p(-other) / math.Ln2
			} else {
				term = -p * math.Log2(p)
			}
			terms = append(terms, term)
		}
		v, ok := t900x178Bound(t900x178Sum(terms), max)
		if !ok {
			return bad()
		}
		res.RowEntropies[i] = v
		weighted = append(weighted, float64(total)/float64(res.Total)*v)
	}
	v, ok := t900x178Bound(t900x178Sum(weighted), max)
	if !ok {
		return bad()
	}
	res.TotalEntropy = v
	return res, nil
}
