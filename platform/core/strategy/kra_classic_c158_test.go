package strategy

import "testing"

func TestComputePercentile(t *testing.T) {
	series := []float64{1, 3, 2, 5, 4}
	// 40th percentile -> 3
	p := ComputePercentile(series, 40)
	if p != 3 {
		t.Fatalf("expected 3, got %v", p)
	}
	// 100th percentile -> max
	p = ComputePercentile(series, 100)
	if p != 5 {
		t.Fatalf("expected 5, got %v", p)
	}
	// 0th percentile -> min
	p = ComputePercentile(series, 0)
	if p != 1 {
		t.Fatalf("expected 1, got %v", p)
	}
}

func TestMarketPanicThreshold(t *testing.T) {
	changes := []float64{-0.02, 0.03, -0.01, 0.05, -0.04}
	// absolute values: 0.02,0.03,0.01,0.05,0.04 sorted -> 0.01,0.02,0.03,0.04,0.05
	// 80th percentile -> 0.04
	p := MarketPanicThreshold(changes, 80)
	if p != 0.04 {
		t.Fatalf("expected 0.04, got %v", p)
	}
}
