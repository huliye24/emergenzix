package strategy

import (
	"math"
	"testing"
)

func TestKILRL06UpdateGateAcceptsValid(t *testing.T) {
	// Limits: max step 1.0, max norm 5.0
	gate := KILRL06NewUpdateGate(1.0, 5.0)
	grad := []float64{0.5, -0.4, 0.3}
	before := "hashA"
	after := "hashB"
	episode := "ep1"

	clipped, err := gate.ValidateUpdate(before, after, episode, grad)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if len(clipped) != len(grad) {
		t.Fatalf("clipped len mismatch")
	}
}

func TestKILRL06UpdateGateClipsLargeStep(t *testing.T) {
	gate := KILRL06NewUpdateGate(0.8, 10.0)
	grad := []float64{2.0, -3.0, 0.5}
	before, after, ep := "hashA", "hashB", "ep2"

	clipped, err := gate.ValidateUpdate(before, after, ep, grad)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	for _, v := range clipped {
		if math.Abs(v) > 0.8+1e-12 {
			// allow small round
			t.Fatalf("value %v exceeds max step %#v", v, 0.8)
		}
	}
}

func TestKILRL06UpdateGateRejectsZeroGradient(t *testing.T) {
	gate := KILRL06NewUpdateGate(1.0, 5.0)
	grad := []float64{0, 0, 0}
	_, err := gate.ValidateUpdate("h1", "h2", "ep3", grad)
	if err != KILRL06ErrZeroGradient {
		t.Fatalf("expected ErrZeroGradient, got %v", err)
	}
}

func TestKILRL06UpdateGateRejectsNonFinite(t *testing.T) {
	gate := KILRL06NewUpdateGate(1.0, 5.0)
	grad := []float64{math.NaN(), 0.5}
	_, err := gate.ValidateUpdate("h1", "h2", "ep4", grad)
	if err != KILRL06ErrNonFinite {
		t.Fatalf("expected ErrNonFinite, got %v", err)
	}
}

func TestKILRL06UpdateGateRejectsDuplicateEpisode(t *testing.T) {
	gate := KILRL06NewUpdateGate(1.0, 5.0)
	grad := []float64{0.5}
	_, err := gate.ValidateUpdate("h1", "h2", "dup", grad)
	if err != nil {
		t.Fatalf("first call should succeed, got %v", err)
	}
	_, err = gate.ValidateUpdate("h3", "h4", "dup", grad)
	if err != KILRL06ErrDuplicateEpisode {
		t.Fatalf("expected ErrDuplicateEpisode, got %v", err)
	}
}

func TestKILRL06UpdateGateRejectsUnchangedPolicy(t *testing.T) {
	gate := KILRL06NewUpdateGate(1.0, 5.0)
	grad := []float64{0.5}
	_, err := gate.ValidateUpdate("h1", "h1", "ep5", grad)
	if err != KILRL06ErrPolicyUnchanged {
		t.Fatalf("expected ErrPolicyUnchanged, got %v", err)
	}
}
