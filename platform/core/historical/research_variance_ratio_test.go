package historical

import (
	"math"
	"testing"
)

func t900x174ApproxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestT900x174OverlapVarianceRatio_ZeroVariance(t *testing.T) {
	values := []float64{1, 1, 1, 1}
	if _, err := OverlapVarianceRatio(values, 2); err == nil {
		t.Fatalf("expected error for zero variance, got nil")
	}
}

func TestT900x174OverlapVarianceRatio_Linear(t *testing.T) {
	values := []float64{0, 1, 2, 3}
	if r, err := OverlapVarianceRatio(values, 2); err != nil || !t900x174ApproxEqual(r, 1.2, 1e-12) {
		t.Fatalf("linear increments ratio: %v %v", r, err)
	}
}

func TestT900x174OverlapVarianceRatio_Alternating(t *testing.T) {
	values := []float64{0, 1, 0, 1, 0}
	ratio, err := OverlapVarianceRatio(values, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !t900x174ApproxEqual(ratio, 0, 1e-12) {
		t.Fatalf("expected ratio 0, got %f", ratio)
	}
}

func TestT900x174OverlapVarianceRatio_Example(t *testing.T) {
	values := []float64{0, 1, 3, 6}
	ratio, err := OverlapVarianceRatio(values, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !t900x174ApproxEqual(ratio, 7.0/6, 1e-12) {
		t.Fatalf("expected ratio 7/6, got %f", ratio)
	}
}

func TestT900x174OverlapVarianceRatio_InvalidQ(t *testing.T) {
	values := []float64{0, 1, 2, 3}
	if _, err := OverlapVarianceRatio(values, 1); err == nil {
		t.Fatalf("expected error for q<2, got nil")
	}
	if _, err := OverlapVarianceRatio(values, 4); err == nil {
		t.Fatalf("expected error for q>=n, got nil")
	}
}

func TestT900x174OverlapVarianceRatio_InputImmutable(t *testing.T) {
	original := []float64{0, 1, 3, 6}
	copySlice := append([]float64(nil), original...)
	if _, err := OverlapVarianceRatio(copySlice, 2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, v := range original {
		if v != copySlice[i] {
			t.Fatalf("input mutated at index %d", i)
		}
	}
}

func TestT900x174OverlapVarianceRatioHandCalculation(t *testing.T) {
	values := []float64{1, 2, 3, 4}
	got, err := OverlapVarianceRatio(values, 2)
	if err != nil {
		t.Fatal(err)
	}
	const want = 1.2
	if !t900x174ApproxEqual(got, want, 1e-12) {
		t.Fatalf("hand variance ratio: got %v want %v", got, want)
	}
}

func TestT900x174OverlapVarianceRatioWorkLimit(t *testing.T) {
	values := make([]float64, 100001)
	if _, err := OverlapVarianceRatio(values, 100); err == nil {
		t.Fatal("excessive n*q work was accepted")
	}
}

func TestT900x174OverlapVarianceRatio_Deterministic(t *testing.T) {
	values := []float64{0, 1, 3, 6}
	r1, err1 := OverlapVarianceRatio(values, 2)
	r2, err2 := OverlapVarianceRatio(values, 2)
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected error: %v %v", err1, err2)
	}
	if !t900x174ApproxEqual(r1, r2, 1e-12) {
		t.Fatalf("deterministic test failed: %f vs %f", r1, r2)
	}
}

func TestT900x174InputAlreadyIncrements(t *testing.T) {
	r, e := OverlapVarianceRatio([]float64{1, 2, 3, 4}, 2)
	if e != nil || math.Abs(r-1.2) > 1e-12 {
		t.Fatal("one-step input must not be differenced again", r, e)
	}
}

func TestT900x174ReportAndBounds(t *testing.T) {
	r, e := T900x174OverlapVarianceRatio([]float64{1, 2, 3, 4}, 3)
	if e != nil || r.N != 4 || r.Q != 3 || r.OverlapCount != 2 || r.OneDF != 3 || r.OverlapDF != 1 || r.OneMean != 2.5 || r.OverlapMean != 7.5 || r.OneVariance != 5.0/3 || r.OverlapVariance != 4.5 || r.Ratio != .9 {
		t.Fatal(r, e)
	}
	for _, x := range [][]float64{{1, math.NaN(), 2}, {1, math.Inf(-1), 2}, {math.MaxFloat64, math.MaxFloat64, 0}, {1e200, -1e200, 0}, {math.SmallestNonzeroFloat64, 0, 1e-200}} {
		if r, e := T900x174OverlapVarianceRatio(x, 2); e == nil {
			t.Fatal("nonfinite or unrepresentable arithmetic", r, x)
		}
	}
	if _, e = T900x174OverlapVarianceRatio(make([]float64, T900x174MaxSamples+1), 2); e == nil {
		t.Fatal("size bound")
	}
}
func TestT900x174BruteForceReference(t *testing.T) {
	var seed uint64 = 17
	for trial := 0; trial < 128; trial++ {
		n := 3 + trial%11
		a := make([]float64, n)
		for i := range a {
			seed = seed*6364136223846793005 + 1
			a[i] = float64(int(seed>>60) - 8)
		}
		variance := func(x []float64) float64 {
			var sum float64
			for _, v := range x {
				sum += v
			}
			mean := sum / float64(len(x))
			var ss float64
			for _, v := range x {
				d := v - mean
				ss += d * d
			}
			return ss / float64(len(x)-1)
		}
		v := variance(a)
		for q := 2; q < n; q++ {
			s := make([]float64, n-q+1)
			for i := range s {
				for j := 0; j < q; j++ {
					s[i] += a[i+j]
				}
			}
			r, e := T900x174OverlapVarianceRatio(a, q)
			if v == 0 {
				if e == nil {
					t.Fatal("constant", r)
				}
				continue
			}
			want := variance(s) / (float64(q) * v)
			if e != nil || !t900x174ApproxEqual(r.Ratio, want, 1e-12) || r.OverlapCount != len(s) {
				t.Fatal(a, q, r, e, want)
			}
		}
	}
	// Large common offset: exact integer-lattice moments retain small increments.
	x := []float64{1e16, 1e16 + 2, 1e16 + 4, 1e16 + 6}
	r, e := T900x174OverlapVarianceRatio(x, 2)
	if e != nil || r.Ratio != 1.2 {
		t.Fatal(r, e)
	}
}
