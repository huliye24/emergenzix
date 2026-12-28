package historical

import (
	"math"
	"math/big"
	"math/rand"
	"reflect"
	"testing"
)

func TestQuantile231(t *testing.T) {
	v := []WeightedPoint{{4, 1}, {0, 0}, {2, 1}, {2, 1}, {9, 1}}
	for i, y := range []float64{2, 2, 2, 4, 9} {
		x, ok := WeightedQuantile(v, float64(i)/4)
		if !ok || x != y || v[0].Value != 4 {
			t.Fatal(i, x)
		}
	}
	if x, ok := WeightedQuantile([]WeightedPoint{{1, math.MaxFloat64}, {2, math.MaxFloat64}, {3, 1}}, .5); !ok || x != 2 {
		t.Fatal(x)
	}
	for _, w := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, ok := WeightedQuantile([]WeightedPoint{{0, w}}, 1); ok {
			t.Fatal(w)
		}
	}
}

func TestWeightedQuantile231ReviewSignedZero(t *testing.T) {
	z := math.Copysign(0, -1)
	a := []WeightedPoint{{z, 1}, {0, 1}}
	b := []WeightedPoint{{0, 1}, {z, 1}}
	x, ok1 := WeightedQuantile(a, 0)
	y, ok2 := WeightedQuantile(b, 0)
	if !ok1 || !ok2 || math.Float64bits(x) != math.Float64bits(y) || math.Signbit(x) {
		t.Fatalf("signed zero depends on input order: %x %x", math.Float64bits(x), math.Float64bits(y))
	}
	for _, q := range []float64{z, .5, 1} {
		r, e := ResearchWeightedQuantile(a, q, "basis-point", "dimensionless")
		if e != nil || r.Status != ResearchWeightedQuantileOK || math.Signbit(r.Value) || math.Signbit(r.Quantile) {
			t.Fatal(r, e)
		}
	}
	if !math.Signbit(a[0].Value) {
		t.Fatal("mutated input zero")
	}
}

func TestWeightedQuantile231Denominators(t *testing.T) {
	v := []WeightedPoint{{9, .5}, {0, 0}, {2, .25}}
	r, e := ResearchWeightedQuantile(v, .5, "basis-point", "contracts")
	if e != nil || r.Status != ResearchWeightedQuantileOK || r.Value != 9 || r.Quantile != .5 ||
		r.ExpectedCount != 3 || r.PositiveWeightCount != 2 || r.ZeroWeightCount != 1 ||
		r.TotalWeightExact != "3/4" || r.TargetMassExact != "3/8" ||
		r.ValueUnit != "basis-point" || r.WeightUnit != "contracts" {
		t.Fatalf("%+v %v", r, e)
	}
	for _, q := range []float64{0, 1} {
		r, e = ResearchWeightedQuantile([]WeightedPoint{{-100, 0}, {8, 2}, {100, 0}}, q, "BTC", "unit-mass")
		if e != nil || r.Value != 8 || r.PositiveWeightCount != 1 || r.TotalWeightExact != "2" {
			t.Fatal(r, e)
		}
	}
}

func TestWeightedQuantile231UndefinedAndValidation(t *testing.T) {
	r, e := ResearchWeightedQuantile(nil, 0, "unit", "weight")
	if e != nil || r.Status != ResearchWeightedQuantileEmpty || r.ExpectedCount != 0 ||
		r.PositiveWeightCount != 0 || r.ZeroWeightCount != 0 || r.TotalWeightExact != "0" || r.TargetMassExact != "0" {
		t.Fatal(r, e)
	}
	r, e = ResearchWeightedQuantile([]WeightedPoint{{-3, 0}, {4, math.Copysign(0, -1)}}, 1, "unit", "weight")
	if e != nil || r.Status != ResearchWeightedQuantileZeroMass || r.ExpectedCount != 2 || r.PositiveWeightCount != 0 ||
		r.ZeroWeightCount != 2 || r.TotalWeightExact != "0" || r.TargetMassExact != "0" {
		t.Fatal(r, e)
	}
	for _, q := range []float64{-1, math.Nextafter(1, 2), math.NaN(), math.Inf(1), math.Inf(-1)} {
		r, e := ResearchWeightedQuantile([]WeightedPoint{{1, 1}}, q, "x", "w")
		if e == nil || r.Status != ResearchWeightedQuantileInvalid || r.TotalWeightExact != "" {
			t.Fatal(r, e)
		}
	}
	for _, bad := range []WeightedPoint{{1, -1}, {1, math.NaN()}, {1, math.Inf(1)}, {1, math.Inf(-1)}, {math.NaN(), 0}, {math.Inf(1), 0}, {math.Inf(-1), 1}} {
		v := []WeightedPoint{{3, 1}, bad}
		r, e := ResearchWeightedQuantile(v, .5, "x", "w")
		if e == nil || r.Status != ResearchWeightedQuantileInvalid || r.ExpectedCount != 2 ||
			r.TotalWeightExact != "" || r.PositiveWeightCount != 0 {
			t.Fatalf("partial/invalid result %+v %v", r, e)
		}
		if math.Float64bits(v[1].Value) != math.Float64bits(bad.Value) || math.Float64bits(v[1].Weight) != math.Float64bits(bad.Weight) {
			t.Fatal("invalid row mutated")
		}
	}
	for _, u := range []string{"", " ", " x", "x\n", string([]byte{0xff})} {
		if r, e := ResearchWeightedQuantile([]WeightedPoint{{1, 1}}, .5, u, "w"); e == nil || r.Status != ResearchWeightedQuantileInvalid {
			t.Fatal(r, e)
		}
		if r, e := ResearchWeightedQuantile([]WeightedPoint{{1, 1}}, .5, "x", u); e == nil || r.Status != ResearchWeightedQuantileInvalid {
			t.Fatal(r, e)
		}
	}
	if r, e := ResearchWeightedQuantile(make([]WeightedPoint, ResearchWeightedQuantileMaxPoints+1), .5, "x", "w"); e == nil || r.Status != ResearchWeightedQuantileInvalid {
		t.Fatal("budget", r, e)
	}
	// Exactly at the allowed count; only the final row has positive weight.
	v := make([]WeightedPoint, ResearchWeightedQuantileMaxPoints)
	v[len(v)-1] = WeightedPoint{3, 1}
	r, e = ResearchWeightedQuantile(v, 1, "x", "w")
	if e != nil || r.Status != ResearchWeightedQuantileOK || r.Value != 3 ||
		r.ExpectedCount != len(v) || r.PositiveWeightCount != 1 || r.ZeroWeightCount != len(v)-1 {
		t.Fatal(r, e)
	}
}

