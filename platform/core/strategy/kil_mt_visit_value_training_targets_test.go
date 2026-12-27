package strategy

import (
	"math"
	"testing"
)

func TestKILMT12CreateTrainingTargetsSoftmax(t *testing.T) {
	visits := map[string]int{"a": 1, "b": 2, "c": 3}
	returns := map[string]float64{"a": 0.1, "b": 0.2, "c": 0.3}
	targets, err := KILMT12CreateTrainingTargets(visits, returns, 1.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, exp := targets["c"].Policy, 3.0/6.0; math.Abs(got-exp) > 1e-9 {
		t.Fatalf("policy for c: got %v, expected %v", got, exp)
	}
	if got, exp := targets["c"].Value, 0.3; got != exp {
		t.Fatalf("value for c: got %v, expected %v", got, exp)
	}
}

func TestKILMT12CreateTrainingTargetsDeterministicArgmax(t *testing.T) {
	visits := map[string]int{"x": 5, "y": 10}
	returns := map[string]float64{"x": 0.5, "y": 1.0}
	targets, err := KILMT12CreateTrainingTargets(visits, returns, 0.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if targets["y"].Policy != 1.0 {
		t.Fatalf("expected policy 1.0 for y, got %v", targets["y"].Policy)
	}
	if targets["x"].Policy != 0.0 {
		t.Fatalf("expected policy 0.0 for x, got %v", targets["x"].Policy)
	}
}

func TestKILMT12CreateTrainingTargetsTieDeterministicArgmax(t *testing.T) {
	visits := map[string]int{"p": 4, "q": 4}
	returns := map[string]float64{"p": 0.3, "q": 0.7}
	targets, err := KILMT12CreateTrainingTargets(visits, returns, 0.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Lexical order: "p" comes before "q", so "p" should get probability 1.
	if targets["p"].Policy != 1.0 {
		t.Fatalf("expected policy 1.0 for p, got %v", targets["p"].Policy)
	}
	if targets["q"].Policy != 0.0 {
		t.Fatalf("expected policy 0.0 for q, got %v", targets["q"].Policy)
	}
}

func TestKILMT12CreateTrainingTargetsAllZeroVisits(t *testing.T) {
	visits := map[string]int{"a": 0, "b": 0}
	returns := map[string]float64{"a": 0, "b": 0}
	_, err := KILMT12CreateTrainingTargets(visits, returns, 1.0)
	if err == nil {
		t.Fatalf("expected error for all zero visits, got nil")
	}
}

func TestKILMT12CreateTrainingTargetsMissingValue(t *testing.T) {
	visits := map[string]int{"ok": 5, "bad": 2}
	returns := map[string]float64{"ok": 0.9}
	targets, err := KILMT12CreateTrainingTargets(visits, returns, 1.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.IsNaN(targets["bad"].Value) {
		t.Fatalf("expected NaN for missing value, got %v", targets["bad"].Value)
	}
}

func TestKILMT12CreateTrainingTargetsExtremeCounts(t *testing.T) {
	visits := map[string]int{"low": 1, "high": 1000000}
	returns := map[string]float64{"low": 0.0, "high": 1.0}
	targets, err := KILMT12CreateTrainingTargets(visits, returns, 1.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Probability for high should be very close to 1.0 (within 1e-4).
	if targets["high"].Policy < 0.9999 {
		t.Fatalf("expected high policy close to 1.0, got %v", targets["high"].Policy)
	}
}

func TestKILMT12CreateTrainingTargetsImmutableInput(t *testing.T) {
	visits := map[string]int{"a": 1}
	returns := map[string]float64{"a": 0.5}
	// Work on copies to ensure the original maps are untouched.
	_, _ = KILMT12CreateTrainingTargets(visits, returns, 1.0)
	if visits["a"] != 1 {
		t.Fatalf("visits map modified")
	}
	if returns["a"] != 0.5 {
		t.Fatalf("returns map modified")
	}
}
