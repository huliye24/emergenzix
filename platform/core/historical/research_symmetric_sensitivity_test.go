package historical

import (
	"math"
	"testing"
)

func symmetricAlmostEqual(a, b, tol float64) bool {
	if a == b {
		return true
	}
	return math.Abs(a-b) <= tol
}

func TestH206_LinearFunction(t *testing.T) {
	// f(x) = 3x + 5
	x := 2.0
	h := 0.1
	f0 := 3*x + 5
	fPlus := 3*(x+h) + 5
	fMinus := 3*(x-h) + 5

	res, err := ComputeSymmetricSensitivity("lin", h, f0, fPlus, fMinus, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !symmetricAlmostEqual(res.CentralSlope, 3.0, 1e-12) {
		t.Fatalf("expected slope 3, got %v", res.CentralSlope)
	}
	if !symmetricAlmostEqual(res.SecondDifference, 0.0, 1e-12) {
		t.Fatalf("expected second diff 0, got %v", res.SecondDifference)
	}
}

func TestH206_QuadraticFunction(t *testing.T) {
	// f(x) = 2x^2 + 3x + 1
	x := 1.0
	h := 0.2
	f0 := 2*x*x + 3*x + 1
	fPlus := 2*(x+h)*(x+h) + 3*(x+h) + 1
	fMinus := 2*(x-h)*(x-h) + 3*(x-h) + 1

	res, err := ComputeSymmetricSensitivity("quad", h, f0, fPlus, fMinus, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !symmetricAlmostEqual(res.CentralSlope, 7.0, 1e-12) {
		t.Fatalf("expected slope 7, got %v", res.CentralSlope)
	}
	if !symmetricAlmostEqual(res.SecondDifference, 4.0, 1e-12) {
		t.Fatalf("expected second diff 4, got %v", res.SecondDifference)
	}
}

func TestH206_ConstantFunction(t *testing.T) {
	h := 0.01
	f0 := 42.0
	fPlus := 42.0
	fMinus := 42.0

	res, err := ComputeSymmetricSensitivity("const", h, f0, fPlus, fMinus, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !symmetricAlmostEqual(res.CentralSlope, 0.0, 1e-12) {
		t.Fatalf("expected slope 0, got %v", res.CentralSlope)
	}
	if !symmetricAlmostEqual(res.SecondDifference, 0.0, 1e-12) {
		t.Fatalf("expected second diff 0, got %v", res.SecondDifference)
	}
}

func TestH206_InvalidInputs(t *testing.T) {
	// h <= 0
	if _, err := ComputeSymmetricSensitivity("bad", -0.1, 1, 2, 0, ""); err == nil {
		t.Fatalf("expected error for non‑positive step")
	}
	// non‑finite function values
	if _, err := ComputeSymmetricSensitivity("bad", 0.1, math.NaN(), 1, 0, ""); err == nil {
		t.Fatalf("expected error for NaN f0")
	}
	if _, err := ComputeSymmetricSensitivity("bad", 0.1, 1, math.Inf(1), 0, ""); err == nil {
		t.Fatalf("expected error for Inf fPlus")
	}
}

func TestH206_OverflowGuard(t *testing.T) {
	h := 0.1
	f0 := 0.0
	fPlus := 1e308
	fMinus := -1e308

	if _, err := ComputeSymmetricSensitivity("overflow", h, f0, fPlus, fMinus, ""); err == nil {
		t.Fatal("overflow")
	}
}
func TestH206_NonMutation(t *testing.T) {
	h := 0.1
	f0Orig, fPlusOrig, fMinusOrig := 1.0, 2.0, 0.0
	f0 := f0Orig
	fPlus := fPlusOrig
	fMinus := fMinusOrig
	_, err := ComputeSymmetricSensitivity("nomut", h, f0, fPlus, fMinus, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if f0 != f0Orig || fPlus != fPlusOrig || fMinus != fMinusOrig {
		t.Fatalf("inputs were mutated")
	}
}

func TestFrozenSensitivity(t *testing.T) {
	var p [3]SensitivityPoint
	for i := range p {
		p[i] = SensitivityPoint{"c", "s", "w", "m", float64(i), float64(i * i)}
	}
	v, e := FrozenSensitivity("x", "m", 1, p)
	if e != nil || v.Points != p || v.SecondDifference != 2 {
		t.Fatal(v, e)
	}
	for _, i := range []int{0, 1, 2} {
		q := p
		switch i {
		case 0:
			q[i].X = -1
		case 1:
			q[i].Seed = "u"
		case 2:
			q[i].Contract = "x"
		}
		if _, e := FrozenSensitivity("x", "m", 1, q); e == nil {
			t.Fatal(i)
		}
	}
	if _, e := ComputeSymmetricSensitivity("x", 1e-200, 1, 1, 1, "u"); e == nil {
		t.Fatal("underflow")
	}
}
