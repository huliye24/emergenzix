package historical

import (
	"errors"
	"math"
	"math/rand"
	"sort"
)

// StationaryBootstrapReport describes the empirical replicate distribution of
// an aligned, ordered candidate-minus-baseline series. Percentiles are
// descriptive; weak-dependence and stationarity assumptions and selection
// effects matter. This report is not evidence of predictive edge or permission.
type StationaryBootstrapReport struct {
	SampleMean     float64   `json:"sample_mean"`
	ReplicateMeans []float64 `json:"replicate_means"`
	P025           float64   `json:"p025"`
	P975           float64   `json:"p975"`
}

type stationaryBootstrapRNG interface {
	Intn(int) int
	Float64() float64
}

// At every subsequent sample, restart at a uniformly drawn index with
// probability 1/L; otherwise continue the circular block.
func stationaryBootstrapNext(prev, n int, restartProbability float64, r stationaryBootstrapRNG) int {
	if r.Float64() < restartProbability {
		return r.Intn(n)
	}
	return (prev + 1) % n
}

// StationaryBootstrapPairedMean implements Politis-Romano stationary resampling
// on a fixed ordered series, using a local seeded RNG. Each replicate takes
// exactly n observations. Empirical percentiles use nearest rank (ceil(p*B)),
// with no distribution or significance guarantee.
func StationaryBootstrapPairedMean(differences []float64, seed int64, meanBlockLength float64, replicates int) (StationaryBootstrapReport, error) {
	var result StationaryBootstrapReport
	n := len(differences)
	const maxSamples = 100000
	const maxReplicates = 10000
	const maxWork = 10000000
	if n < 2 || n > maxSamples {
		return result, errors.New("sample size must be between 2 and 100000")
	}
	if math.IsNaN(meanBlockLength) || math.IsInf(meanBlockLength, 0) || meanBlockLength < 1 || meanBlockLength > float64(n) {
		return result, errors.New("mean block length out of range")
	}
	if replicates <= 0 || replicates > maxReplicates || n > maxWork/replicates {
		return result, errors.New("replicate work budget exceeded or invalid")
	}
	scale := 0.0
	for _, x := range differences {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return result, errors.New("non-finite difference")
		}
		if a := math.Abs(x); a > scale {
			scale = a
		}
	}
	// Scale first to bound the summation even for very large finite inputs.
	// Compensated sum keeps a deterministic summation order. The true mean
	// lies inside [-scale,scale]; clamp only a rounding excursion in the
	// normalized mean to avoid overflowing near MaxFloat64.
	mean := func(sum float64) float64 {
		return math.Max(-1, math.Min(1, sum/float64(n))) * scale
	}
	scaled := func(x float64) float64 {
		if scale == 0 {
			return 0
		}
		return x / scale
	}
	add := func(sum, correction, x float64) (float64, float64) {
		y := x - correction
		next := sum + y
		return next, (next - sum) - y
	}
	sum, correction := 0.0, 0.0
	for _, x := range differences {
		sum, correction = add(sum, correction, scaled(x))
	}
	result.SampleMean = mean(sum)
	r := rand.New(rand.NewSource(seed))
	p := 1 / meanBlockLength
	result.ReplicateMeans = make([]float64, replicates)
	for k := range result.ReplicateMeans {
		idx := r.Intn(n)
		sum, correction = add(0, 0, scaled(differences[idx]))
		for j := 1; j < n; j++ {
			idx = stationaryBootstrapNext(idx, n, p, r)
			sum, correction = add(sum, correction, scaled(differences[idx]))
		}
		result.ReplicateMeans[k] = mean(sum)
	}
	sorted := append([]float64(nil), result.ReplicateMeans...)
	sort.Float64s(sorted)
	rank := func(p float64) int {
		i := int(math.Ceil(p*float64(replicates))) - 1
		if i < 0 {
			return 0
		}
		return i
	}
	result.P025 = sorted[rank(0.025)]
	result.P975 = sorted[rank(0.975)]
	return result, nil
}
