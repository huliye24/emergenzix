package historical

import (
	"errors"
	"math"
	"math/big"
	"math/bits"
)

const maxCrossLagWork int64 = 10_000_000
const maxCrossLagResults int64 = 1_000_001

// LagCorrelation reports the exact overlap denominator. Corr is NaN for
// fewer than MinOverlap valid aligned samples or constant overlap.
// Positive lag k means x leads y, comparing x[t] to y[t+k].
type LagCorrelation struct {
	Lag  int
	N    int
	Corr float64
}

// CorrelationLags computes descriptive centered Pearson correlations for every
// lag, in ascending order. No lag selection, causality or trading signal.
// Float64 inputs are exact dyadics: integer centered moments avoid both
// catastrophic cancellation and overflow from squaring finite values. The
// two integer scales are exact powers of two and cancel from Pearson's ratio.
func CorrelationLags(x, y []float64, maxLag int, minOverlap ...int) ([]LagCorrelation, error) {
	if len(x) == 0 || len(x) != len(y) {
		return nil, errors.New("input slices must be non-empty and equal length")
	}
	if maxLag < 0 {
		return nil, errors.New("maxLag must be non-negative")
	}
	overlapMin := 2
	if len(minOverlap) > 1 {
		return nil, errors.New("at most one minOverlap")
	}
	if len(minOverlap) == 1 {
		if minOverlap[0] < 2 {
			return nil, errors.New("minOverlap must be at least 2")
		}
		overlapMin = minOverlap[0]
	}
	// Prove the work and result allocation bounds before multiplying or
	// converting to int. Works even with a caller's maximum native int.
	maxResults := maxCrossLagResults
	if byWork := maxCrossLagWork / int64(len(x)); byWork < maxResults {
		maxResults = byWork
	}
	if maxResults < 1 || int64(maxLag) > (maxResults-1)/2 {
		return nil, errors.New("cross-lag work or result count exceeds bounded maximum")
	}
	for i := range x {
		if math.IsNaN(x[i]) || math.IsInf(x[i], 0) || math.IsNaN(y[i]) || math.IsInf(y[i], 0) {
			return nil, errors.New("input contains non-finite value")
		}
	}
	sx, sy := crossLagScale(x), crossLagScale(y)
	result := make([]LagCorrelation, 0, 2*maxLag+1)
	n := len(x)
	for lag := -maxLag; lag <= maxLag; lag++ {
		startX, startY, length := 0, 0, 0
		if lag >= 0 {
			if lag < n {
				startY = lag
				length = n - lag
			}
		} else {
			if -lag < n {
				startX = -lag
				length = n + lag
			}
		}
		r := LagCorrelation{Lag: lag, N: length, Corr: math.NaN()}
		if length >= overlapMin {
			v, e := crossLagExactPearson(x[startX:startX+length], y[startY:startY+length], sx, sy)
			if e != nil {
				return nil, e
			}
			r.Corr = v
		}
		result = append(result, r)
	}
	return result, nil
}

// A finite binary64 is sign*mantissa*2^exponent. Removing trailing mantissa
// zeros shrinks integers for common exactly integral inputs.
func crossLagParts(v float64) (mant uint64, exp int, neg bool) {
	b := math.Float64bits(v)
	neg = b>>63 != 0
	eb := int((b >> 52) & 0x7ff)
	mant = b & ((uint64(1) << 52) - 1)
	exp = -1074
	if eb != 0 {
		mant |= uint64(1) << 52
		exp = eb - 1075
	}
	if mant == 0 {
		return 0, 0, false
	}
	tz := bits.TrailingZeros64(mant)
	return mant >> tz, exp + tz, neg
}
func crossLagScale(xs []float64) int {
	e := 0
	found := false
	for _, v := range xs {
		m, k, _ := crossLagParts(v)
		if m != 0 && (!found || k < e) {
			e = k
			found = true
		}
	}
	return e
}
func crossLagInteger(dst *big.Int, v float64, scale int) {
	m, e, neg := crossLagParts(v)
	dst.SetUint64(m)
	if m == 0 {
		return
	}
	dst.Lsh(dst, uint(e-scale))
	if neg {
		dst.Neg(dst)
	}
}
func crossLagExactPearson(xs, ys []float64, scaleX, scaleY int) (float64, error) {
	var sumX, sumY, sumXX, sumYY, sumXY, x, y, tmp big.Int
	for i := range xs {
		crossLagInteger(&x, xs[i], scaleX)
		crossLagInteger(&y, ys[i], scaleY)
		sumX.Add(&sumX, &x)
		sumY.Add(&sumY, &y)
		sumXX.Add(&sumXX, tmp.Mul(&x, &x))
		sumYY.Add(&sumYY, tmp.Mul(&y, &y))
		sumXY.Add(&sumXY, tmp.Mul(&x, &y))
	}
	var n, vx, vy, cov, prod, cov2 big.Int
	n.SetInt64(int64(len(xs)))
	vx.Sub(vx.Mul(&n, &sumXX), tmp.Mul(&sumX, &sumX))
	vy.Sub(vy.Mul(&n, &sumYY), tmp.Mul(&sumY, &sumY))
	cov.Sub(cov.Mul(&n, &sumXY), tmp.Mul(&sumX, &sumY))
	if vx.Sign() < 0 || vy.Sign() < 0 {
		return 0, errors.New("invalid exact centered variance")
	}
	if vx.Sign() == 0 || vy.Sign() == 0 {
		return math.NaN(), nil
	}
	if cov.Sign() == 0 {
		return 0, nil
	}
	prod.Mul(&vx, &vy)
	cov2.Mul(&cov, &cov)
	switch cov2.Cmp(&prod) {
	case 0:
		if cov.Sign() < 0 {
			return -1, nil
		}
		return 1, nil
	case 1:
		return 0, errors.New("invalid exact covariance bound")
	}
	// Convert only final ratio; exact integer moments may exceed binary64.
	// Round at high precision, reject nonzero underflow rather than quietly
	// declaring exact independence. Inputs are finite and work is bounded.
	den := new(big.Float).SetPrec(256).SetInt(&prod)
	den.Sqrt(den)
	ratio := new(big.Float).SetPrec(256).SetInt(&cov)
	ratio.Quo(ratio, den)
	v, _ := ratio.Float64()
	if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1 || v == 0 {
		return 0, errors.New("nonrepresentable correlation result")
	}
	return v, nil
}
