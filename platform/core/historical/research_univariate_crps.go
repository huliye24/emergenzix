package historical

import (
	"fmt"
	"math"
	"math/big"
	"sort"
)

// CRPSReport is an empirical CDF score in input-value units. SampleCount is
// the frozen forecast size; denominator is its square in the CDF formula,
// represented by SampleCount to avoid integer-square overflow.
type CRPSReport struct {
	Score                                         float64
	SampleCount, ValidSamples, CDFDenominatorRoot int
	Unit                                          string
}

// CRPSSummary integrates (F(x)-1{x>=observation})^2 over the real line.
// Sorting a copy and traversing adjacent distinct values takes O(n log n)
// comparisons and O(n) storage. Exact rational interval lengths and
// integer weights avoid cancellation, integer square overflow and false
// infinities from finite extreme input. No row is silently discarded.
func CRPSSummary(samples []float64, observation float64) (CRPSReport, error) {
	n := len(samples)
	r := CRPSReport{SampleCount: n, Unit: "input_value"}
	if n == 0 || n > 100000 || math.IsNaN(observation) || math.IsInf(observation, 0) {
		return r, fmt.Errorf("CRPS: 1..100000 samples and finite observation required")
	}
	for i, x := range samples {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return r, fmt.Errorf("CRPS: nonfinite sample %d", i)
		}
	}
	x := append([]float64(nil), samples...)
	sort.Float64s(x)
	sum, delta, loR, hiR := new(big.Rat), new(big.Rat), new(big.Rat), new(big.Rat)
	weight := new(big.Int)
	term := new(big.Rat)
	add := func(lo, hi float64, k int) {
		if k == 0 || hi <= lo {
			return
		}
		delta.Sub(hiR.SetFloat64(hi), loR.SetFloat64(lo))
		weight.SetInt64(int64(k))
		weight.Mul(weight, weight)
		term.SetInt(weight)
		term.Mul(term, delta)
		sum.Add(sum, term)
	}
	if observation < x[0] {
		add(observation, x[0], n)
	}
	for i := 1; i < n; i++ {
		lo, hi := x[i-1], x[i]
		if observation <= lo {
			add(lo, hi, n-i)
		} else if observation >= hi {
			add(lo, hi, i)
		} else {
			add(lo, observation, i)
			add(observation, hi, n-i)
		}
	}
	if observation > x[n-1] {
		add(x[n-1], observation, n)
	}
	weight.SetInt64(int64(n))
	weight.Mul(weight, weight)
	sum.Quo(sum, term.SetInt(weight))
	value, _ := sum.Float64()
	if math.IsInf(value, 0) || (value == 0 && sum.Sign() != 0) {
		return r, fmt.Errorf("CRPS: score outside representable range")
	}
	r.Score = value
	r.ValidSamples = n
	r.CDFDenominatorRoot = n
	return r, nil
}

func CRPS(samples []float64, observation float64) (float64, error) {
	r, e := CRPSSummary(samples, observation)
	return r.Score, e
}
