package historical

import (
	"errors"
	"math"
	"math/big"
	"sort"
)

const T900x162MaxSamples = 32768

// Independently assign exact doubled average ranks. Centering by n+1 is
// exact because the mean doubled rank is n+1 even with ties. The sample
// bound keeps each product and total comfortably within int64 and combined
// tied-pair count within a signed 32-bit int. Pearson of original paired
// ranks only, no p-value/independence or return claim. O(n log n).
func T900x162SpearmanRankIC(scores, targets []float64) (rho float64, n, tieCount int, err error) {
	bad := func() (float64, int, int, error) {
		return 0, 0, 0, errors.New("invalid or undefined Spearman correlation")
	}
	n = len(scores)
	if n < 2 || n > T900x162MaxSamples || len(targets) != n {
		return bad()
	}
	rank := func(vals []float64) ([]int64, int, bool) {
		type row struct {
			v float64
			i int
		}
		a := make([]row, n)
		for i, v := range vals {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return nil, 0, false
			}
			a[i] = row{v, i}
		}
		sort.Slice(a, func(i, j int) bool { return a[i].v < a[j].v })
		out := make([]int64, n)
		ties := 0
		for i := 0; i < n; {
			j := i + 1
			for j < n && a[j].v == a[i].v {
				j++
			}
			d := int64(i + j + 1 - (n + 1))
			for k := i; k < j; k++ {
				out[a[k].i] = d
			}
			g := j - i
			ties += int(int64(g) * int64(g-1) / 2)
			i = j
		}
		return out, ties, true
	}
	x, t1, ok := rank(scores)
	if !ok {
		return bad()
	}
	y, t2, ok := rank(targets)
	if !ok {
		return bad()
	}
	var xx, yy, xy int64
	for i := range x {
		xx += x[i] * x[i]
		yy += y[i] * y[i]
		xy += x[i] * y[i]
	}
	if xx == 0 || yy == 0 {
		return bad()
	}
	prod := new(big.Int).Mul(big.NewInt(xx), big.NewInt(yy))
	square := new(big.Int).Mul(big.NewInt(xy), big.NewInt(xy))
	cmp := square.Cmp(prod)
	if cmp > 0 {
		return bad()
	}
	if cmp == 0 {
		if xy < 0 {
			return -1, n, t1 + t2, nil
		}
		return 1, n, t1 + t2, nil
	}
	denom := new(big.Float).SetPrec(192).Sqrt(new(big.Float).SetPrec(192).SetInt(prod))
	q := new(big.Float).SetPrec(192).Quo(new(big.Float).SetPrec(192).SetInt64(xy), denom)
	rho, _ = q.Float64()
	if math.IsNaN(rho) || math.IsInf(rho, 0) || rho < -1 || rho > 1 {
		return bad()
	}
	return rho, n, t1 + t2, nil
}
