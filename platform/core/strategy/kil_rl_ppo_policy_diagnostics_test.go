package strategy

import (
	"math"
	"testing"
)

const kilrl19TestEpsilon = 1e-8

func TestKILRL19ComputeDiagnosticsIdentical(t *testing.T) {
	oldProb := []float64{0.3, 0.7}
	newProb := []float64{0.3, 0.7}
	litProb := []float64{0.3, 0.7}
	diag, err := KILRL19ComputeDiagnostics(oldProb, newProb, litProb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(diag.KLOldNew) > 1e-12 || math.Abs(diag.KLNewOld) > 1e-12 {
		t.Errorf("expected KL zeros, got %v %v", diag.KLOldNew, diag.KLNewOld)
	}
	expectedEntropy := -(0.3*math.Log(0.3) + 0.7*math.Log(0.7))
	if math.Abs(diag.Entropy-expectedEntropy) > 1e-12 {
		t.Errorf("entropy mismatch: got %v, expect %v", diag.Entropy, expectedEntropy)
	}
	if diag.ClipFrac != 0 {
		t.Errorf("clip fraction expected 0, got %v", diag.ClipFrac)
	}
}

func TestKILRL19ComputeDiagnosticsPermutation(t *testing.T) {
	oldProb := []float64{0.2, 0.8}
	newProb := []float64{0.8, 0.2}
	litProb := []float64{0.5, 0.5}
	diag, err := KILRL19ComputeDiagnostics(oldProb, newProb, litProb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if diag.KLOldNew == 0 {
		t.Errorf("expected non-zero KL(old||new)")
	}
	if diag.KLNewOld == 0 {
		t.Errorf("expected non-zero KL(new||old)")
	}
}

func TestKILRL19PositiveOldZeroNew(t *testing.T) {
	oldProb := []float64{0.5, 0.5}
	newProb := []float64{0, 1}
	litProb := []float64{0.4, 0.6}
	_, err := KILRL19ComputeDiagnostics(oldProb, newProb, litProb)
	if err == nil {
		t.Fatalf("expected error for KL undefined, got nil")
	}
}

func TestKILRL19OneAction(t *testing.T) {
	oldProb := []float64{1.0}
	newProb := []float64{1.0}
	litProb := []float64{1.0}
	diag, err := KILRL19ComputeDiagnostics(oldProb, newProb, litProb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if diag.KLOldNew != 0 || diag.KLNewOld != 0 {
		t.Errorf("expected KL zeros for one action, got %+v", diag)
	}
	if diag.Entropy != 0 {
		t.Errorf("expected zero entropy, got %v", diag.Entropy)
	}
}

func TestKILRL19ClipFraction(t *testing.T) {
	newProb := []float64{kilrl19TestEpsilon * 10, kilrl19TestEpsilon * 0.5, 0.5, 0.5}
	oldProb := []float64{0.25, 0.25, 0.25, 0.25}
	litProb := []float64{0.25, 0.25, 0.25, 0.25}
	diag, err := KILRL19ComputeDiagnostics(oldProb, newProb, litProb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedClip := 2.0 / 4.0
	if math.Abs(diag.ClipFrac-expectedClip) > 1e-12 {
		t.Errorf("clip fraction expected %v, got %v", expectedClip, diag.ClipFrac)
	}
}
