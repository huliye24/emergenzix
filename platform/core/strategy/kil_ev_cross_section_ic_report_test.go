package strategy

import (
	"fmt"
	"testing"
)

func TestKILEV01ComputeCrossSectionICReport_NormalCase(t *testing.T) {
	obs := []KILEV01ICObservation{
		{Date: "2021-01-01", Pearson: 0.5, Rank: 0.3, ValidPearson: true, ValidRank: true},
		{Date: "2021-01-02", Pearson: 0.7, Rank: 0.4, ValidPearson: true, ValidRank: true},
		{Date: "2021-01-03", Pearson: 0.6, Rank: 0.2, ValidPearson: true, ValidRank: true},
	}
	r, err := KILEV01ComputeCrossSectionICReport(obs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := r.MeanPearson(), 0.6; kilev01Float64Approx(got, want) != nil {
		t.Errorf("mean Pearson incorrect, got %f want %f", got, want)
	}
	if got, want := r.MeanRank(), 0.3; kilev01Float64Approx(got, want) != nil {
		t.Errorf("mean Rank incorrect, got %f want %f", got, want)
	}
	if r.PearsonCount != 3 || r.RankCount != 3 || r.UnknownCount != 0 {
		t.Errorf("counts mismatch: %+v", r)
	}
}

func TestKILEV01ComputeCrossSectionICReport_UnknownObservations(t *testing.T) {
	obs := []KILEV01ICObservation{
		{Date: "2021-01-01", Pearson: 0.5, Rank: 0.3, ValidPearson: true, ValidRank: true},
		{Date: "2021-01-02", Pearson: 0.0, Rank: 0.0, ValidPearson: false, ValidRank: false}, // unknown
		{Date: "2021-01-03", Pearson: 0.6, Rank: 0.2, ValidPearson: true, ValidRank: true},
	}
	r, err := KILEV01ComputeCrossSectionICReport(obs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.PearsonCount != 2 || r.RankCount != 2 || r.UnknownCount != 1 {
		t.Errorf("counts mismatch: %+v", r)
	}
	if got, want := r.MeanPearson(), 0.55; kilev01Float64Approx(got, want) != nil {
		t.Errorf("mean Pearson incorrect, got %f want %f", got, want)
	}
}

func TestKILEV01ComputeCrossSectionICReport_Validation(t *testing.T) {
	obs := []KILEV01ICObservation{{Date: "", Pearson: 0.5, Rank: 0.3, ValidPearson: true, ValidRank: true}}
	if _, err := KILEV01ComputeCrossSectionICReport(obs); err == nil {
		t.Errorf("expected error for empty date")
	}
}

// kilev01Float64Approx returns nil if two floats are within tolerance, otherwise an error.
func kilev01Float64Approx(a, b float64) error {
	const eps = 1e-9
	if a-b > eps || b-a > eps {
		return fmt.Errorf("%f != %f", a, b)
	}
	return nil
}
