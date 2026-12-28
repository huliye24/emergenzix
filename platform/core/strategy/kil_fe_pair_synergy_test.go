package strategy

import (
	"math"
	"testing"
)

func KILFE09approxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestKILFE09KILFEPositiveInteraction(t *testing.T) {
	arms := []KILFE09KILFEFeatureArm{{"B", 0.1}, {"B+A", 0.2}, {"B+C", 0.15}, {"B+A+C", 0.35}}
	res, err := KILFE09KILFEComputePairSynergy(arms)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !KILFE09approxEqual(res.LiftA, 0.2, 1e-12) {
		t.Errorf("unexpected LiftA: got %v want 0.2", res.LiftA)
	}
	if !KILFE09approxEqual(res.LiftC, 0.15, 1e-12) {
		t.Errorf("unexpected LiftC: got %v want 0.15", res.LiftC)
	}
	if !KILFE09approxEqual(res.Interaction, 0.10, 1e-12) {
		t.Errorf("unexpected Interaction: got %v want 0.10", res.Interaction)
	}
}

func TestKILFE09KILFERedundantFactor(t *testing.T) {
	arms := []KILFE09KILFEFeatureArm{{"B", 0.1}, {"B+A", 0.1}, {"B+C", 0.1}, {"B+A+C", 0.1}}
	res, err := KILFE09KILFEComputePairSynergy(arms)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !KILFE09approxEqual(res.LiftA, 0, 1e-12) || !KILFE09approxEqual(res.LiftC, 0, 1e-12) {
		t.Errorf("redundant factors should yield zero lifts: %v %v", res.LiftA, res.LiftC)
	}
	if !KILFE09approxEqual(res.Interaction, 0, 1e-12) {
		t.Errorf("interaction should be zero, got %v", res.Interaction)
	}
}

func TestKILFE09KILFEAntagonistic(t *testing.T) {
	arms := []KILFE09KILFEFeatureArm{{"B", 0.1}, {"B+A", 0.3}, {"B+C", 0.2}, {"B+A+C", 0.2}}
	res, err := KILFE09KILFEComputePairSynergy(arms)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !KILFE09approxEqual(res.LiftA, 0, 1e-12) {
		t.Errorf("expected LiftA 0, got %v", res.LiftA)
	}
	if !KILFE09approxEqual(res.LiftC, -0.1, 1e-12) {
		t.Errorf("expected LiftC -0.1, got %v", res.LiftC)
	}
	if !KILFE09approxEqual(res.Interaction, -0.2, 1e-12) {
		t.Errorf("expected Interaction -0.2, got %v", res.Interaction)
	}
}

func TestKILFE09KILFEUnmatchedArm(t *testing.T) {
	armNames := []string{"B+A", "B+C", "B+A+C"}
	arms := make([]KILFE09KILFEFeatureArm, 0, len(armNames))
	for _, name := range armNames {
		arms = append(arms, KILFE09KILFEFeatureArm{Name: name, Score: 0.1})
	}
	if _, err := KILFE09KILFEComputePairSynergy(arms); err == nil {
		t.Fatalf("expected error for missing B, got none")
	}
}

func TestKILFE09KILFEShuffledRecords(t *testing.T) {
	arms := []KILFE09KILFEFeatureArm{{"B+A+C", 0.35}, {"B", 0.1}, {"B+C", 0.15}, {"B+A", 0.2}}
	if _, err := KILFE09KILFEComputePairSynergy(arms); err != nil {
		t.Fatalf("unexpected error with shuffled records: %v", err)
	}
}

func TestKILFE09KILFEOverflow(t *testing.T) {
	// Use a value that will overflow when added.
	never := math.MaxFloat64
	arms := []KILFE09KILFEFeatureArm{{"B", never}, {"B+A", never}, {"B+C", never}, {"B+A+C", never * 2}}
	if _, err := KILFE09KILFEComputePairSynergy(arms); err == nil {
		t.Fatalf("expected error due to non‑finite score, got none")
	}
}
