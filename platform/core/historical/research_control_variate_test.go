package historical

import (
	"math"
	"testing"
)

func controlAlmostEqual(a, b, tol float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return math.Abs(a-b) <= tol
}

func TestH200_ControlVariateTransform(t *testing.T) {
	xs := []float64{1, 2, 3, 4, 5}
	ys := []float64{10, 20, 30, 40, 50}
	// beta = 0 should return original values.
	res, err := ControlVariateTransform(xs, ys, 0, 25)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, v := range res.XPrime {
		if v != xs[i] {
			t.Fatalf("beta=0: XPrime[%d] expected %g got %g", i, xs[i], v)
		}
	}
	if !controlAlmostEqual(res.RawMean, 3, 1e-12) || !controlAlmostEqual(res.AdjMean, 3, 1e-12) {
		t.Fatalf("means incorrect: raw %g adj %g", res.RawMean, res.AdjMean)
	}
	if !controlAlmostEqual(res.RawVariance, 2.5, 1e-12) || !controlAlmostEqual(res.AdjVariance, 2.5, 1e-12) {
		t.Fatalf("variance incorrect: raw %g adj %g", res.RawVariance, res.AdjVariance)
	}
	if !controlAlmostEqual(res.Ratio, 1, 1e-12) {
		t.Fatalf("ratio incorrect: %g", res.Ratio)
	}

	// Perfect linear control with known mean mu; result should be constant.
	mu := 5.0
	xs2 := []float64{1, 2, 3, 4, 5}
	ys2 := []float64{1, 2, 3, 4, 5}
	res2, err := ControlVariateTransform(xs2, ys2, 1, mu)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedPrime := []float64{5, 5, 5, 5, 5}
	for i, v := range res2.XPrime {
		if v != expectedPrime[i] {
			t.Fatalf("XPrime[%d] expected %g got %g", i, expectedPrime[i], v)
		}
	}
	if !controlAlmostEqual(res2.RawMean, 3, 1e-12) || !controlAlmostEqual(res2.AdjMean, 5, 1e-12) {
		t.Fatalf("means incorrect for constant adjust: raw %g adj %g", res2.RawMean, res2.AdjMean)
	}
	if !controlAlmostEqual(res2.RawVariance, 2.5, 1e-12) || !controlAlmostEqual(res2.AdjVariance, 0, 1e-12) {
		t.Fatalf("variance incorrect for constant adjust: raw %g adj %g", res2.RawVariance, res2.AdjVariance)
	}
	if !controlAlmostEqual(res2.Ratio, 0, 1e-12) {
		t.Fatalf("ratio incorrect for constant adjust: %g", res2.Ratio)
	}

	// Wrong beta should increase variance.
	res3, err := ControlVariateTransform(xs, ys, -1, 25)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res3.Ratio <= 1 {
		t.Fatalf("expected ratio > 1 for wrong beta, got %g", res3.Ratio)
	}

	// Constant target: variance zero leads to NaN ratio.
	constVals := []float64{7, 7, 7, 7}
	res4, err := ControlVariateTransform(constVals, ys[:4], 1, 25)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !math.IsNaN(res4.Ratio) {
		t.Fatalf("expected NaN ratio for zero variance, got %v", res4.Ratio)
	}

	// Input with NaN should error.
	badXS := []float64{1, math.NaN(), 3}
	_, err = ControlVariateTransform(badXS, ys[:3], 1, 25)
	if err == nil {
		t.Fatalf("expected error for NaN input")
	}

	// Insufficient length should error.
	_, err = ControlVariateTransform([]float64{1}, []float64{1}, 1, 25)
	if err == nil {
		t.Fatalf("expected error for length < 2")
	}
}

func TestFixedControl(t *testing.T) {
	p := []ControlPair{{"a", "c", 1, 1}, {"b", "c", 3, 3}}
	r, e := FixedControl("c", true, true, 1, 2, p)
	if e != nil || r.Ratio != 0 || p[0].Target != 1 {
		t.Fatal(r, e)
	}
	if _, e = FixedControl("c", false, true, 1, 2, p); e == nil {
		t.Fatal("unverified")
	}
	p[0].ID = "b"
	if _, e = FixedControl("c", true, true, 1, 2, p); e == nil {
		t.Fatal("duplicate")
	}
}
