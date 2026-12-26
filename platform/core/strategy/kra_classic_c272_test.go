package strategy

import "testing"

func TestDetectAntiDownLeading_Flag(t *testing.T) {
	c := DefaultC272()
	// Price series: 100, 95, 90, 85, 110, 120
	// Drop on day 1 (100->95) 5% drop. Recovery day 4 (85->110) > pre-level 100.
	prices := []float64{100, 95, 90, 85, 110, 120}
	expected := []int{1}
	got := c.DetectAntiDownLeading(prices)
	if len(got) != len(expected) {
		t.Fatalf("expected %v falls, got %v", expected, got)
	}
	for i, v := range expected {
		if got[i] != v {
			t.Fatalf("at %d expected %d, got %d", i, v, got[i])
		}
	}
}

func TestDetectAntiDownLeading_NoRecovery(t *testing.T) {
	c := DefaultC272()
	// Drop but no recovery
	prices := []float64{100, 90, 80, 70, 65, 60}
	got := c.DetectAntiDownLeading(prices)
	if len(got) != 0 {
		t.Fatalf("expected no drops to flag, got %v", got)
	}
}

func TestDetectAntiDownLeading_NoLargeDrop(t *testing.T) {
	c := DefaultC272()
	// Minimal drop below threshold
	prices := []float64{100, 98, 97, 96, 97, 98}
	got := c.DetectAntiDownLeading(prices)
	if len(got) != 0 {
		t.Fatalf("expected no flags for small drops, got %v", got)
	}
}
