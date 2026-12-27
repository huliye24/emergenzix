package strategy

import (
	"math"
	"testing"
)

func TestKILFE22KILFEResidualScreenNormal(t *testing.T) {
	v1 := []float64{1, 0, -1}
	v2 := []float64{1, 2, -1}
	score, err := KILFEResidualScreen(v1, v2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Manual calculation: dot=1+0+1=2; norm1=1+0+1=2; norm2=1+4+1=6;
	// score=2/sqrt(12)=2/math.Sqrt(12)≈0.5773502692
	expected := 2 / math.Sqrt(12)
	if math.Abs(score-expected) > 1e-9 {
		t.Errorf("score mismatch: got %v, want %v", score, expected)
	}
}

func TestKILFE22KILFEResidualScreenZeroNorm(t *testing.T) {
	v1 := []float64{0, 0, 0}
	v2 := []float64{1, 2, 3}
	_, err := KILFEResidualScreen(v1, v2)
	if err == nil {
		t.Fatalf("expected error for zero clip, got nil")
	}
}

func TestKILFE22KILFEResidualScreenLengthMismatch(t *testing.T) {
	v1 := []float64{1, 2}
	v2 := []float64{1}
	_, err := KILFEResidualScreen(v1, v2)
	if err == nil {
		t.Fatalf("expected length mismatch error, got nil")
	}
}

func TestKILFE22KILFEResidualScreenNonFinite(t *testing.T) {
	v1 := []float64{math.NaN(), 0}
	v2 := []float64{1, 2}
	_, err := KILFEResidualScreen(v1, v2)
	if err == nil {
		t.Fatalf("expected nonfinite error, got nil")
	}
}

func TestKILFE22KILFEResidualScreenBound(t *testing.T) {
	v1 := []float64{1, 0}
	v2 := []float64{-1, 0}
	score, err := KILFEResidualScreen(v1, v2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(score)+1e-12 > 1 {
		t.Errorf("score out of bounds: %v", score)
	}
}
