package historical

import (
	"math"
	"math/big"
)

const T900x181MaxPairs = 100000
const T900x181CollinearTolerance = 1e-12

// T900x181PartialCorrResult reports descriptive pairwise and one-control
// linear correlations. Status is ok, mismatch, budget, nonfinite,
// constant, or collinear. Partial is meaningful only on ok.
type T900x181PartialCorrResult struct {
	CorrelationXY, CorrelationXZ, CorrelationYZ, Partial float64
	N                                                    int
	Status                                               string
}

// t900x181Units converts a checked finite binary64 exactly to integer units of
// 2^-1074. The largest magnitude is 2098 bits. All sum/product sizes are bounded
// by MaxPairs, with no arbitrary-precision denominator growth.
func t900x181Units(dst *big.Int, x float64) {
	bits := math.Float64bits(x)
	e := (bits >> 52) & 0x7ff
	m := bits & ((uint64(1) << 52) - 1)
	if e != 0 {
		m |= uint64(1) << 52
	}
	dst.SetUint64(m)
	if e > 1 {
		dst.Lsh(dst, uint(e-1))
	}
	if bits>>63 != 0 {
		dst.Neg(dst)
	}
}

// Signed numerator divided by sqrt(positive squared denominator).
// Reject values outside [-1,1] by exact Cauchy-Schwarz check before conversion.
// The only approximate step is the square root at 256-bit precision followed
// by binary64 display. A nonzero coefficient unrepresentable as binary64
// is undefined rather than fabricated zero.
func t900x181Ratio(num, denSq *big.Int) (float64, bool) {
	if denSq.Sign() <= 0 {
		return 0, false
	}
	var square big.Int
	square.Mul(num, num)
	if square.Cmp(denSq) > 0 {
		return 0, false
	}
	if num.Sign() == 0 {
		return 0, true
	}
	a := new(big.Float).SetPrec(256).SetInt(num)
	b := new(big.Float).SetPrec(256).SetInt(denSq)
	b.Sqrt(b)
	a.Quo(a, b)
	x, _ := a.Float64()
	if !T900x181partialCorrelationFinite(x) || x == 0 || math.Abs(x) > 1 {
		return 0, false
	}
	return x, true
}

// T900x181ComputePartialCorrelation computes exact centered moment products
// Mij = n*sum(x_i*x_j)-sum(x_i)*sum(x_j) using dyadic integer arithmetic.
// Partial numerator = Mxy*Mzz-Mxz*Myz and denominator is sqrt(Dx*Dy)
// where Dx=Mxx*Mzz-Mxz^2 and Dy=Myy*Mzz-Myz^2. This is algebraically the
// centered Pearson formula, without rounding cancellation or product overflow.
// The original dimensionless denominator tolerance 1e-12 is checked exactly
// against squared normalized moments before any float conversion. Finite input
// only, bounded pair count, immutable slices, no pair drops or causal claim.
func T900x181ComputePartialCorrelation(x, y, z []float64) T900x181PartialCorrResult {
	n := len(x)
	r := T900x181PartialCorrResult{N: n}
	if n < 3 || len(y) != n || len(z) != n {
		r.Status = "mismatch"
		return r
	}
	if n > T900x181MaxPairs {
		r.Status = "budget"
		return r
	}
	var sums, u [3]big.Int
	var prod [3][3]big.Int
	var term, other big.Int
	for i := 0; i < n; i++ {
		for j, v := range [3]float64{x[i], y[i], z[i]} {
			if !T900x181partialCorrelationFinite(v) {
				r.Status = "nonfinite"
				return r
			}
			t900x181Units(&u[j], v)
			sums[j].Add(&sums[j], &u[j])
		}
		for j := 0; j < 3; j++ {
			for k := j; k < 3; k++ {
				term.Mul(&u[j], &u[k])
				prod[j][k].Add(&prod[j][k], &term)
			}
		}
	}
	var count big.Int
	count.SetInt64(int64(n))
	for j := 0; j < 3; j++ {
		for k := j; k < 3; k++ {
			prod[j][k].Mul(&prod[j][k], &count)
			term.Mul(&sums[j], &sums[k])
			prod[j][k].Sub(&prod[j][k], &term)
		}
	}
	xx, yy, zz := &prod[0][0], &prod[1][1], &prod[2][2]
	xy, xz, yz := &prod[0][1], &prod[0][2], &prod[1][2]
	if xx.Sign() <= 0 || yy.Sign() <= 0 || zz.Sign() <= 0 {
		r.Status = "constant"
		return r
	}
	var xxzz, yyzz, xxyy, dx, dy, den, rawDen, numerator big.Int
	xxzz.Mul(xx, zz)
	yyzz.Mul(yy, zz)
	xxyy.Mul(xx, yy)
	a, ok1 := t900x181Ratio(xy, &xxyy)
	b, ok2 := t900x181Ratio(xz, &xxzz)
	c, ok3 := t900x181Ratio(yz, &yyzz)
	if !ok1 || !ok2 || !ok3 {
		r.Status = "nonfinite"
		return r
	}
	r.CorrelationXY, r.CorrelationXZ, r.CorrelationYZ = a, b, c
	term.Mul(xz, xz)
	dx.Sub(&xxzz, &term)
	term.Mul(yz, yz)
	dy.Sub(&yyzz, &term)
	if dx.Sign() <= 0 || dy.Sign() <= 0 {
		r.Status = "collinear"
		return r
	}
	den.Mul(&dx, &dy)
	rawDen.Mul(&xxzz, &yyzz)
	tol := new(big.Rat).SetFloat64(T900x181CollinearTolerance)
	// Compare den/rawDen <= tol^2 without division or approximation.
	term.Mul(tol.Denom(), tol.Denom())
	term.Mul(&term, &den)
	other.Mul(tol.Num(), tol.Num())
	other.Mul(&other, &rawDen)
	if term.Cmp(&other) <= 0 {
		r.Status = "collinear"
		return r
	}
	numerator.Mul(xy, zz)
	term.Mul(xz, yz)
	numerator.Sub(&numerator, &term)
	value, ok := t900x181Ratio(&numerator, &den)
	if !ok {
		r.Status = "nonfinite"
		return r
	}
	r.Partial = value
	r.Status = "ok"
	return r
}
func T900x181partialCorrelationFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
