package historical

import (
	"errors"
	"math"
	"sort"
)

type StratumSample struct {
	Stratum string
	Value   float64
}
type StratifiedResult struct {
	Weights, Means     map[string]float64
	Counts             map[string]int
	Estimate, Variance float64
	VarianceDefined    bool
}

// StratifiedEstimate keeps all declared weights. Variance assumes independent draws.
func StratifiedEstimate(rows []StratumSample, w map[string]float64, independent bool, tol float64) (StratifiedResult, error) {
	bad := errors.New("invalid stratified design or moment")
	finite := func(x float64) bool { return !math.IsInf(x, 0) && !math.IsNaN(x) }
	if len(w) == 0 || len(w) > 10000 || len(rows) > 1000000 || !finite(tol) || tol < 0 || tol >= 1 {
		return StratifiedResult{}, bad
	}
	ids := make([]string, 0, len(w))
	m2 := map[string]float64{}
	r := StratifiedResult{Weights: map[string]float64{}, Means: map[string]float64{}, Counts: map[string]int{}, VarianceDefined: independent}
	for id, a := range w {
		if id == "" || !finite(a) || a < 0 {
			return StratifiedResult{}, bad
		}
		ids = append(ids, id)
		r.Weights[id] = a
		r.Counts[id] = 0
	}
	sort.Strings(ids)
	for _, x := range rows {
		k := x.Stratum
		if _, ok := w[k]; !ok || !finite(x.Value) {
			return StratifiedResult{}, bad
		}
		r.Counts[k]++
		d := x.Value - r.Means[k]
		r.Means[k] += d / float64(r.Counts[k])
		m2[k] += d * (x.Value - r.Means[k])
		if !finite(m2[k]) || m2[k] < 0 {
			return StratifiedResult{}, bad
		}
	}
	sum := 0.
	for _, k := range ids {
		a := w[k]
		sum += a
		if a == 0 {
			continue
		}
		n := float64(r.Counts[k])
		if n == 0 {
			return StratifiedResult{}, bad
		}
		r.Estimate += a * r.Means[k]
		if n == 1 {
			r.VarianceDefined = false
		} else {
			r.Variance += a * a * m2[k] / (n - 1) / n
		}
	}
	if math.Abs(sum-1) > tol || !finite(r.Estimate) || !finite(r.Variance) {
		return StratifiedResult{}, bad
	}
	if !r.VarianceDefined {
		r.Variance = math.NaN()
	}
	return r, nil
}
func StratifiedMean(rows []StratumSample, w map[string]float64, independent bool, tol float64) (float64, float64, map[string]int, map[string]float64, error) {
	r, e := StratifiedEstimate(rows, w, independent, tol)
	return r.Estimate, math.Sqrt(r.Variance), r.Counts, r.Means, e
}
