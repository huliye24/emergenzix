package strategy

import (
	"math"
	"testing"
)

func TestKILAC06KilAlphaFitReceipt(t *testing.T) {
	r, err := KILAC06NewKilAlphaFitReceipt("poolhash", []float64{0.5, 0.5}, "scaler1", "fitCohort1", "solverV1", 0.1, 10000, "policyA", "evalCohort1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	sig1 := r.Signature()

	// Determinism: same inputs produce same signature
	r2, _ := KILAC06NewKilAlphaFitReceipt("poolhash", []float64{0.5, 0.5}, "scaler1", "fitCohort1", "solverV1", 0.1, 10000, "policyA", "evalCohort1")
	if sig1 != r2.Signature() {
		t.Errorf("signature mismatch for identical inputs: %s vs %s", sig1, r2.Signature())
	}

	// Different coefficient yields different signature
	r3, _ := KILAC06NewKilAlphaFitReceipt("poolhash", []float64{0.4, 0.6}, "scaler1", "fitCohort1", "solverV1", 0.1, 10000, "policyA", "evalCohort1")
	if sig1 == r3.Signature() {
		t.Errorf("signature should differ for different coefficients")
	}

	// Verify function
	if !r.Verify(r2) {
		t.Errorf("Verify failed for identical receipts")
	}
	if r.Verify(r3) {
		t.Errorf("Verify should fail for different receipts")
	}
}

func TestKILAC06InvalidReceipt(t *testing.T) {
	_, err := KILAC06NewKilAlphaFitReceipt("", []float64{0.5}, "scaler", "fit", "solver", 0.1, 10000, "policy", "eval")
	if err == nil {
		t.Errorf("expected error for empty pool hash")
	}
	_, err = KILAC06NewKilAlphaFitReceipt("hash", []float64{math.NaN()}, "scaler", "fit", "solver", 0.1, 10000, "policy", "eval")
	if err == nil {
		t.Errorf("expected error for non‑finite coefficient")
	}
}
