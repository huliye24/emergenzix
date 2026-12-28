package strategy

import (
	"errors"
	"math"
	"math/big"
	"sort"
)

const (
	KILQB01MaxSupport        = 16
	KILQB01MaxN              = 16
	KILQB01MaxOrderedSamples = 8192
	KILQB01MaxWork           = 1048576
	KILQB01StatusValid       = "SYNTHETIC_IID_DIAGNOSTIC"
	KILQB01StatusInvalid     = "INVALID"
)

// KILQB01Distribution is caller-supplied discrete reward support and
// probabilities, not historical samples or a fitted trading distribution.
type KILQB01Distribution struct{ Support, Probs []float64 }

type KILQB01Report struct {
	Status, Assumption                                                              string
	N, K, Support, PositiveSupport, OrderedSamples, PositiveSamples, WorkUpperBound int
	Beta, InputProbabilityMass                                                      float64
	PopulationMean, PopulationVariance                                              float64
	ExpectedAllSampleMean, AllSampleMeanVariance                                    float64
	ExpectedTopKMean, TopKMeanVariance                                              float64
	ExpectedTopKMax, TopKMaxVariance                                                float64
	ExpectedBlend, BlendVariance, Bias                                              float64
}
type kilqb01Atom struct {
	r, p  *big.Rat
	value float64
}
type kilqb01Moments struct{ first, second big.Rat }

func kilqb01Finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func kilqb01Invalid(reason string) (KILQB01Report, error) {
	return KILQB01Report{Status: KILQB01StatusInvalid}, errors.New(reason)
}
func kilqb01AddMoment(m *kilqb01Moments, x, w *big.Rat) {
	m.first.Add(&m.first, new(big.Rat).Mul(x, w))
	sq := new(big.Rat).Mul(x, x)
	sq.Mul(sq, w)
	m.second.Add(&m.second, sq)
}
func kilqb01Variance(m *kilqb01Moments) *big.Rat {
	return new(big.Rat).Sub(&m.second, new(big.Rat).Mul(&m.first, &m.first))
}
func kilqb01Round(x *big.Rat) (float64, bool) {
	v, _ := x.Float64()
	// A nonzero exact moment or bias rounded to signed zero is not a
	// representable zero result. Reject rather than hide the underflow.
	return v, kilqb01Finite(v) && !(v == 0 && x.Sign() != 0)
}

