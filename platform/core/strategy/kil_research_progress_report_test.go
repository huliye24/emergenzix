package strategy

import (
	"math"
	"testing"
)

// helper to create pointer to float64
func kilrp01Fptr(f float64) *float64 { return &f }

func TestKILRP01BuildReport_Normal(t *testing.T) {
	receipts := []KILRP01Receipt{
		{
			ID:                 "rec1",
			UseCase:            "train",
			Dataset:            "ds1",
			Generation:         "g1",
			MetricName:         "alpha",
			MetricUnit:         "pct",
			MetricValue:        kilrp01Fptr(0.1),
			IC:                 kilrp01Fptr(0.0488),
			Weight:             kilrp01Fptr(0.5),
			CostProtocol:       "cp1",
			Benchmark:          "base",
			ComputeBudget:      "cb1",
			Attempts:           10,
			Valid:              9,
			Failed:             1,
			Unknown:            0,
			DeclaredWorkBudget: 100,
			RuntimeUnits:       5,
		},
		{
			ID:                 "rec2",
			UseCase:            "train",
			Dataset:            "ds1",
			Generation:         "g1",
			MetricName:         "alpha",
			MetricUnit:         "pct",
			MetricValue:        kilrp01Fptr(0.05),
			IC:                 kilrp01Fptr(0.0511),
			Weight:             kilrp01Fptr(0.5),
			CostProtocol:       "cp1",
			Benchmark:          "base",
			ComputeBudget:      "cb1",
			Attempts:           8,
			Valid:              8,
			Failed:             0,
			Unknown:            0,
			DeclaredWorkBudget: 80,
			RuntimeUnits:       4,
		},
	}
	report, err := KILRP01BuildReport(receipts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.Incomparable {
		t.Fatalf("report should be comparable but marked incomparable")
	}
	if len(report.Factors) != 2 {
		t.Fatalf("expected 2 factor rows, got %d", len(report.Factors))
	}
	if report.Combination == nil {
		t.Fatalf("combination summary missing")
	}
	if report.Combination.CombinedIC == nil {
		t.Fatalf("combined IC missing")
	}
	// Combined should be weighted average = 0.04995
	expected := 0.04995
	if diff := math.Abs(*report.Combination.CombinedIC - expected); diff > 1e-5 {
		t.Fatalf("combined IC %v differs from expected %v", *report.Combination.CombinedIC, expected)
	}
	if report.KILRP01SearchEfficiency == nil {
		t.Fatalf("search efficiency missing")
	}
	if report.KILRP01SearchEfficiency.Attempts != 18 {
		t.Fatalf("attempts %d expected 18", report.KILRP01SearchEfficiency.Attempts)
	}
}

func TestKILRP01BuildReport_BaselineZeroRelativeGainUnknown(t *testing.T) {
	receipts := []KILRP01Receipt{
		{
			ID:                 "rec1",
			UseCase:            "train",
			Dataset:            "ds1",
			Generation:         "g1",
			MetricName:         "alpha",
			MetricUnit:         "pct",
			MetricValue:        kilrp01Fptr(0.1),
			IC:                 kilrp01Fptr(0.0),
			Weight:             kilrp01Fptr(0.5),
			CostProtocol:       "cp1",
			Benchmark:          "base",
			ComputeBudget:      "cb1",
			Attempts:           5,
			Valid:              5,
			Failed:             0,
			Unknown:            0,
			DeclaredWorkBudget: 50,
			RuntimeUnits:       3,
		},
		{
			ID:                 "rec2",
			UseCase:            "train",
			Dataset:            "ds1",
			Generation:         "g1",
			MetricName:         "alpha",
			MetricUnit:         "pct",
			MetricValue:        kilrp01Fptr(0.1),
			IC:                 kilrp01Fptr(0.02),
			Weight:             kilrp01Fptr(0.5),
			CostProtocol:       "cp1",
			Benchmark:          "base",
			ComputeBudget:      "cb1",
			Attempts:           5,
			Valid:              5,
			Failed:             0,
			Unknown:            0,
			DeclaredWorkBudget: 50,
			RuntimeUnits:       2,
		},
	}
	report, _ := KILRP01BuildReport(receipts)
	if report.Incomparable {
		t.Fatalf("expected comparable report")
	}
	if report.Combination.RelativeGain != nil {
		t.Fatalf("expected relative gain nil due to zero baseline, got %v", *report.Combination.RelativeGain)
	}
}

func TestKILRP01BuildReport_IncomparableDifferentDataset(t *testing.T) {
	reqs := []KILRP01Receipt{
		{
			ID:                 "rec1",
			UseCase:            "train",
			Dataset:            "ds1",
			Generation:         "g1",
			MetricName:         "alpha",
			MetricUnit:         "pct",
			MetricValue:        kilrp01Fptr(0.1),
			IC:                 kilrp01Fptr(0.05),
			Weight:             kilrp01Fptr(0.5),
			CostProtocol:       "cp1",
			Benchmark:          "base",
			ComputeBudget:      "cb1",
			Attempts:           5,
			Valid:              5,
			Failed:             0,
			Unknown:            0,
			DeclaredWorkBudget: 50,
			RuntimeUnits:       2,
		},
		{
			ID:                 "rec2",
			UseCase:            "train",
			Dataset:            "ds2", // different dataset
			Generation:         "g1",
			MetricName:         "alpha",
			MetricUnit:         "pct",
			MetricValue:        kilrp01Fptr(0.1),
			IC:                 kilrp01Fptr(0.06),
			Weight:             kilrp01Fptr(0.5),
			CostProtocol:       "cp1",
			Benchmark:          "base",
			ComputeBudget:      "cb1",
			Attempts:           5,
			Valid:              5,
			Failed:             0,
			Unknown:            0,
			DeclaredWorkBudget: 50,
			RuntimeUnits:       2,
		},
	}
	report, _ := KILRP01BuildReport(reqs)
	if !report.Incomparable {
		t.Fatalf("expected report to be incomparable due to dataset mismatch")
	}
}

func TestKILRP01BuildReport_EmptyInput(t *testing.T) {
	report, _ := KILRP01BuildReport([]KILRP01Receipt{})
	if !report.Incomparable {
		t.Fatalf("empty input should produce incomparable report")
	}
}

func TestKILRP01BuildReport_MissingIC(t *testing.T) {
	r := KILRP01Receipt{
		ID:                 "rec1",
		UseCase:            "train",
		Dataset:            "ds1",
		Generation:         "g1",
		MetricName:         "alpha",
		MetricUnit:         "pct",
		MetricValue:        kilrp01Fptr(0.1),
		IC:                 nil, // missing
		Weight:             kilrp01Fptr(0.5),
		CostProtocol:       "cp1",
		Benchmark:          "base",
		ComputeBudget:      "cb1",
		Attempts:           3,
		Valid:              3,
		Failed:             0,
		Unknown:            0,
		DeclaredWorkBudget: 30,
		RuntimeUnits:       2,
	}
	report, _ := KILRP01BuildReport([]KILRP01Receipt{r})
	if len(report.Factors) != 0 {
		t.Fatalf("expected no factor rows due to missing IC, got %d", len(report.Factors))
	}
}
