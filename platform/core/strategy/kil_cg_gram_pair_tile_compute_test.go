package strategy

import (
	"math"
	"testing"
)

func TestKILCG07ComputeCorrelationTile_Success(t *testing.T) {
	// create two centered unit vectors of length 5
	s := math.Sqrt2
	col1 := []float64{1 / s, 0, -1 / s, 0, 0}
	col2 := []float64{0, 1 / s, 0, -1 / s, 0}

	// compute expected dot over all indices: 0
	rows := []int{0, 1, 2, 3, 4}
	corr, err := KILCG07ComputeCorrelationTile(col1, col2, rows)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(corr-0) > 1e-12 {
		t.Fatalf("expected correlation 0, got %v", corr)
	}
}

func TestKILCG07ComputeCorrelationTile_NotCentered(t *testing.T) {
	col1 := []float64{1, 0, 0}
	col2 := []float64{0, 0, 0}
	rows := []int{0, 1, 2}
	if _, err := KILCG07ComputeCorrelationTile(col1, col2, rows); err == nil {
		t.Fatalf("expected error for non-centered vector, got none")
	}
}

func TestKILCG07ComputeCorrelationTile_WrongNorm(t *testing.T) {
	col1 := []float64{1, -1, 0}
	col2 := []float64{0, 0, 0}
	rows := []int{0, 1, 2}
	if _, err := KILCG07ComputeCorrelationTile(col1, col2, rows); err == nil {
		t.Fatalf("expected error for non-unit norm, got none")
	}
}

func TestKILCG07ComputeCorrelationTile_InvalidIndices(t *testing.T) {
	col1 := []float64{0, 0, 0}
	col2 := []float64{0, 0, 0}
	rows := []int{0, 1, 3}
	if _, err := KILCG07ComputeCorrelationTile(col1, col2, rows); err == nil {
		t.Fatalf("expected error for out-of-bounds index")
	}
}

func TestKILCG07ComputeCorrelationTile_ZeroSupport(t *testing.T) {
	col1 := []float64{0, 0, 0}
	col2 := []float64{0, 0, 0}
	rows := []int{}
	if _, err := KILCG07ComputeCorrelationTile(col1, col2, rows); err == nil {
		t.Fatalf("expected error for empty rowIndices")
	}
}

func TestKILCG07ComputeCorrelationTile_Bounded(t *testing.T) {
	// create centered unit vectors that produce correlation 1
	s := math.Sqrt2
	col1 := []float64{1 / s, -1 / s, 0}
	col2 := []float64{1 / s, -1 / s, 0}
	rows := []int{0, 1, 2}
	corr, err := KILCG07ComputeCorrelationTile(col1, col2, rows)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(corr-1) > 1e-12 {
		t.Fatalf("expected correlation 1, got %v", corr)
	}
}
