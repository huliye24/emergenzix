package strategy

import (
	"math"
	"testing"
)

func TestKILPV02ComputeProbabilitiesUniform(t *testing.T) {
	tuples := KILPV02LegalTuples()
	n := len(tuples)
	logits := make([]float64, n)
	mask := make([]bool, n)
	for i := 0; i < n; i++ {
		logits[i] = 0
		mask[i] = true
	}
	probs := KILPV02ComputeProbabilities(logits, mask)
	if len(probs) != n {
		t.Fatalf("expected %d probs, got %d", n, len(probs))
	}
	expected := 1.0 / float64(n)
	var sum float64
	for _, p := range probs {
		sum += p
		if math.Abs(p-expected) > 1e-12 {
			t.Fatalf("prob %v not equal to expected %v", p, expected)
		}
	}
	if math.Abs(sum-1.0) > 1e-12 {
		t.Fatalf("probabilities sum to %v, expected 1", sum)
	}
}

func TestKILPV02ComputeProbabilitiesMaskAndExtremes(t *testing.T) {
	tuples := KILPV02LegalTuples()
	n := len(tuples)
	logits := make([]float64, n)
	mask := make([]bool, n)
	for i := range tuples {
		// alternating 0,10
		if i%2 == 0 {
			logits[i] = 0
			mask[i] = true
		} else {
			logits[i] = 10
			mask[i] = true
		}
	}
	// mask out first half
	for i := 0; i < n/2; i++ {
		mask[i] = false
	}
	probs := KILPV02ComputeProbabilities(logits, mask)
	if len(probs) != n/2 {
		t.Fatalf("expected %d probs after mask, got %d", n/2, len(probs))
	}
	// All remaining logits are 10
	var sum float64
	for _, p := range probs {
		sum += p
		if p < 0 || p > 1 {
			t.Fatalf("prob out of bounds %v", p)
		}
	}
	if math.Abs(sum-1.0) > 1e-12 {
		t.Fatalf("probabilities sum to %v, expected 1", sum)
	}
}

func TestKILPV02ComputeProbabilitiesInvalid(t *testing.T) {
	tuples := KILPV02LegalTuples()
	n := len(tuples)
	logits := make([]float64, n)
	mask := make([]bool, n)
	for i := 0; i < n; i++ {
		mask[i] = true
	}
	// make some logits NaN/Inf
	logits[0] = math.NaN()
	logits[1] = math.Inf(1)
	probs := KILPV02ComputeProbabilities(logits, mask)
	// NaN and Inf should be excluded, leaving n-2
	if len(probs) != n-2 {
		t.Fatalf("expected %d probs after dropping NaN/Inf, got %d", n-2, len(probs))
	}
}
