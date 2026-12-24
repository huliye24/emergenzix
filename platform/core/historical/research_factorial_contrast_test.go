package historical

import (
	"math"
	"testing"
)

// helper to create an FactorialObservation
func obs(b, f1, f2 string, out float64, contract string) FactorialObservation {
	return FactorialObservation{BlockID: b, Factor1: f1, Factor2: f2, Outcome: out, ContractID: contract}
}

func TestH193_AdditiveNoInteraction(t *testing.T) {
	obsSlice := []FactorialObservation{
		obs("B01", "0", "0", 10, "C1"),
		obs("B01", "0", "1", 10, "C1"),
		obs("B01", "1", "0", 20, "C1"),
		obs("B01", "1", "1", 20, "C1"),
	}
	res, err := ComputeContrasts(obsSlice)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := res["B01"]
	if r.A != 10 || r.B != 0 || r.Interaction != 0 {
		t.Fatalf("unexpected contrasts: %+v", r)
	}
}

func TestH193_InteractionPositive(t *testing.T) {
	obsSlice := []FactorialObservation{
		obs("B02", "0", "0", 0, "C1"),
		obs("B02", "0", "1", 0, "C1"),
		obs("B02", "1", "0", 0, "C1"),
		obs("B02", "1", "1", 4, "C1"),
	}
	res, err := ComputeContrasts(obsSlice)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := res["B02"]
	if r.Interaction != 4 {
		t.Fatalf("expected interaction 4, got %v", r.Interaction)
	}
}

func TestH193_InteractionNegative(t *testing.T) {
	obsSlice := []FactorialObservation{
		obs("B03", "0", "0", 4, "C1"),
		obs("B03", "0", "1", 4, "C1"),
		obs("B03", "1", "0", 4, "C1"),
		obs("B03", "1", "1", 0, "C1"),
	}
	res, err := ComputeContrasts(obsSlice)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := res["B03"]
	if r.Interaction != -4 {
		t.Fatalf("expected interaction -4, got %v", r.Interaction)
	}
}

func TestH193_ZerosAndTies(t *testing.T) {
	obsSlice := []FactorialObservation{
		obs("B04", "0", "0", 0, "C1"),
		obs("B04", "0", "1", 0, "C1"),
		obs("B04", "1", "0", 0, "C1"),
		obs("B04", "1", "1", 0, "C1"),
	}
	res, err := ComputeContrasts(obsSlice)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := res["B04"]
	if r.A != 0 || r.B != 0 || r.Interaction != 0 {
		t.Fatalf("unexpected contrasts: %+v", r)
	}
}

func TestH193_MissingCell(t *testing.T) {
	obsSlice := []FactorialObservation{
		obs("B05", "0", "0", 1, "C1"),
		obs("B05", "0", "1", 1, "C1"),
		obs("B05", "1", "0", 1, "C1"),
		// missing 11
	}
	if _, err := ComputeContrasts(obsSlice); err == nil {
		t.Fatalf("expected error for missing cell, got nil")
	}
}

func TestH193_DuplicateCell(t *testing.T) {
	obsSlice := []FactorialObservation{
		obs("B06", "0", "0", 1, "C1"),
		obs("B06", "0", "0", 2, "C1"), // duplicate
		obs("B06", "1", "0", 1, "C1"),
		obs("B06", "1", "1", 1, "C1"),
	}
	if _, err := ComputeContrasts(obsSlice); err == nil {
		t.Fatalf("expected error for duplicate cell, got nil")
	}
}

func TestH193_NonfiniteOutcome(t *testing.T) {
	obsSlice := []FactorialObservation{
		obs("B07", "0", "0", math.NaN(), "C1"),
		obs("B07", "0", "1", 1, "C1"),
		obs("B07", "1", "0", 1, "C1"),
		obs("B07", "1", "1", 1, "C1"),
	}
	if _, err := ComputeContrasts(obsSlice); err == nil {
		t.Fatalf("expected error for nonfinite outcome, got nil")
	}
}

func TestH193_Overflow(t *testing.T) {
	large := math.MaxFloat64
	obsSlice := []FactorialObservation{
		obs("B08", "0", "0", large, "C1"),
		obs("B08", "0", "1", large, "C1"),
		obs("B08", "1", "0", -large, "C1"),
		obs("B08", "1", "1", large, "C1"),
	}
	if _, err := ComputeContrasts(obsSlice); err == nil {
		t.Fatalf("expected error for overflow, got nil")
	}
}

func TestH193_ShuffledInput(t *testing.T) {
	obsSlice := []FactorialObservation{
		obs("B09", "1", "1", 5, "C1"),
		obs("B09", "0", "1", 5, "C1"),
		obs("B09", "1", "0", 15, "C1"),
		obs("B09", "0", "0", 10, "C1"),
	}
	res, err := ComputeContrasts(obsSlice)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	r := res["B09"]
	if r.A != 2.5 || r.B != -7.5 || r.Interaction != -5 {
		t.Fatalf("unexpected contrasts: %+v", r)
	}
}

func TestH193_MultipleBlocks(t *testing.T) {
	obsSlice := []FactorialObservation{
		obs("B10", "0", "0", 1, "C1"),
		obs("B10", "0", "1", 2, "C1"),
		obs("B10", "1", "0", 3, "C1"),
		obs("B10", "1", "1", 4, "C1"),
		obs("B11", "0", "0", 2, "C1"),
		obs("B11", "0", "1", 4, "C1"),
		obs("B11", "1", "0", 6, "C1"),
		obs("B11", "1", "1", 8, "C1"),
	}
	res, err := ComputeContrasts(obsSlice)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	summary, e := FactorialContrasts(obsSlice)
	if e != nil || summary.Count != 2 || summary.Mean != (ContrastResult{3, 1.5, 0}) || summary.Blocks[0] != "B10" {
		t.Fatal(summary, e)
	}
	r1 := res["B10"]
	if r1.A != 2 || r1.B != 1 || r1.Interaction != 0 {
		t.Fatalf("block B10 incorrect: %+v", r1)
	}
	r2 := res["B11"]
	if r2.A != 4 || r2.B != 2 || r2.Interaction != 0 {
		t.Fatalf("block B11 incorrect: %+v", r2)
	}
}
