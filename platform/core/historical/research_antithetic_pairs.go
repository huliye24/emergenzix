package historical

import (
	"errors"
	"math"
	"sort"
)

// AntitheticPair holds a matched ordinary/antithetic simulation output.
// Seed: unique id. Design: non-empty design status.
// A,B: outputs, must be finite.
// The library computes diagnostics: mean/variance of pair means,
// marginal variances of A and B, their covariance, and ratio to zero-covariance reference.
// Errors occur for insufficient data, duplicate seeds, mixed or empty design, or nonfinite values.

type AntitheticPair struct {
	Seed   int64
	Design string
	A      float64
	B      float64
}

type AntitheticMetrics struct {
	PairVariance, ZeroCovarianceReference float64
	PairMean                              []float64
	PairMeanMean                          float64
	PairMeanStd                           float64
	MarginalMeanA                         float64
	MarginalMeanB                         float64
	MarginalVarA                          float64
	MarginalVarB                          float64
	Covariance                            float64
	Ratio                                 float64
}

func AnalyzePairs(pairs []AntitheticPair) (*AntitheticMetrics, error) {
	if len(pairs) > 1000000 || len(pairs) < 2 {
		return nil, errors.New("at least two pairs required")
	}
	seedMap := make(map[int64]struct{})
	var design string
	for _, p := range pairs {
		if design == "" {
			design = p.Design
		} else if design != p.Design {
			return nil, errors.New("mixed design statuses")
		}
		if p.Design == "" {
			return nil, errors.New("empty design status")
		}
		if _, exists := seedMap[p.Seed]; exists {
			return nil, errors.New("duplicate seed")
		}
		seedMap[p.Seed] = struct{}{}
		if math.IsNaN(p.A) || math.IsNaN(p.B) || math.IsInf(p.A, 0) || math.IsInf(p.B, 0) {
			return nil, errors.New("nonfinite pair values")
		}
	}

	sumA, sumB, sumPair := 0.0, 0.0, 0.0
	for _, p := range pairs {
		sumA += p.A
		sumB += p.B
		sumPair += (p.A + p.B) / 2.0
	}
	n := float64(len(pairs))
	meanA := sumA / n
	meanB := sumB / n
	meanPair := sumPair / n

	var sumVarA, sumVarB, sumCov, sumVarPair float64
	for _, p := range pairs {
		diffA := p.A - meanA
		diffB := p.B - meanB
		diffPair := (p.A+p.B)/2.0 - meanPair
		sumVarA += diffA * diffA
		sumVarB += diffB * diffB
		sumCov += diffA * diffB
		sumVarPair += diffPair * diffPair
	}
	varA := sumVarA / (n - 1.0)
	varB := sumVarB / (n - 1.0)
	cov := sumCov / (n - 1.0)
	varPair := sumVarPair / (n - 1.0)
	stdPair := 0.0
	if varPair > 0 {
		stdPair = math.Sqrt(varPair)
	}
	denom := (varA + varB) / 4.0
	ratio := math.NaN()
	if denom != 0 {
		ratio = varPair / denom
	}
	pairMeans := make([]float64, len(pairs))
	for i, p := range pairs {
		pairMeans[i] = (p.A + p.B) / 2.0
	}
	sort.Float64s(pairMeans)
	for _, x := range []float64{meanA, meanB, meanPair, varA, varB, cov, varPair, denom} {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, errors.New("pair overflow")
		}
	}
	return &AntitheticMetrics{PairVariance: varPair, ZeroCovarianceReference: denom,
		PairMean:      pairMeans,
		PairMeanMean:  meanPair,
		PairMeanStd:   stdPair,
		MarginalMeanA: meanA,
		MarginalMeanB: meanB,
		MarginalVarA:  varA,
		MarginalVarB:  varB,
		Covariance:    cov,
		Ratio:         ratio,
	}, nil
}

// MatchedAntithetic checks every predeclared seed exactly once.
func MatchedAntithetic(design string, verified bool, seeds []int64, pairs []AntitheticPair) (*AntitheticMetrics, error) {
	bad := errors.New("unverified antithetic design or seed")
	if !verified || len(pairs) != len(seeds) || len(seeds) > 1000000 {
		return nil, bad
	}
	m := map[int64]bool{}
	for _, s := range seeds {
		if m[s] {
			return nil, bad
		}
		m[s] = true
	}
	for _, p := range pairs {
		if !m[p.Seed] || p.Design != design {
			return nil, bad
		}
		delete(m, p.Seed)
	}
	return AnalyzePairs(pairs)
}
