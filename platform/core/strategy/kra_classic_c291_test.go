package strategy

import (
	"testing"
)

func TestProbabilityRegression(t *testing.T) {
	tests := []struct {
		price      float64
		baseline   float64
		volatility float64
		expected   float64
	}{
		{price: 100, baseline: 100, volatility: 1, expected: 0.5},
		{price: 101, baseline: 100, volatility: 1, expected: 0.15865525393145707},
		{price: 102, baseline: 100, volatility: 1, expected: 0.02275013194817921},
		{price: 100.5, baseline: 100, volatility: 1, expected: 0.30853753846226456},
	}

	for _, tc := range tests {
		got, err := ProbabilityRegression(tc.price, tc.baseline, tc.volatility)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		const tol = 1e-6
		if diff := got - tc.expected; diff < -tol || diff > tol {
			t.Errorf("ProbabilityRegression(%v, %v, %v) = %v, want %v", tc.price, tc.baseline, tc.volatility, got, tc.expected)
		}
	}
}

func TestProbabilityRegressionZeroVolatility(t *testing.T) {
	if _, err := ProbabilityRegression(100, 100, 0); err == nil {
		t.Errorf("expected error for zero volatility")
	}
}
