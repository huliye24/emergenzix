package strategy

import "testing"

func TestKILFE10KILFEComputeComplement_Simple(t *testing.T) {
	records := []KILFE10KILFEBenchmark{
		{Asset: "A", Regime: "R1", Factor: "F1", Lift: 0.05},
		{Asset: "A", Regime: "R1", Factor: "F2", Lift: -0.04},
		{Asset: "B", Regime: "R1", Factor: "F1", Lift: 0.02},
		{Asset: "B", Regime: "R1", Factor: "F2", Lift: 0.01},
		{Asset: "C", Regime: "R2", Factor: "F1", Lift: -0.02},
	}
	stats, err := KILFE10KILFEComputeComplement(records, 0.01)
	if err != nil {
		t.Fatalf("computation error: %v", err)
	}
	if stats.Total != 3 {
		t.Fatalf("expected 3 cells, got %d", stats.Total)
	}
	if stats.Complement != 1 {
		t.Fatalf("expected 1 complementary cell, got %d", stats.Complement)
	}
	if stats.PosOnly != 1 {
		t.Fatalf("expected 1 pos‑only cell, got %d", stats.PosOnly)
	}
	if stats.NegOnly != 1 {
		t.Fatalf("expected 1 neg‑only cell, got %d", stats.NegOnly)
	}
}

func TestKILFE10KILFEComputeComplement_DuplicateErr(t *testing.T) {
	records := []KILFE10KILFEBenchmark{
		{Asset: "A", Regime: "R1", Factor: "F1", Lift: 0.05},
		{Asset: "A", Regime: "R1", Factor: "F1", Lift: 0.03}, // duplicate
	}
	_, err := KILFE10KILFEComputeComplement(records, 0.01)
	if err == nil {
		t.Fatalf("expected error for duplicate records, got nil")
	}
}

func TestKILFE10KILFEComputeComplement_Threshold(t *testing.T) {
	records := []KILFE10KILFEBenchmark{
		{Asset: "X", Regime: "Y", Factor: "F1", Lift: 0.009},  // below threshold
		{Asset: "X", Regime: "Y", Factor: "F2", Lift: -0.008}, // above negative threshold
	}
	stats, err := KILFE10KILFEComputeComplement(records, 0.01)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.Total != 1 {
		t.Fatalf("expected 1 cell, got %d", stats.Total)
	}
	if stats.Unknown != 1 {
		t.Fatalf("expected 1 unknown cell due to low magnitude, got %d", stats.Unknown)
	}
}
