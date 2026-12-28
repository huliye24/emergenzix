package historical

import (
	"errors"
	"math"
)

type T900x172PairedStats struct {
	N                  int
	MeanCandidate      float64
	MeanReference      float64
	VarianceCandidate  float64
	VarianceReference  float64
	Covariance         float64
	Correlation        float64
	Beta               float64
	Intercept          float64
	CorrelationDefined bool
	BetaDefined        bool
}

// PairedCovarianceBeta reports descriptive paired statistics for frozen
// aligned scalar series. It makes no causal or allocation claim.
func T900x172PairedCovarianceBeta(candidate, reference []float64) (T900x172PairedStats, error) {
	out := T900x172PairedStats{}
	if len(candidate) != len(reference) || len(candidate) < 2 || len(candidate) > 1000000 {
		return out, errors.New("paired series must have equal length >= 2")
	}
	n := len(candidate)
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	meanC, meanR := 0.0, 0.0
	for i := 0; i < n; i++ {
		if !finite(candidate[i]) || !finite(reference[i]) {
			return out, errors.New("non-finite paired observation")
		}
		meanC += candidate[i] / float64(n)
		meanR += reference[i] / float64(n)
	}
	if !finite(meanC) || !finite(meanR) {
		return out, errors.New("mean overflow")
	}
	varC, varR, cov := 0.0, 0.0, 0.0
	for i := 0; i < n; i++ {
		dc := candidate[i] - meanC
		dr := reference[i] - meanR
		varC += dc * dc
		varR += dr * dr
		cov += dc * dr
	}
	denom := float64(n - 1)
	varC /= denom
	varR /= denom
	cov /= denom
	if !finite(varC) || !finite(varR) || !finite(cov) {
		return out, errors.New("variance or covariance overflow")
	}
	out.N = n
	out.MeanCandidate, out.MeanReference = meanC, meanR
	out.VarianceCandidate, out.VarianceReference, out.Covariance = varC, varR, cov
	if varC > 0 && varR > 0 {
		den := math.Sqrt(varC * varR)
		if den > 0 && finite(den) {
			out.Correlation = cov / den
			out.CorrelationDefined = finite(out.Correlation)
		}
	}
	if varR > 0 {
		out.Beta = cov / varR
		out.Intercept = meanC - out.Beta*meanR
		out.BetaDefined = finite(out.Beta) && finite(out.Intercept)
	}
	if !out.CorrelationDefined && out.Correlation != 0 {
		return out, errors.New("non-finite correlation")
	}
	return out, nil
}
