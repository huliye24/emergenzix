package strategy

import (
	"math"
	"testing"
)

func TestKILNE12KILFE_NE12CumulativeExcess_Simple(t *testing.T) {
	strat := []float64{0.10, 0.00, 0.05}
	bench := []float64{0.05, 0.02, 0.02}

	diff, rel, err := KILFE_NE12CumulativeExcess(strat, bench)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Expected additive cumulative excess (sum of returns differences)
	expectedDiff := []float64{0.05, 0.03, 0.06}
	for i, v := range expectedDiff {
		if math.Abs(diff[i]-v) > 1e-12 {
			t.Fatalf("diff[%d] expected %v, got %v", i, v, diff[i])
		}
	}
	// Expected relative wealth ratio differences
	expectedRel := []float64{0.04761904761904767, 0.027077497665732864, 0.05728565936178409}
	for i := range rel {
		if math.Abs(rel[i]-expectedRel[i]) > 1e-12 {
			t.Fatalf("rel[%d] expected %v, got %v", i, expectedRel[i], rel[i])
		}
	}
}

func TestKILNE12KILFE_NE12CumulativeExcess_EdgeCases(t *testing.T) {
	// Mismatched length
	if _, _, err := KILFE_NE12CumulativeExcess([]float64{0.1}, []float64{0.05, 0.02}); err == nil {
		t.Fatalf("expected error for mismatched length")
	}
	// NaN value
	if _, _, err := KILFE_NE12CumulativeExcess([]float64{math.NaN()}, []float64{0.01}); err == nil {
		t.Fatalf("expected error for non-finite values")
	}
	// Benchmark cumulative wealth zero or negative
	// Using returns that drive wealth to zero: benchmark returns -1.0 on first period
	if _, _, err := KILFE_NE12CumulativeExcess([]float64{0.1}, []float64{-1.0}); err == nil {
		t.Fatalf("expected error for zero benchmark wealth")
	}
	// Equal series: diff zero, relative zero
	same := []float64{0.05, 0.02}
	diff, rel, err := KILFE_NE12CumulativeExcess(same, same)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, v := range diff {
		if v != 0 {
			t.Fatalf("expected diff[%d] zero, got %v", i, v)
		}
	}
	for i, v := range rel {
		if v != 0 {
			t.Fatalf("expected rel[%d] zero, got %v", i, v)
		}
	}
}
