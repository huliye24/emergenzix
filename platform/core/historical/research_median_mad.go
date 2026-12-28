package historical

import (
	"errors"
	"math"
	"math/big"
	"sort"
)

const T900x166MaxSamples = 100000

type T900x166MedianMADResult struct {
	N                              int
	Median, MAD, ScaledMAD         float64
	Degenerate                     bool      // exact MAD zero, not rounded display zero
	Deviations                     []float64 // raw absolute deviation displays in original order
	ExactMedian, ExactMAD          string
	MADDisplayUnderflow            bool
	DeviationDisplayUnderflowCount int
}

func t900x166MedianSortedFloat(a []float64) *big.Rat {
	i := len(a) / 2
	m := new(big.Rat).SetFloat64(a[i])
	if len(a)%2 == 0 {
		m.Add(m, new(big.Rat).SetFloat64(a[i-1]))
		m.Quo(m, big.NewRat(2, 1))
	}
	return m
}
func t900x166MedianSortedRat(a []*big.Rat) *big.Rat {
	i := len(a) / 2
	m := new(big.Rat).Set(a[i])
	if len(a)%2 == 0 {
		m.Add(m, a[i-1])
		m.Quo(m, big.NewRat(2, 1))
	}
	return m
}

// T900x166MedianMAD is a descriptive frozen cohort summary. Exact binary64
// medians and absolute deviations avoid double rounding, preserving order and
// the mathematical distinction between zero and a positive MAD below the
// displayed range. Normal factor 1.4826 is only a scale convention. There is
// no standardized output or automatic anomaly threshold.
func T900x166MedianMAD(values []float64) (T900x166MedianMADResult, error) {
	bad := func() (T900x166MedianMADResult, error) {
		return T900x166MedianMADResult{}, errors.New("invalid sample or overflowing MAD output")
	}
	n := len(values)
	if n == 0 || n > T900x166MaxSamples {
		return bad()
	}
	cp := append([]float64(nil), values...)
	for i, v := range cp {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return bad()
		}
		if v == 0 {
			cp[i] = 0
		}
	}
	sort.Float64s(cp)
	med := t900x166MedianSortedFloat(cp)
	medDisplay, _ := med.Float64()
	max := new(big.Rat).SetFloat64(math.MaxFloat64)
	r := T900x166MedianMADResult{N: n, Median: medDisplay, ExactMedian: med.RatString(), Deviations: make([]float64, n)}
	deviations := make([]*big.Rat, n)
	for i, v := range values {
		d := new(big.Rat).Sub(new(big.Rat).SetFloat64(v), med)
		d.Abs(d)
		if d.Cmp(max) > 0 {
			return bad()
		}
		dv, _ := d.Float64()
		r.Deviations[i] = dv
		if dv == 0 && d.Sign() != 0 {
			r.DeviationDisplayUnderflowCount++
		}
		deviations[i] = d
	}
	sort.Slice(deviations, func(i, j int) bool { return deviations[i].Cmp(deviations[j]) < 0 })
	mad := t900x166MedianSortedRat(deviations)
	scaled := new(big.Rat).Mul(mad, big.NewRat(7413, 5000))
	if mad.Cmp(max) > 0 || scaled.Cmp(max) > 0 {
		return bad()
	}
	r.MAD, _ = mad.Float64()
	r.ScaledMAD, _ = scaled.Float64()
	r.ExactMAD = mad.RatString()
	r.Degenerate = mad.Sign() == 0
	r.MADDisplayUnderflow = r.MAD == 0 && !r.Degenerate
	return r, nil
}
