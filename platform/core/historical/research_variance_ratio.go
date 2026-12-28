package historical

import (
	"errors"
	"math"
	"math/big"
)

const T900x174MaxWork = 10_000_000
const T900x174MaxSamples = 100000

// T900x174VarianceRatioReport describes caller-frozen chronological, equally
// spaced additive one-step increments. The []float64 input cannot prove
// spacing; caller must establish it. No second differencing, resampling,
// scaling correction, p-value, or predictive interpretation.
type T900x174VarianceRatioReport struct {
	N, Q, OverlapCount, OneDF, OverlapDF                      int
	OneMean, OverlapMean, OneVariance, OverlapVariance, Ratio float64
}
type t900x174Moments struct {
	n       int
	sum, sq big.Rat
}

func (m *t900x174Moments) add(x *big.Rat) {
	m.n++
	m.sum.Add(&m.sum, x)
	m.sq.Add(&m.sq, new(big.Rat).Mul(x, x))
}
func (m *t900x174Moments) mean() *big.Rat { return new(big.Rat).Quo(&m.sum, big.NewRat(int64(m.n), 1)) }
func (m *t900x174Moments) variance() *big.Rat {
	n := int64(m.n)
	numer := new(big.Rat).Sub(new(big.Rat).Mul(&m.sq, big.NewRat(n, 1)), new(big.Rat).Mul(&m.sum, &m.sum))
	return numer.Quo(numer, big.NewRat(n*(n-1), 1))
}

// The legacy signature is retained; input is already one-step increments.
func OverlapVarianceRatio(values []float64, q int) (float64, error) {
	r, e := T900x174OverlapVarianceRatio(values, q)
	return r.Ratio, e
}

// T900x174OverlapVarianceRatio uses sample variances with denominator n-1
// and m-1, m=n-q+1 overlapping rolling sums. Correlation between overlapping
// sums is not corrected and no Lo-MacKinlay statistical inference is made.
// Exact binary64 rationals preserve cancellation and avoid false zero variance;
// actual nonfinite rolling sums or unrepresentable output statistics reject.
func T900x174OverlapVarianceRatio(values []float64, q int) (T900x174VarianceRatioReport, error) {
	bad := func() (T900x174VarianceRatioReport, error) {
		return T900x174VarianceRatioReport{}, errors.New("invalid or unrepresentable overlapping variance ratio")
	}
	n := len(values)
	if n < 3 || n > T900x174MaxSamples || q < 2 || q >= n || n > T900x174MaxWork/q {
		return bad()
	}
	max := new(big.Rat).SetFloat64(math.MaxFloat64)
	representable := func(x *big.Rat) (float64, bool) {
		// Check exact finite range, and reject loss of a nonzero result.
		if new(big.Rat).Abs(x).Cmp(max) > 0 {
			return 0, false
		}
		y, _ := x.Float64()
		return y, !math.IsInf(y, 0) && !math.IsNaN(y) && (y != 0 || x.Sign() == 0)
	}
	var one, over t900x174Moments
	for _, v := range values {
		if math.IsInf(v, 0) || math.IsNaN(v) {
			return bad()
		}
		one.add(new(big.Rat).SetFloat64(v))
	}
	var running big.Rat
	for i, v := range values {
		running.Add(&running, new(big.Rat).SetFloat64(v))
		if i >= q {
			running.Sub(&running, new(big.Rat).SetFloat64(values[i-q]))
		}
		if i >= q-1 {
			if _, ok := representable(&running); !ok {
				return bad()
			}
			over.add(&running)
		}
	}
	v1, vq := one.variance(), over.variance()
	if v1.Sign() <= 0 || vq.Sign() < 0 {
		return bad()
	}
	denominator := new(big.Rat).Mul(v1, big.NewRat(int64(q), 1))
	ratio := new(big.Rat).Quo(vq, denominator)
	r := T900x174VarianceRatioReport{N: n, Q: q, OverlapCount: n - q + 1, OneDF: n - 1, OverlapDF: n - q}
	var ok bool
	if r.OneMean, ok = representable(one.mean()); !ok {
		return bad()
	}
	if r.OverlapMean, ok = representable(over.mean()); !ok {
		return bad()
	}
	if r.OneVariance, ok = representable(v1); !ok {
		return bad()
	}
	if r.OverlapVariance, ok = representable(vq); !ok {
		return bad()
	}
	if _, ok = representable(denominator); !ok {
		return bad()
	}
	if r.Ratio, ok = representable(ratio); !ok {
		return bad()
	}
	return r, nil
}
