package historical

import (
	"errors"
	"math"
	"math/big"
)

const T900x172MaxSamples = 100000

type T900x172PairedStats struct {
	N                                                                                                            int
	MeanCandidate, MeanReference, VarianceCandidate, VarianceReference, Covariance, Correlation, Beta, Intercept float64
	CorrelationDefined, BetaDefined                                                                              bool
}

// T900x172PairedCovarianceBeta computes exact central moments of binary64
// input using n*sum(x*y)-sum(x)*sum(y), then sample denominator n*(n-1).
// Exact arithmetic avoids rounded means losing variation or introducing
// spurious covariance; correlation uses a high-precision square root only
// after exact bounds and endpoints are established. All returned numerical
// fields are finite; a positive nonzero quantity that cannot be represented
// is rejected, not mislabeled as constant/undefined. Undefined flags solely
// reflect exact zero variance. No pairing, causal or allocation inference.
func T900x172PairedCovarianceBeta(candidate, reference []float64) (T900x172PairedStats, error) {
	bad := func() (T900x172PairedStats, error) {
		return T900x172PairedStats{}, errors.New("invalid pair or unrepresentable moment")
	}
	n := len(candidate)
	if n < 2 || n > T900x172MaxSamples || len(reference) != n {
		return bad()
	}
	var sx, sy, sxx, syy, sxy big.Rat
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	for i, v := range candidate {
		if !finite(v) || !finite(reference[i]) {
			return bad()
		}
		a, b := new(big.Rat).SetFloat64(v), new(big.Rat).SetFloat64(reference[i])
		sx.Add(&sx, a)
		sy.Add(&sy, b)
		sxx.Add(&sxx, new(big.Rat).Mul(a, a))
		syy.Add(&syy, new(big.Rat).Mul(b, b))
		sxy.Add(&sxy, new(big.Rat).Mul(a, b))
	}
	nn := int64(n)
	nr := big.NewRat(nn, 1)
	centered := func(sumprod, sa, sb *big.Rat) *big.Rat {
		return new(big.Rat).Sub(new(big.Rat).Mul(nr, sumprod), new(big.Rat).Mul(sa, sb))
	}
	vx, vy, cov := centered(&sxx, &sx, &sx), centered(&syy, &sy, &sy), centered(&sxy, &sx, &sy)
	if vx.Sign() < 0 || vy.Sign() < 0 {
		return bad()
	}
	mx, my := new(big.Rat).Quo(&sx, nr), new(big.Rat).Quo(&sy, nr)
	denom := big.NewRat(nn*(nn-1), 1)
	max := new(big.Rat).SetFloat64(math.MaxFloat64)
	display := func(x *big.Rat) (float64, bool) {
		if new(big.Rat).Abs(x).Cmp(max) > 0 {
			return 0, false
		}
		v, _ := x.Float64()
		return v, finite(v) && (v != 0 || x.Sign() == 0)
	}
	r := T900x172PairedStats{N: n}
	var ok bool
	if r.MeanCandidate, ok = display(mx); !ok {
		return bad()
	}
	if r.MeanReference, ok = display(my); !ok {
		return bad()
	}
	if r.VarianceCandidate, ok = display(new(big.Rat).Quo(vx, denom)); !ok {
		return bad()
	}
	if r.VarianceReference, ok = display(new(big.Rat).Quo(vy, denom)); !ok {
		return bad()
	}
	if r.Covariance, ok = display(new(big.Rat).Quo(cov, denom)); !ok {
		return bad()
	}
	if vy.Sign() > 0 {
		beta := new(big.Rat).Quo(cov, vy)
		intercept := new(big.Rat).Sub(mx, new(big.Rat).Mul(beta, my))
		if r.Beta, ok = display(beta); !ok {
			return bad()
		}
		if r.Intercept, ok = display(intercept); !ok {
			return bad()
		}
		r.BetaDefined = true
		if vx.Sign() > 0 {
			prod := new(big.Rat).Mul(vx, vy)
			square := new(big.Rat).Mul(cov, cov)
			cmp := square.Cmp(prod)
			if cmp > 0 {
				return bad()
			}
			if cmp == 0 {
				r.Correlation = float64(cov.Sign())
			} else {
				root := new(big.Float).SetPrec(256).Sqrt(new(big.Float).SetPrec(256).SetRat(prod))
				q := new(big.Float).SetPrec(256).Quo(new(big.Float).SetPrec(256).SetRat(cov), root)
				r.Correlation, _ = q.Float64()
				if !finite(r.Correlation) || r.Correlation < -1 || r.Correlation > 1 || r.Correlation == 0 && cov.Sign() != 0 {
					return bad()
				}
			}
			r.CorrelationDefined = true
		}
	}
	return r, nil
}
