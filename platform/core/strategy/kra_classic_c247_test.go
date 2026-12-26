package strategy

import (
	"math"
	"testing"
)

func TestK247ConditionExpectationMatrix(t *testing.T) {
	m := NewK247ConditionExpectationMatrix()
	// Add observations for bull market and long signal
	m.AddObservation("bull", "long", 10)
	m.AddObservation("bull", "long", 20)
	m.AddObservation("bull", "long", 30)

	mean := m.Mean("bull", "long")
	if math.Abs(mean-20) > 1e-9 {
		t.Fatalf("expected mean 20, got %v", mean)
	}

	// std dev expected ~8.16496635733577
	std := m.StdDev("bull", "long")
	if math.Abs(std-8.16496635733577) > 1e-6 {
		t.Fatalf("expected std 8.1649663573, got %v", std)
	}

	lo, hi := m.ConfidenceInterval("bull", "long")
	expectedLo := 20 - 1.96*8.16496635733577/math.Sqrt(3)
	expectedHi := 20 + 1.96*8.16496635733577/math.Sqrt(3)
	if math.Abs(lo-expectedLo) > 1e-6 {
		t.Fatalf("expected CI lower %v, got %v", expectedLo, lo)
	}
	if math.Abs(hi-expectedHi) > 1e-6 {
		t.Fatalf("expected CI upper %v, got %v", expectedHi, hi)
	}

	// Should handle missing data gracefully
	if !math.IsNaN(m.Mean("bear", "short")) {
		t.Fatalf("expected NaN for missing data mean")
	}
	if !math.IsNaN(m.StdDev("bear", "short")) {
		t.Fatalf("expected NaN for missing data std")
	}
	lo, hi = m.ConfidenceInterval("bear", "short")
	if !math.IsNaN(lo) || !math.IsNaN(hi) {
		t.Fatalf("expected NaN for missing data CI")
	}
}
