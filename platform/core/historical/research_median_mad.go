package historical

import (
	"errors"
	"math"
	"sort"
)

type T900x166MedianMADResult struct {
	N          int
	Median     float64
	MAD        float64
	ScaledMAD  float64
	Degenerate bool
	Deviations []float64
}

func T900x166medianOfSorted(sorted []float64) float64 {
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	a, b := sorted[n/2-1], sorted[n/2]
	if (a > 0 && b > 0) || (a < 0 && b < 0) {
		return a + (b-a)/2
	}
	return a/2 + b/2
}

// MedianMAD returns a robust descriptive summary without dropping or clipping
// observations. A zero MAD is reported explicitly as degenerate.
func T900x166MedianMAD(values []float64) (T900x166MedianMADResult, error) {
	out := T900x166MedianMADResult{}
	if len(values) == 0 || len(values) > 1000000 {
		return out, errors.New("sample must be nonempty and bounded")
	}
	cp := make([]float64, len(values))
	for i, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return out, errors.New("non-finite sample value")
		}
		cp[i] = v
	}
	sort.Float64s(cp)
	med := T900x166medianOfSorted(cp)
	devs := make([]float64, len(values))
	absDevs := make([]float64, len(values))
	for i, v := range values {
		d := math.Abs(v - med)
		if math.IsNaN(d) || math.IsInf(d, 0) {
			return out, errors.New("non-finite deviation")
		}
		devs[i] = d
		absDevs[i] = d
	}
	sort.Float64s(absDevs)
	mad := T900x166medianOfSorted(absDevs)
	scaled := 1.4826 * mad
	if math.IsNaN(scaled) || math.IsInf(scaled, 0) {
		return out, errors.New("scaled MAD overflow")
	}
	out.N = len(values)
	out.Median = med
	out.MAD = mad
	out.ScaledMAD = scaled
	out.Degenerate = mad == 0
	out.Deviations = devs
	return out, nil
}
