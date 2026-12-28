package historical

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"sort"
)

const MaxPlaceboWork = int64(10_000_000)
const MaxPlaceboSamples = 100000

// The samples are exact dyadic rational numbers. Convert each vector to
// common integer units (its own exponent), preserving even subnormals and
// opposite-sign extremes. Scaling cancels from Pearson.
func placeboDyadic(v []float64) ([]big.Int, bool) {
	type part struct {
		mant uint64
		exp  int
		neg  bool
	}
	p := make([]part, len(v))
	minExp := 0
	have := false
	for i, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, false
		}
		b := math.Float64bits(x)
		e := int((b >> 52) & 0x7ff)
		m := b & ((uint64(1) << 52) - 1)
		exp := -1074
		if e != 0 {
			m |= uint64(1) << 52
			exp = e - 1023 - 52
		}
		if m == 0 {
			continue
		}
		z := bits.TrailingZeros64(m)
		m >>= z
		exp += z
		p[i] = part{m, exp, b>>63 != 0}
		if !have || exp < minExp {
			minExp = exp
			have = true
		}
	}
	out := make([]big.Int, len(v))
	for i, q := range p {
		if q.mant == 0 {
			continue
		}
		out[i].SetUint64(q.mant)
		out[i].Lsh(&out[i], uint(q.exp-minExp))
		if q.neg {
			out[i].Neg(&out[i])
		}
	}
	return out, true
}
func placeboMoments(v []big.Int) (big.Int, big.Int) {
	var sum, squares, tmp big.Int
	for i := range v {
		sum.Add(&sum, &v[i])
		tmp.Mul(&v[i], &v[i])
		squares.Add(&squares, &tmp)
	}
	// n*sum(xÂ²) - sum(x)Â², exact and nonnegative.
	squares.Mul(&squares, big.NewInt(int64(len(v))))
	tmp.Mul(&sum, &sum)
	squares.Sub(&squares, &tmp)
	return sum, squares
}

type placeboExact struct {
	x, y            []big.Int
	product, center big.Int
	defined         bool
}

func placeboPrepare(x, y []float64) (placeboExact, bool) {
	if len(x) != len(y) || len(x) < 2 || len(x) > MaxPlaceboSamples {
		return placeboExact{}, false
	}
	a, ok := placeboDyadic(x)
	if !ok {
		return placeboExact{}, false
	}
	b, ok := placeboDyadic(y)
	if !ok {
		return placeboExact{}, false
	}
	sx, vx := placeboMoments(a)
	sy, vy := placeboMoments(b)
	p := placeboExact{x: a, y: b}
	p.product.Mul(&vx, &vy)
	p.center.Mul(&sx, &sy)
	p.defined = p.product.Sign() > 0
	return p, true
}
func (p *placeboExact) cov(shift int) *big.Int {
	var c, tmp big.Int
	n := len(p.x)
	for i := range p.x {
		tmp.Mul(&p.x[i], &p.y[(i+shift)%n])
		c.Add(&c, &tmp)
	}
	c.Mul(&c, big.NewInt(int64(n)))
	return c.Sub(&c, &p.center)
}
func placeboDisplay(c, d *big.Int) float64 {
	if c.Sign() == 0 {
		return 0
	}
	sq := new(big.Int).Mul(c, c)
	if sq.Cmp(d) == 0 {
		return float64(c.Sign())
	}
	a := new(big.Float).SetPrec(256).SetInt(c)
	b := new(big.Float).SetPrec(256).SetInt(d)
	b.Sqrt(b)
	a.Quo(a, b)
	v, _ := a.Float64()
	// Only exact mathematical +/-1 earns the displayed endpoint. The exact
	// covariance sign and comparison are reported separately when rounded.
	if v >= 1 {
		return math.Nextafter(1, 0)
	}
	if v <= -1 {
		return math.Nextafter(-1, 0)
	}
	return v
}

// Pearson is the legacy ordinal helper. NaN means invalid or undefined;
// no real chronological or inferential interpretation.
func Pearson(x, y []float64) float64 {
	p, ok := placeboPrepare(x, y)
	if !ok || !p.defined {
		return math.NaN()
	}
	return placeboDisplay(p.cov(0), &p.product)
}

