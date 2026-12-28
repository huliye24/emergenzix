package strategy

import (
	"math"
	"testing"
)

func TestKILNE10KILNEComparePairedPortfolios_Valid(t *testing.T) {
	baseline := KILNE10KILNEPortfolioCandidate{
		ID:           "measure-001",
		NetReturn:    10.0,
		DownsideRisk: 3.0,
		Cost:         1.0,
	}
	candidate := KILNE10KILNEPortfolioCandidate{
		ID:           "measure-001",
		NetReturn:    12.5,
		DownsideRisk: 2.5,
		Cost:         1.2,
	}

	ed, err := KILNE10KILNEComparePairedPortfolios(baseline, candidate)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := ed.NetReturnDiff; got != 2.5 {
		t.Errorf("NetReturnDiff = %v, want 2.5", got)
	}
	if got := ed.DownsideRiskDiff; got != -0.5 {
		t.Errorf("DownsideRiskDiff = %v, want -0.5", got)
	}
	// Allow small floating‑point tolerance for cost difference.
	if diff := math.Abs(ed.CostDiff - 0.2); diff > 1e-9 {
		t.Errorf("CostDiff = %v, want ~0.2", ed.CostDiff)
	}
	if !ed.Support {
		t.Errorf("expected Support true")
	}
}

func TestKILNE10KILNEComparePairedPortfolios_MismatchID(t *testing.T) {
	baseline := KILNE10KILNEPortfolioCandidate{ID: "a"}
	candidate := KILNE10KILNEPortfolioCandidate{ID: "b"}
	if _, err := KILNE10KILNEComparePairedPortfolios(baseline, candidate); err == nil {
		t.Fatalf("expected error for mismatched IDs")
	}
}

func TestKILNE10KILNEComparePairedPortfolios_Overflow(t *testing.T) {
	baseline := KILNE10KILNEPortfolioCandidate{ID: "overflow", NetReturn: -math.MaxFloat64, DownsideRisk: 0, Cost: 0}
	candidate := KILNE10KILNEPortfolioCandidate{ID: "overflow", NetReturn: math.MaxFloat64, DownsideRisk: 0, Cost: 0}
	if _, err := KILNE10KILNEComparePairedPortfolios(baseline, candidate); err == nil {
		t.Fatalf("expected error due to overflow producing Inf")
	}
}
