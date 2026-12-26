package strategy

import (
	"math"
	"testing"
)

func floatEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestComputeCorrelationGramSmall(t *testing.T) {
	X := [][]float64{{1, 0}, {0, 1}}
	y := []float64{2, 3}
	C, r, y2, support, err := ComputeCorrelationGram(X, y)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if support != 2 {
		t.Fatalf("expected support 2, got %d", support)
	}
	// Expected values
	expectedC := [][]float64{{0.5, 0}, {0, 0.5}}
	expectedR := []float64{1, 1.5}
	expectedY2 := 6.5
	tol := 1e-9
	if len(C) != 2 || len(C[0]) != 2 {
		t.Fatalf("unexpected C shape %v", C)
	}
	for i := 0; i < 2; i++ {
		for j := 0; j < 2; j++ {
			if !floatEqual(C[i][j], expectedC[i][j], tol) {
				t.Fatalf("C[%d][%d] expected %v got %v", i, j, expectedC[i][j], C[i][j])
			}
		}
		if !floatEqual(r[i], expectedR[i], tol) {
			t.Fatalf("r[%d] expected %v got %v", i, expectedR[i], r[i])
		}
	}
	if !floatEqual(y2, expectedY2, tol) {
		t.Fatalf("y2 expected %v got %v", expectedY2, y2)
	}
}

func TestComputeCorrelationGramSymmetry(t *testing.T) {
	X := [][]float64{{1, 2}, {3, 4}, {5, 6}}
	y := []float64{7, 8, 9}
	C, _, _, _, err := ComputeCorrelationGram(X, y)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isSymmetric(C, 1e-12) {
		t.Fatalf("C is not symmetric")
	}
}

func TestComputeCorrelationGramDimensionMismatch(t *testing.T) {
	X := [][]float64{{1, 2}}
	y := []float64{3, 4}
	_, _, _, _, err := ComputeCorrelationGram(X, y)
	if err == nil {
		t.Fatalf("expected error for dimension mismatch, got nil")
	}
}
