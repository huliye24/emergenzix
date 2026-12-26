package strategy

import (
	"math"
	"testing"
)

func TestComputeMarketStateMetrics(t *testing.T) {
	states := []string{"Bull", "Bear"}
	transition := [][]float64{
		{0.7, 0.3},
		{0.4, 0.6},
	}

	metrics, err := ComputeMarketStateMetrics(states, transition)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expected durations
	expectedDur := map[string]float64{
		"Bull": 1 / (1 - 0.7),
		"Bear": 1 / (1 - 0.4),
	}

	for state, exp := range expectedDur {
		got := metrics.StateDuration[state]
		if math.Abs(got-exp) > 1e-9 {
			t.Errorf("duration for %s: got %v, want %v", state, got, exp)
		}
	}

	// Check transition probabilities
	for i, from := range states {
		for j, to := range states {
			got := metrics.TransitionProb[from][to]
			exp := transition[i][j]
			if got != exp {
				t.Errorf("transition %s->%s: got %v, want %v", from, to, got, exp)
			}
		}
	}

	// Compute expected coefficient of variation
	mean := 0.0
	for _, v := range expectedDur {
		mean += v
	}
	mean /= float64(len(expectedDur))
	variance := 0.0
	for _, v := range expectedDur {
		diff := v - mean
		variance += diff * diff
	}
	variance /= float64(len(expectedDur))
	stddev := math.Sqrt(variance)
	expectedCV := 0.0
	if mean != 0 {
		expectedCV = stddev / mean
	}

	if math.Abs(metrics.OutOfSampleStability-expectedCV) > 1e-9 {
		t.Errorf("stability: got %v, want %v", metrics.OutOfSampleStability, expectedCV)
	}
}
