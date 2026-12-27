package strategy

import (
	"math"
	"testing"
)

func TestKILNE20KILNEAuditLowHigh_Valid(t *testing.T) {
	scores := []KILNEScore{
		{ID: "a", Low: 0.1, High: 0.5},
		{ID: "b", Low: 0.2, High: 0.4},
	}
	miss, elim, err := KILNEAuditLowHigh(scores)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(miss) != 0 || len(elim) != 0 {
		t.Fatalf("expected no mismatches, got miss %v elim %v", miss, elim)
	}
}

func TestKILNE20KILNEAuditLowHigh_NonFinite(t *testing.T) {
	scores := []KILNEScore{
		{ID: "a", Low: 0.1, High: math.NaN()},
	}
	_, _, err := KILNEAuditLowHigh(scores)
	if err == nil {
		t.Fatalf("expected error for non‑finite score")
	}
}

func TestKILNE20KILNEAuditLowHigh_Duplicate(t *testing.T) {
	scores := []KILNEScore{
		{ID: "a", Low: 0.1, High: 0.5},
		{ID: "a", Low: 0.2, High: 0.6},
	}
	_, _, err := KILNEAuditLowHigh(scores)
	if err == nil {
		t.Fatalf("expected error for duplicate ID")
	}
}
