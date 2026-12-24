package historical

import (
	"errors"
	"math"
	"math/big"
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
	// 2200 bits cover the full binary64 exponent span plus the carry
	// from at most 100000 terms. Sum before dividing to preserve residuals.
	const sumPrecision = 2200
	sum := new(big.Float).SetPrec(sumPrecision)
	term := new(big.Float).SetPrec(sumPrecision)
	divisor := new(big.Float).SetPrec(sumPrecision)
	quot := new(big.Float).SetPrec(sumPrecision)
	divisor.SetInt64(int64(n))
	mean := func() float64 {
		v, _ := quot.Quo(sum, divisor).Float64()
		return v
	}
	for _, x := range differences {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return result, errors.New("non-finite difference")
		}
		sum.Add(sum, term.SetFloat64(x))
	}
	result.SampleMean = mean()
	r := rand.New(rand.NewSource(seed))
	p := 1 / meanBlockLength
	result.ReplicateMeans = make([]float64, replicates)
	for k := range result.ReplicateMeans {
		idx := r.Intn(n)
		sum.SetFloat64(differences[idx])
		for j := 1; j < n; j++ {
			idx = stationaryBootstrapNext(idx, n, p, r)
			sum.Add(sum, term.SetFloat64(differences[idx]))
		}
		result.ReplicateMeans[k] = mean()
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
