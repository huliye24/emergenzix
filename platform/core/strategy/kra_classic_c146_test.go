package strategy

import "testing"

func TestKRAC146TrendBreakEP(t *testing.T) {
	// Increasing trend: should return true
	if !KRAC146TrendBreakEP([]float64{10, 12, 15}, 5) {
		t.Fatalf("expected true for increasing trend")
	}
	// Decreasing trend: should return false
	if KRAC146TrendBreakEP([]float64{20, 18, 15}, 5) {
		t.Fatalf("expected false for decreasing trend")
	}
	// Empty series: should return false
	if KRAC146TrendBreakEP(nil, 5) {
		t.Fatalf("expected false for nil series")
	}
}
