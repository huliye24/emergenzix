package strategy

import (
	"math"
	"testing"
)

func KILCG01approxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func KILCG01sum(v []float64) float64 {
	s := 0.0
	for _, x := range v {
		s += x
	}
	return s
}

func KILCG01norm(v []float64) float64 {
	s := 0.0
	for _, x := range v {
		s += x * x
	}
	return math.Sqrt(s)
}

func TestKILCG01CenteredUnitVectorBasic(t *testing.T) {
	x := []float64{1, 2, 3}
	u, err := KILCG01CenteredUnitVector(x)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(u) != len(x) {
		t.Fatalf("output length mismatch")
	}
	eps := 1e-12
	expected := []float64{-1 / math.Sqrt(2), 0, 1 / math.Sqrt(2)}
	for i, v := range u {
		if !KILCG01approxEqual(v, expected[i], eps) {
			t.Errorf("u[%d] = %v, want %v", i, v, expected[i])
		}
	}
	if !KILCG01approxEqual(KILCG01norm(u), 1, eps) {
		t.Errorf("norm not 1: %v", KILCG01norm(u))
	}
	if !KILCG01approxEqual(KILCG01sum(u), 0, eps) {
		t.Errorf("sum not 0: %v", KILCG01sum(u))
	}
}

func TestKILCG01CenteredUnitVectorScaleInvariance(t *testing.T) {
	x1 := []float64{1, 2, 3}
	x2 := []float64{2, 4, 6}
	u1, _ := KILCG01CenteredUnitVector(x1)
	u2, _ := KILCG01CenteredUnitVector(x2)
	eps := 1e-12
	for i := range u1 {
		if !KILCG01approxEqual(u1[i], u2[i], eps) {
			t.Errorf("scale invariance failed at %d: %v vs %v", i, u1[i], u2[i])
		}
	}
}

func TestKILCG01CenteredUnitVectorSignReversal(t *testing.T) {
	x := []float64{-3, -2, -1}
	u, _ := KILCG01CenteredUnitVector(x)
	eps := 1e-12
	for i, v := range u {
		if !KILCG01approxEqual(v, -(-1/math.Sqrt(2)), eps) && i == 0 {
			// placeholder, actual expected handled below
		}
	}
	// Compute expected reversed basic vector
	basic := []float64{-1 / math.Sqrt(2), 0, 1 / math.Sqrt(2)}
	expected := []float64{-basic[0], -basic[1], -basic[2]}
	for i, v := range u {
		if !KILCG01approxEqual(v, expected[i], eps) {
			t.Errorf("u[%d] = %v, want %v", i, v, expected[i])
		}
	}
}

func TestKILCG01CenteredUnitVectorMaxFloat(t *testing.T) {
	x := []float64{math.MaxFloat64, -math.MaxFloat64}
	u, err := KILCG01CenteredUnitVector(x)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	eps := 1e-12
	expectedMag := 1 / math.Sqrt(2)
	if !KILCG01approxEqual(u[0], expectedMag, eps) || !KILCG01approxEqual(u[1], -expectedMag, eps) {
		t.Errorf("output not as expected: %v", u)
	}
	if !KILCG01approxEqual(KILCG01norm(u), 1, eps) {
		t.Errorf("norm not 1: %v", KILCG01norm(u))
	}
	if !KILCG01approxEqual(KILCG01sum(u), 0, eps) {
		t.Errorf("sum not 0: %v", KILCG01sum(u))
	}
}

func TestKILCG01CenteredUnitVectorSubnormals(t *testing.T) {
	x := []float64{5e-309, 1e-308}
	u, err := KILCG01CenteredUnitVector(x)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	eps := 1e-12
	if !KILCG01approxEqual(KILCG01norm(u), 1, eps) {
		t.Errorf("norm not 1: %v", KILCG01norm(u))
	}
	if !KILCG01approxEqual(KILCG01sum(u), 0, eps) {
		t.Errorf("sum not 0: %v", KILCG01sum(u))
	}
}

func TestKILCG01CenteredUnitVectorConstant(t *testing.T) {
	x := []float64{5, 5}
	_, err := KILCG01CenteredUnitVector(x)
	if err == nil {
		t.Fatalf("expected error for constant input")
	}
}

func TestKILCG01CenteredUnitVectorSingle(t *testing.T) {
	x := []float64{42}
	_, err := KILCG01CenteredUnitVector(x)
	if err == nil {
		t.Fatalf("expected error for single input")
	}
}

func TestKILCG01CenteredUnitVectorNonfinite(t *testing.T) {
	x := []float64{math.NaN()}
	_, err := KILCG01CenteredUnitVector(x)
	if err == nil {
		t.Fatalf("expected error for NaN input")
	}
}
