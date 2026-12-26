package strategy

import (
	"math"
	"testing"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestScalerFitTransform(t *testing.T) {
	rows := [][]float64{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}}
	scaler := NewKILAlphaTrainScaler()
	if err := scaler.Fit(rows); err != nil {
		t.Fatalf("Fit error: %v", err)
	}
	// Expected mean [4,5,6]
	expectedMeans := []float64{4, 5, 6}
	for i, m := range expectedMeans {
		if !almostEqual(scaler.means[i], m, 1e-12) {
			t.Fatalf("mean %d mismatch: %f vs %f", i, scaler.means[i], m)
		}
	}
	// Transform rows
	trans, err := scaler.Transform(rows)
	if err != nil {
		t.Fatalf("Transform error: %v", err)
	}
	std := math.Sqrt(6)
	expectedTrans := [][]float64{{-std, -std, -std}, {0, 0, 0}, {std, std, std}}
	for r := range rows {
		for c := range rows[r] {
			if !almostEqual(trans[r][c], expectedTrans[r][c], 1e-12) {
				t.Fatalf("transform mismatch at row %d col %d: got %f exp %f", r, c, trans[r][c], expectedTrans[r][c])
			}
		}
	}
}

func TestScalerConstantColumn(t *testing.T) {
	rows := [][]float64{{1, 2}, {1, 3}}
	scaler := NewKILAlphaTrainScaler()
	if err := scaler.Fit(rows); err == nil {
		t.Fatalf("expected error on constant column")
	}
}

func TestScalerNonfinite(t *testing.T) {
	rows := [][]float64{{1, math.Inf(1)}, {2, 3}}
	scaler := NewKILAlphaTrainScaler()
	if err := scaler.Fit(rows); err == nil {
		t.Fatalf("expected error on non-finite value")
	}
}

func TestScalerMismatchedRow(t *testing.T) {
	rows := [][]float64{{1, 2, 3}, {4, 5, 6}}
	scaler := NewKILAlphaTrainScaler()
	if err := scaler.Fit(rows); err != nil {
		t.Fatalf("Fit error: %v", err)
	}
	badRows := [][]float64{{1, 2}}
	if _, err := scaler.Transform(badRows); err == nil {
		t.Fatalf("expected error on mismatched column count")
	}
}
