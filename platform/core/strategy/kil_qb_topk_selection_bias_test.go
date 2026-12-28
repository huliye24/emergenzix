package strategy

import (
	"math"
	"reflect"
	"sort"
	"testing"
)

func kilqb01Near(a, b float64) bool { return math.Abs(a-b) <= 1e-12*math.Max(1, math.Abs(b)) }
func TestKILQB01OriginalVarianceCounterexample(t *testing.T) {
	d := KILQB01Distribution{[]float64{0, 1}, []float64{.5, .5}}
	got, e := KILQB01Analyze(d, 2, 1, .5)
	if e != nil || got.PopulationMean != .5 || got.PopulationVariance != .25 || got.ExpectedAllSampleMean != .5 || got.AllSampleMeanVariance != .125 || got.ExpectedTopKMean != .75 || got.ExpectedTopKMax != .75 || got.ExpectedBlend != .75 || got.TopKMeanVariance != .1875 || got.BlendVariance != .1875 || got.Bias != .25 || got.OrderedSamples != 4 || got.PositiveSamples != 4 {
		t.Fatal(got, e)
	}
}
func TestKILQB01OriginalNaNCounterexample(t *testing.T) {
	valid := KILQB01Distribution{[]float64{0, 1}, []float64{.5, .5}}
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		for _, d := range []KILQB01Distribution{{[]float64{0, 1}, []float64{bad, .5}}, {[]float64{0, bad}, []float64{.5, .5}}} {
			if got, e := KILQB01Analyze(d, 2, 1, .5); e == nil || got.Status != KILQB01StatusInvalid || got.OrderedSamples != 0 {
				t.Fatal(got, e)
			}
		}
		if got, e := KILQB01Analyze(valid, 2, 1, bad); e == nil || got.Status != KILQB01StatusInvalid {
			t.Fatal(got, e)
		}
	}
}
func TestKILQB01FullMeanConstantNegativeAndAsymmetric(t *testing.T) {
	d := KILQB01Distribution{[]float64{-3, -1}, []float64{.25, .75}}
	full, e := KILQB01Analyze(d, 3, 3, 1)
	if e != nil || full.ExpectedBlend != -1.5 || full.Bias != 0 || full.ExpectedTopKMean != full.PopulationMean || full.BlendVariance != full.AllSampleMeanVariance {
		t.Fatal(full, e)
	}
	best, e := KILQB01Analyze(d, 2, 1, 0)
	// both -3 with .25^2, else -1.
	if e != nil || best.ExpectedTopKMax != -1.125 || best.ExpectedBlend != -1.125 || best.Bias != .375 {
		t.Fatal(best, e)
	}
	constant, e := KILQB01Analyze(KILQB01Distribution{[]float64{-math.MaxFloat64}, []float64{1}}, 3, 2, .3)
	if e != nil || constant.ExpectedBlend != -math.MaxFloat64 || constant.Bias != 0 || constant.PopulationVariance != 0 || constant.BlendVariance != 0 {
		t.Fatal(constant, e)
	}
	zero, e := KILQB01Analyze(KILQB01Distribution{[]float64{-2, 0, 4}, []float64{0, 0, 1}}, 2, 1, .5)
	if e != nil || zero.ExpectedBlend != 4 || zero.PositiveSupport != 1 || zero.PositiveSamples != 1 || zero.OrderedSamples != 9 {
		t.Fatal(zero, e)
	}
}

