package historical

import (
	"errors"
	"math"
)

// Accumulator accumulates count, mean, and second central moment (M2) for a stream of finite observations.
// It supports atomic Add and Merge operations. If an operation would produce an overflow or involve a
// non‑finite value, it returns an error and leaves the accumulator unchanged.
// The implementation follows Welford's algorithm with a stable merge variant.
// Population variance = M2 / N, Sample variance = M2 / (N-1).
// Undefined results for N==0 are returned as NaN.
//
// The state is safe for concurrent reads, but Add and Merge are not concurrent safe.
//
// Count provides the number of observations, using uint64.
// If a count would overflow (exceed math.MaxUint64), the operation returns an error.
//
// Mean returns the arithmetic mean; if no observations, NaN.
// M2 returns the second central moment; if no observations, NaN.
// SampleVariance returns M2/(N-1) if N>=2; otherwise NaN.
// PopulationVariance returns M2/N if N>0; otherwise NaN.

// Accumulator holds the accumulated moments.
// Zero value is a valid empty accumulator.

type Accumulator struct {
	Count uint64
	Mean  float64
	M2    float64
}

// Empty returns a new zeroed Accumulator.
func Empty() Accumulator {
	return Accumulator{}
}

// Add integrates a new finite observation.
// It returns an error if v is non‑finite or if the count would overflow.
// On error, state remains unchanged.
func (a *Accumulator) Add(v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return errors.New("non‑finite observation")
	}
	if a.Count == ^uint64(0) {
		return errors.New("count overflow")
	}
	n1 := float64(a.Count)
	nTot := n1 + 1.0
	delta := v - a.Mean
	meanNew := a.Mean + delta/nTot
	delta2 := v - meanNew
	prod := delta * delta2
	m2New := a.M2 + prod
	if !c214Finite(nTot, delta, meanNew, delta2, prod, m2New) {
		return errors.New("non-finite derived moment")
	}
	if m2New < 0 {
		return errors.New("negative second moment")
	}
	a.M2 = m2New
	a.Mean = meanNew
	a.Count++
	return nil
}

// Merge merges another accumulator into this one.
// It returns an error if the other accumulator contains non‑finite values or would overflow.
// On error, state remains unchanged.
func (a *Accumulator) Merge(other *Accumulator) error {
	if other == nil || other.Count == 0 {
		return nil
	}
	if !c214Finite(a.Mean, a.M2, other.Mean, other.M2) {
		return errors.New("non-finite state in accumulator")
	}
	if ^uint64(0)-a.Count < other.Count {
		return errors.New("count overflow on merge")
	}
	n1 := float64(a.Count)
	n2 := float64(other.Count)
	nTot := n1 + n2
	meanDiff := other.Mean - a.Mean
	// Combine moments using Chan's algorithm
	term := (meanDiff * meanDiff) * (n1 * n2 / nTot)
	m2New := a.M2 + other.M2 + term
	meanNew := a.Mean + meanDiff*n2/nTot
	if !c214Finite(n1, n2, nTot, meanDiff, term, m2New, meanNew) {
		return errors.New("non-finite derived merge moment")
	}
	if m2New < 0 {
		return errors.New("negative second moment on merge")
	}
	a.M2 = m2New
	a.Mean = meanNew
	a.Count += other.Count
	return nil
}

func c214Finite(values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// CountObservations returns the number of observations.
func (a Accumulator) CountObservations() uint64 {
	return a.Count
}

// MeanValue returns the arithmetic mean; NaN if no observations.
func (a Accumulator) MeanValue() float64 {
	if a.Count == 0 {
		return math.NaN()
	}
	return a.Mean
}

// SecondMoment returns the second central moment (M2); NaN if no observations.
func (a Accumulator) SecondMoment() float64 {
	if a.Count == 0 {
		return math.NaN()
	}
	return a.M2
}

// PopulationVariance returns M2 / N; NaN if N==0.
func (a Accumulator) PopulationVariance() float64 {
	if a.Count == 0 {
		return math.NaN()
	}
	return a.M2 / float64(a.Count)
}

// SampleVariance returns M2 / (N-1); NaN if N<2.
func (a Accumulator) SampleVariance() float64 {
	if a.Count < 2 {
		return math.NaN()
	}
	return a.M2 / float64(a.Count-1)
}