func TestWeightedQuantile231ExtremeMassAndValues(t *testing.T) {
	max, tiny := math.MaxFloat64, math.SmallestNonzeroFloat64
	v := []WeightedPoint{{-max, max}, {0, max}, {max, 1}}
	// Exact total 2*Max+1 means q=.5 is just beyond the first mass.
	r, e := ResearchWeightedQuantile(v, .5, "quote", "mass")
	var denominator, half big.Rat
	denominator.SetFloat64(max)
	denominator.Mul(&denominator, big.NewRat(2, 1))
	denominator.Add(&denominator, big.NewRat(1, 1))
	half.Quo(&denominator, big.NewRat(2, 1))
	if e != nil || r.Status != ResearchWeightedQuantileOK || r.Value != 0 ||
		r.TotalWeightExact != denominator.RatString() || r.TargetMassExact != half.RatString() {
		t.Fatal(r, e)
	}
	// A binary64 weight sum could lose the tiny upper tail, but q=1
	// includes it. Likewise q=tiny doesn't necessarily select the first row.
	tail := []WeightedPoint{{-max, 0}, {1, max}, {2, tiny}}
	r, e = ResearchWeightedQuantile(tail, 1, "quote", "mass")
	if e != nil || r.Value != 2 {
		t.Fatal("tail", r, e)
	}
	head := []WeightedPoint{{-max, tiny}, {max, max}}
	for _, tc := range []struct{ q, want float64 }{{0, -max}, {tiny, max}, {1, max}} {
		r, e = ResearchWeightedQuantile(head, tc.q, "quote", "mass")
		if e != nil || r.Value != tc.want {
			t.Fatal(tc, r, e)
		}
	}
	only := []WeightedPoint{{max, tiny}}
	r, e = ResearchWeightedQuantile(only, 1, "quote", "mass")
	tinyRat := new(big.Rat).SetFloat64(tiny)
	if e != nil || r.Value != max || r.TotalWeightExact != tinyRat.RatString() {
		t.Fatal(r, e)
	}
}

// Independent brute-force reference: integer arithmetic (weights have fixed
// 1/8 units; q is k/8). For EACH positive support candidate sum all weights at
// or below it by scanning the unsorted input, then take the smallest meeting
// the exact mass threshold. Unlike production it does not sort or decrement
// target mass; all arithmetic is small, exact signed integers.
func researchWeightedQuantileBrute231(v []WeightedPoint, k int64) (float64, bool) {
	var total int64
	for _, x := range v {
		total += int64(x.Weight * 8)
	}
	if total == 0 {
		return 0, false
	}
	best := math.Inf(1)
	for _, x := range v {
		if x.Weight == 0 {
			continue
		}
		var cum int64
		for _, y := range v {
			if y.Value <= x.Value {
				cum += int64(y.Weight * 8)
			}
		}
		if cum*8 >= total*k && x.Value < best {
			best = x.Value
		}
	}
	if best == 0 {
		best = 0
	}
	return best, !math.IsInf(best, 1)
}
func TestWeightedQuantile231BruteReferenceAndShuffle(t *testing.T) {
	rng := rand.New(rand.NewSource(231))
	for i := 0; i < 128; i++ {
		n := 1 + rng.Intn(40)
		v := make([]WeightedPoint, n)
		for j := range v {
			v[j] = WeightedPoint{float64(rng.Intn(19) - 9), float64(rng.Intn(9)) / 8}
		}
		before := append([]WeightedPoint(nil), v...)
		shuffled := append([]WeightedPoint(nil), v...)
		rng.Shuffle(n, func(a, b int) { shuffled[a], shuffled[b] = shuffled[b], shuffled[a] })
		for k := int64(0); k <= 8; k++ {
			want, ok := researchWeightedQuantileBrute231(v, k)
			r, e := ResearchWeightedQuantile(v, float64(k)/8, "value", "mass")
			r2, e2 := ResearchWeightedQuantile(shuffled, float64(k)/8, "value", "mass")
			if e != nil || e2 != nil || !reflect.DeepEqual(r, r2) || !reflect.DeepEqual(v, before) {
				t.Fatalf("permutation/mutation n=%d k=%d %+v %+v %v %v", n, k, r, r2, e, e2)
			}
			if !ok {
				if r.Status != ResearchWeightedQuantileZeroMass {
					t.Fatal(r)
				}
			} else if r.Status != ResearchWeightedQuantileOK || r.Value != want {
				t.Fatalf("reference n=%d k=%d got %+v want %v", n, k, r, want)
			}
			if r.ExpectedCount != n || r.PositiveWeightCount+r.ZeroWeightCount != n {
				t.Fatal("denominators", r)
			}
		}
	}
}