// KILQB01Analyze enumerates the bounded *ordered* iid sample space from the
// known distribution. Top-K max is the largest observed value (for any k>=1);
// blend=beta*topKmean+(1-beta)*topKmax. Bias is expected blend minus the true
// population mean, not a population-return estimate or trading recommendation.
// Binary64 inputs are converted to exact rationals; input mass must be within
// 1e-12 of one and is normalized by its exact sum (reported as InputProbabilityMass).
// Exact rational moments avoid overflow/cancellation while computing; nonfinite
// or nonrepresentable float64 results reject rather than emit partial evidence.
// Final finite values are rounded once. Work bounds are checked before recursion
// or allocation and use the full support, including zero-probability categories.
func KILQB01Analyze(dist KILQB01Distribution, n, k int, beta float64) (KILQB01Report, error) {
	m := len(dist.Support)
	if m < 1 || m > KILQB01MaxSupport || len(dist.Probs) != m || n < 1 || n > KILQB01MaxN || k < 1 || k > n || !kilqb01Finite(beta) || beta < 0 || beta > 1 {
		return kilqb01Invalid("invalid distribution shape/n/k/beta")
	}
	samples := 1
	for i := 0; i < n; i++ {
		if samples > KILQB01MaxOrderedSamples/m {
			return kilqb01Invalid("ordered enumeration cap exceeded")
		}
		samples *= m
	}
	// Conservative per-leaf arithmetic/branch work units; bounds are small fixed
	// ints and checked by division before multiplication.
	unit := n + 8*m + 32
	if samples > KILQB01MaxWork/unit {
		return kilqb01Invalid("work cap exceeded")
	}
	work := samples * unit
	atoms := make([]kilqb01Atom, m)
	seen := make(map[float64]bool, m)
	mass := new(big.Rat)
	positive := 0
	for i, x := range dist.Support {
		p := dist.Probs[i]
		if !kilqb01Finite(x) || !kilqb01Finite(p) || p < 0 || p > 1 || seen[x] {
			return kilqb01Invalid("invalid reward/support probability")
		}
		seen[x] = true
		atoms[i] = kilqb01Atom{new(big.Rat).SetFloat64(x), new(big.Rat).SetFloat64(p), x}
		mass.Add(mass, atoms[i].p)
		if p > 0 {
			positive++
		}
	}
	one := big.NewRat(1, 1)
	if mass.Sign() <= 0 || new(big.Rat).Abs(new(big.Rat).Sub(mass, one)).Cmp(big.NewRat(1, 1000000000000)) > 0 {
		return kilqb01Invalid("probability mass differs from one")
	}
	inputMass, ok := kilqb01Round(mass)
	if !ok {
		return kilqb01Invalid("probability mass not representable")
	}
	for i := range atoms {
		atoms[i].p.Quo(atoms[i].p, mass)
	}
	sort.Slice(atoms, func(i, j int) bool { return atoms[i].value > atoms[j].value })
	var pop kilqb01Moments
	for _, a := range atoms {
		kilqb01AddMoment(&pop, a.r, a.p)
	}
	br := new(big.Rat).SetFloat64(beta)
	invBeta := new(big.Rat).Sub(one, br)
	nRat, kRat := big.NewRat(int64(n), 1), big.NewRat(int64(k), 1)
	counts := make([]int, m)
	var moments [4]kilqb01Moments
	pathMass := new(big.Rat)
	visited := 0
	var enumerate func(int, *big.Rat)
	enumerate = func(depth int, prob *big.Rat) {
		if depth == n {
			visited++
			pathMass.Add(pathMass, prob)
			all, top := new(big.Rat), new(big.Rat)
			var max *big.Rat
			rem := k
			for i, a := range atoms {
				c := counts[i]
				if c == 0 {
					continue
				}
				if max == nil {
					max = a.r
				}
				all.Add(all, new(big.Rat).Mul(a.r, big.NewRat(int64(c), 1)))
				take := c
				if take > rem {
					take = rem
				}
				if take > 0 {
					top.Add(top, new(big.Rat).Mul(a.r, big.NewRat(int64(take), 1)))
					rem -= take
				}
			}
			all.Quo(all, nRat)
			top.Quo(top, kRat)
			blend := new(big.Rat).Mul(br, top)
			blend.Add(blend, new(big.Rat).Mul(invBeta, max))
			for i, value := range []*big.Rat{all, top, max, blend} {
				kilqb01AddMoment(&moments[i], value, prob)
			}
			return
		}
		for i, a := range atoms {
			if a.p.Sign() == 0 {
				continue
			}
			counts[i]++
			enumerate(depth+1, new(big.Rat).Mul(prob, a.p))
			counts[i]--
		}
	}
	enumerate(0, one)
	if visited == 0 || visited > samples || pathMass.Cmp(one) != 0 {
		return kilqb01Invalid("enumeration probability/count reconciliation failed")
	}
	popVar := kilqb01Variance(&pop)
	allVar := kilqb01Variance(&moments[0])
	// Independently reconcile enumeration with iid sample-mean moments.
	if moments[0].first.Cmp(&pop.first) != 0 || allVar.Cmp(new(big.Rat).Quo(popVar, nRat)) != 0 {
		return kilqb01Invalid("iid mean/variance reconciliation failed")
	}
	vars := [4]*big.Rat{allVar, kilqb01Variance(&moments[1]), kilqb01Variance(&moments[2]), kilqb01Variance(&moments[3])}
	for _, v := range vars {
		if v.Sign() < 0 {
			return kilqb01Invalid("negative exact variance")
		}
	}
	if popVar.Sign() < 0 {
		return kilqb01Invalid("negative exact population variance")
	}
	bias := new(big.Rat).Sub(&moments[3].first, &pop.first)
	values := []*big.Rat{&pop.first, popVar, &moments[0].first, vars[0], &moments[1].first, vars[1], &moments[2].first, vars[2], &moments[3].first, vars[3], bias}
	var out [11]float64
	for i, x := range values {
		v, good := kilqb01Round(x)
		if !good {
			return kilqb01Invalid("result outside finite float64 range")
		}
		out[i] = v
	}
	return KILQB01Report{Status: KILQB01StatusValid, Assumption: "DECLARED_IID_KNOWN_FINITE_DISTRIBUTION", N: n, K: k, Support: m, PositiveSupport: positive, OrderedSamples: samples, PositiveSamples: visited, WorkUpperBound: work, Beta: beta, InputProbabilityMass: inputMass, PopulationMean: out[0], PopulationVariance: out[1], ExpectedAllSampleMean: out[2], AllSampleMeanVariance: out[3], ExpectedTopKMean: out[4], TopKMeanVariance: out[5], ExpectedTopKMax: out[6], TopKMaxVariance: out[7], ExpectedBlend: out[8], BlendVariance: out[9], Bias: out[10]}, nil
}