// Independent tiny ordered-sample reference sorts actual sampled reward values
// and sums probability-weighted raw first/second moments with float64.
// Fixtures use exactly representable probabilities and bounded small rewards.
func kilqb01Reference(d KILQB01Distribution, n, k int, beta float64) (mean [4]float64, variance [4]float64) {
	sample := make([]float64, n)
	var visit func(int, float64)
	visit = func(i int, p float64) {
		if i < n {
			for j, x := range d.Support {
				sample[i] = x
				visit(i+1, p*d.Probs[j])
			}
			return
		}
		copySample := append([]float64(nil), sample...)
		sort.Sort(sort.Reverse(sort.Float64Slice(copySample)))
		all, top := 0., 0.
		for j, x := range copySample {
			all += x
			if j < k {
				top += x
			}
		}
		all /= float64(n)
		top /= float64(k)
		max := copySample[0]
		for j, v := range []float64{all, top, max, beta*top + (1-beta)*max} {
			mean[j] += p * v
			variance[j] += p * v * v
		}
	}
	visit(0, 1)
	for i := range variance {
		variance[i] -= mean[i] * mean[i]
	}
	return
}
func TestKILQB01IndependentReferenceAndImmutable(t *testing.T) {
	for _, d := range []KILQB01Distribution{{[]float64{3, -7, 1}, []float64{.25, .25, .5}}, {[]float64{0, 1}, []float64{.75, .25}}} {
		before := KILQB01Distribution{append([]float64(nil), d.Support...), append([]float64(nil), d.Probs...)}
		for n := 1; n <= 4; n++ {
			for k := 1; k <= n; k++ {
				for _, beta := range []float64{0, .25, 1} {
					want, v := kilqb01Reference(d, n, k, beta)
					got, e := KILQB01Analyze(d, n, k, beta)
					if e != nil {
						t.Fatal(e)
					}
					for j, x := range []float64{got.ExpectedAllSampleMean, got.ExpectedTopKMean, got.ExpectedTopKMax, got.ExpectedBlend} {
						if !kilqb01Near(x, want[j]) {
							t.Fatal(n, k, beta, j, x, want[j])
						}
					}
					for j, x := range []float64{got.AllSampleMeanVariance, got.TopKMeanVariance, got.TopKMaxVariance, got.BlendVariance} {
						if !kilqb01Near(x, v[j]) {
							t.Fatal(n, k, beta, j, x, v[j])
						}
					}
					again, e := KILQB01Analyze(d, n, k, beta)
					if e != nil || again != got {
						t.Fatal("non-determinism", again, e)
					}
				}
			}
		}
		if !reflect.DeepEqual(before, d) {
			t.Fatal("input mutation")
		}
	}
}
func TestKILQB01BoundsInvalidAndOverflow(t *testing.T) {
	valid := KILQB01Distribution{[]float64{0, 1}, []float64{.5, .5}}
	cases := []struct {
		d    KILQB01Distribution
		n, k int
		b    float64
	}{
		{valid, 0, 1, .5}, {valid, 2, 0, .5}, {valid, 2, 3, .5}, {valid, 2, 1, -.1}, {valid, 2, 1, 1.1},
		{valid, int(^uint(0) >> 1), 1, .5}, {valid, 16, 1, .5}, // finite n but ordered cap
		{KILQB01Distribution{nil, nil}, 2, 1, .5}, {KILQB01Distribution{[]float64{0, 1}, []float64{1}}, 2, 1, .5},
		{KILQB01Distribution{[]float64{0, 1}, []float64{.4, .5}}, 2, 1, .5},
		{KILQB01Distribution{[]float64{0, 1}, []float64{-.1, 1.1}}, 2, 1, .5},
		{KILQB01Distribution{[]float64{1, 1}, []float64{.5, .5}}, 2, 1, .5},
		{KILQB01Distribution{[]float64{-math.MaxFloat64, math.MaxFloat64}, []float64{.5, .5}}, 2, 1, .5}, // variance outside float64
	}
	for i, c := range cases {
		got, e := KILQB01Analyze(c.d, c.n, c.k, c.b)
		if e == nil || got.Status != KILQB01StatusInvalid || got.OrderedSamples != 0 || got.Assumption != "" {
			t.Fatalf("case %d accepted or partial evidence %+v %v", i, got, e)
		}
	}
}

// Nonzero exact means, biases or variances must not silently round to
// signed zero. A smallest representable nonzero value remains supported.
func TestKILQB01SubnormalUnderflow(t *testing.T) {
	for _, tiny := range []float64{math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64} {
		d := KILQB01Distribution{[]float64{0, tiny}, []float64{.5, .5}}
		got, e := KILQB01Analyze(d, 2, 1, 0)
		if e == nil || got.Status != KILQB01StatusInvalid || got.OrderedSamples != 0 {
			t.Errorf("nonzero tiny attribution concealed: tiny=%g result=%+v err=%v", tiny, got, e)
		}
		// Constant smallest subnormal, zero true variance and bias, is representable.
		good, e := KILQB01Analyze(KILQB01Distribution{[]float64{tiny}, []float64{1}}, 2, 1, 0)
		if e != nil || good.PopulationMean != tiny || good.ExpectedBlend != tiny || good.PopulationVariance != 0 || good.Bias != 0 {
			t.Errorf("representable constant lost: %+v %v", good, e)
		}
	}
	// Symmetric small values have representable zero mean but positive exact
	// population variance below float64 range; this must also fail closed.
	got, e := KILQB01Analyze(KILQB01Distribution{[]float64{-1e-200, 1e-200}, []float64{.5, .5}}, 1, 1, 1)
	if e == nil || got.Status != KILQB01StatusInvalid || got.OrderedSamples != 0 {
		t.Errorf("underflowing positive variance concealed: %+v %v", got, e)
	}
	// sqrt(minsub) is exactly a binary power. Its square is representable minsub.
	r := math.Sqrt(math.SmallestNonzeroFloat64)
	good, e := KILQB01Analyze(KILQB01Distribution{[]float64{-r, r}, []float64{.5, .5}}, 1, 1, 1)
	if e != nil || good.PopulationMean != 0 || good.PopulationVariance != math.SmallestNonzeroFloat64 || good.AllSampleMeanVariance != math.SmallestNonzeroFloat64 || good.BlendVariance != math.SmallestNonzeroFloat64 || good.Bias != 0 {
		t.Errorf("representable subnormal variance lost: %+v %v", good, e)
	}
}
