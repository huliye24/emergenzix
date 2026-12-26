package strategy

import (
	"math"
	"testing"
)

func TestDSLConformanceGolden(t *testing.T) {
	formula := "volume-unit multiplied-by volume"
	inputs := map[string]float64{"volume-unit": 5}
	volume := []float64{1, 5, 4, 3, 2}
	expected := []float64{5, 25, 20, 15, 10}
	mask := []bool{true, true, true, true, true}
	fixture, err := NewDSLFixture(formula, inputs, volume, expected, mask, "mock-schema-v1")
	if err != nil {
		t.Fatalf("unexpected error creating fixture: %v", err)
	}
	if err := ValidateConformance(fixture); err != nil {
		t.Fatalf("validation failed: %v", err)
	}
	out, err := ApplyOperation(fixture)
	if err != nil {
		t.Fatalf("apply operation error: %v", err)
	}
	for i, v := range out {
		if v != expected[i] {
			t.Fatalf("output mismatch at %d: expected %v got %v", i, expected[i], v)
		}
	}
}

func TestDSLConformanceNegativeUnit(t *testing.T) {
	formula := "volume-unit multiplied-by volume"
	inputs := map[string]float64{"volume-unit": -5}
	volume := []float64{1, 5, 4, 3, 2}
	expected := []float64{-5, -25, -20, -15, -10}
	mask := []bool{true, true, true, true, true}
	fixture, _ := NewDSLFixture(formula, inputs, volume, expected, mask, "mock-schema-v1")
	if err := ValidateConformance(fixture); err != nil {
		t.Fatalf("validation failed: %v", err)
	}
	out, _ := ApplyOperation(fixture)
	for i, v := range out {
		if v != expected[i] {
			t.Errorf("output mismatch at %d: expected %v got %v", i, expected[i], v)
		}
	}
}

func TestDSLConformanceUnknownMask(t *testing.T) {
	formula := "volume-unit multiplied-by volume"
	inputs := map[string]float64{"volume-unit": 5}
	volume := []float64{1, 5, 4, 3, 2}
	expected := []float64{5, 25, math.NaN(), 15, 10}
	mask := []bool{true, true, false, true, true}
	fixture, _ := NewDSLFixture(formula, inputs, volume, expected, mask, "mock-schema-v1")
	out, _ := ApplyOperation(fixture)
	if !math.IsNaN(out[2]) {
		t.Error("expected NaN for unknown mask position")
	}
}
