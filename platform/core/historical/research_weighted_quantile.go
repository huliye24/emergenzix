package historical

import (
	"math"
	"math/big"
	"sort"
)

// WeightedQuantile returns the left inverse of the weighted empirical CDF.
// Zero mass is excluded, including at q=0. Binary64 weights are summed exactly.
type WeightedPoint struct{ Value, Weight float64 }

func WeightedQuantile(v []WeightedPoint, q float64) (float64, bool) {
	if len(v) > 100000 || q < 0 || q > 1 || math.IsNaN(q) {
		return 0, false
	}
	a := append([]WeightedPoint(nil), v...)
	var total, w big.Rat
	for _, x := range a {
		if x.Weight < 0 || math.IsInf(x.Value, 0) || math.IsNaN(x.Value) || w.SetFloat64(x.Weight) == nil {
			return 0, false
		}
		total.Add(&total, &w)
	}
	if total.Sign() == 0 {
		return 0, false
	}
	total.Mul(&total, w.SetFloat64(q))
	sort.SliceStable(a, func(i, j int) bool { return a[i].Value < a[j].Value })
	for _, x := range a {
		if x.Weight == 0 {
			continue
		}
		total.Sub(&total, w.SetFloat64(x.Weight))
		if total.Sign() <= 0 {
			return x.Value, true
		}
	}
	return 0, false
}