// PlaceboResult describes the predetermined circular negative controls.
// Undefined numeric fields are NaN, not apparently measured zero.
// Defined flags, exact covariance signs and counts distinguish unknown,
// zero, and a tiny nonzero displayed as zero by binary64 conversion.
type PlaceboResult struct {
	Shifts                                                                                                   []int
	Observed                                                                                                 float64
	Placebo                                                                                                  []float64
	Min, Max, Fraction                                                                                       float64
	Scope, WrapConvention                                                                                    string
	ObservedDefined, RangeDefined, FractionDefined                                                           bool
	ObservedSamples, ObservedSign, ExpectedPlacebos, DefinedPlacebos, FractionNumerator, FractionDenominator int
	PlaceboDefined                                                                                           []bool
	PlaceboSamples, PlaceboSigns                                                                             []int
}

// ComputePlacebo computes the explicitly preregistered shifts 1..n-1.
// x[t] is paired with y[(t+shift)%n] across the full n samples. All shifts
// share exactly the same marginal variances, so the descriptive fraction
// compares exact absolute covariance numerators, not rounded correlations.
// This is a sensitivity diagnostic, never a p-value or executable signal.
func ComputePlacebo(x, y []float64, shifts []int) (*PlaceboResult, error) {
	n := len(x)
	if n < 3 || len(y) != n || n > MaxPlaceboSamples || len(shifts) == 0 || len(shifts) >= n {
		return nil, errors.New("invalid bounded placebo sample or shifts")
	}
	if int64(n) > MaxPlaceboWork/int64(len(shifts)+1) {
		return nil, errors.New("placebo work exceeds bounded maximum")
	}
	seen := map[int]bool{}
	for _, s := range shifts {
		if s < 1 || s >= n || seen[s] {
			return nil, fmt.Errorf("invalid or duplicate shift %d", s)
		}
		seen[s] = true
	}
	p, ok := placeboPrepare(x, y)
	if !ok {
		return nil, errors.New("placebo input must be finite")
	}
	ordered := append([]int(nil), shifts...)
	sort.Ints(ordered)
	r := &PlaceboResult{Shifts: ordered, Scope: "CIRCULAR_PLACEBO_SENSITIVITY_NOT_P_VALUE_OR_BACKTEST", WrapConvention: "x[t] with y[(t+shift)%n]", Observed: math.NaN(), Min: math.NaN(), Max: math.NaN(), Fraction: math.NaN(), ObservedSamples: n, ExpectedPlacebos: len(shifts), Placebo: make([]float64, len(shifts)), PlaceboDefined: make([]bool, len(shifts)), PlaceboSamples: make([]int, len(shifts)), PlaceboSigns: make([]int, len(shifts))}
	for i := range r.Placebo {
		r.Placebo[i] = math.NaN()
		r.PlaceboSamples[i] = n
	}
	if !p.defined {
		return r, nil
	}
	obs := p.cov(0)
	r.ObservedDefined = true
	r.ObservedSign = obs.Sign()
	r.Observed = placeboDisplay(obs, &p.product)
	var low, high *big.Int
	absolute := new(big.Int).Abs(obs)
	for i, s := range ordered {
		c := p.cov(s)
		r.Placebo[i] = placeboDisplay(c, &p.product)
		r.PlaceboDefined[i] = true
		r.PlaceboSigns[i] = c.Sign()
		r.DefinedPlacebos++
		if low == nil || c.Cmp(low) < 0 {
			low = new(big.Int).Set(c)
		}
		if high == nil || c.Cmp(high) > 0 {
			high = new(big.Int).Set(c)
		}
		if new(big.Int).Abs(c).Cmp(absolute) >= 0 {
			r.FractionNumerator++
		}
	}
	r.RangeDefined = true
	r.Min = placeboDisplay(low, &p.product)
	r.Max = placeboDisplay(high, &p.product)
	r.FractionDefined = true
	r.FractionDenominator = r.DefinedPlacebos
	r.Fraction = float64(r.FractionNumerator) / float64(r.FractionDenominator)
	return r, nil
}
