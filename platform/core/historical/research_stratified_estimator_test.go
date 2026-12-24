package historical

import (
	"math"
	"testing"
)

func TestH201_StratifiedMeanBasic(t *testing.T) {
	samples := []StratumSample{{"A", 1}, {"A", 2}, {"B", 3}, {"B", 4}}
	weights := map[string]float64{"A": 0.5, "B": 0.5}
	mean, stdErr, counts, means, err := StratifiedMean(samples, weights, true, 1e-6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(mean-2.5) > 1e-12 {
		t.Fatalf("expected mean 2.5, got %v", mean)
	}
	expectedStd := math.Sqrt(0.125)
	if math.Abs(stdErr-expectedStd) > 1e-12 {
		t.Fatalf("expected stdErr %v, got %v", expectedStd, stdErr)
	}
	if len(counts) != 2 || counts["A"] != 2 || counts["B"] != 2 {
		t.Fatalf("counts incorrect: %+v", counts)
	}
	if means["A"] != 1.5 || means["B"] != 3.5 {
		t.Fatalf("means incorrect: %+v", means)
	}
}

func TestH201_ZeroWeightEmptyStratumAllowed(t *testing.T) {
	samples := []StratumSample{{"A", 1}, {"A", 2}}
	weights := map[string]float64{"A": 1, "C": 0}
	_, _, _, _, err := StratifiedMean(samples, weights, true, 1e-6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestH201_PositiveWeightNoSamples(t *testing.T) {
	samples := []StratumSample{{"A", 1}}
	weights := map[string]float64{"A": 0.5, "B": 0.5}
	_, _, _, _, err := StratifiedMean(samples, weights, true, 1e-6)
	if err == nil {
		t.Fatalf("expected error for missing stratum B samples")
	}
}

func TestH201_WeightSumTolerance(t *testing.T) {
	samples := []StratumSample{{"A", 1}, {"B", 2}}
	weights := map[string]float64{"A": 0.5, "B": 0.4999994}
	// sum = 0.9999994, tolerance 1e-6 -> acceptable
	if _, _, _, _, err := StratifiedMean(samples, weights, true, 1e-6); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// beyond tolerance
	badWeights := map[string]float64{"A": 0.5, "B": 0.499998}
	if _, _, _, _, err := StratifiedMean(samples, badWeights, true, 1e-6); err == nil {
		t.Fatalf("expected error due to weight sum outside tolerance")
	}
}

func TestH201_NegativeWeight(t *testing.T) {
	samples := []StratumSample{{"A", 1}}
	weights := map[string]float64{"A": -0.1}
	if _, _, _, _, err := StratifiedMean(samples, weights, true, 1e-6); err == nil {
		t.Fatalf("expected error for negative weight")
	}
}

func TestH201_SampleNonFinite(t *testing.T) {
	samples := []StratumSample{{"A", math.NaN()}}
	weights := map[string]float64{"A": 1.0}
	if _, _, _, _, err := StratifiedMean(samples, weights, true, 1e-6); err == nil {
		t.Fatalf("expected error for non‑finite sample value")
	}
}

func TestH201_VarianceUncomputableConfirmIndependentFalse(t *testing.T) {
	samples := []StratumSample{{"A", 1}, {"A", 2}}
	weights := map[string]float64{"A": 1.0}
	_, stdErr, _, _, err := StratifiedMean(samples, weights, false, 1e-6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !math.IsNaN(stdErr) {
		t.Fatalf("expected NaN stdErr when confirmIndependent=false, got %v", stdErr)
	}
}

func TestH201_VarianceUncomputableOneSample(t *testing.T) {
	samples := []StratumSample{{"A", 1}}
	weights := map[string]float64{"A": 1.0}
	_, stdErr, _, _, err := StratifiedMean(samples, weights, true, 1e-6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !math.IsNaN(stdErr) {
		t.Fatalf("expected NaN stdErr due to single sample, got %v", stdErr)
	}
}

func TestH201_DeterministicOrder(t *testing.T) {
	samples := []StratumSample{{"B", 1}, {"A", 2}}
	weights := map[string]float64{"A": 0.6, "B": 0.4}
	mean, _, _, _, err := StratifiedMean(samples, weights, true, 1e-6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Compute expected weighted mean explicitly
	expectedMean := 0.6*2.0 + 0.4*1.0
	if math.Abs(mean-expectedMean) > 1e-12 {
		t.Fatalf("deterministic order test failed: %v", mean)
	}
}

func TestStratifiedAllocation(t *testing.T) {
	s := []StratumSample{{"a", 1}, {"a", 3}, {"b", 7}}
	w := map[string]float64{"a": .75, "b": .25}
	r, e := StratifiedEstimate(s, w, true, 0)
	if e != nil || r.Estimate != 3.25 || r.VarianceDefined || s[0].Value != 1 {
		t.Fatal(r, e)
	}
	r.Weights["a"] = 0
	if w["a"] != .75 {
		t.Fatal("alias")
	}
	if _, e = StratifiedEstimate(s[:2], w, true, 0); e == nil {
		t.Fatal("small missing arm")
	}
}
