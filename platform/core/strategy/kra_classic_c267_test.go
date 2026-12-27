package strategy

import "testing"

func TestIsHighConsolidation_Success(t *testing.T) {
	ctx, err := NewGameMasterContext("BTCUSD", "Enter", 1, 0, "phase", 0, nil, "stage", 1622520000, "inv", nil, nil, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error creating context: %v", err)
	}
	params := IndicatorParams{TrendLookback: 10, MinConsolidationPeriods: 5, RangeThreshold: 0.02}

	// Build a price series: 10-period up trend + 5-period consolidation
	up := GeneratePriceSeries(100.0, 10, 0.5)
	cons := []float64{104.5, 104.51, 104.49, 104.5, 104.51}
	prices := append(up, cons...)

	if !IsHighConsolidation(ctx, prices, params) {
		t.Fatalf("expected true for valid high consolidation pattern")
	}
}

func TestIsHighConsolidation_Failure_Trend(t *testing.T) {
	ctx, err := NewGameMasterContext("BTCUSD", "Enter", 1, 0, "phase", 0, nil, "stage", 1622520000, "inv", nil, nil, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error creating context: %v", err)
	}
	params := IndicatorParams{TrendLookback: 10, MinConsolidationPeriods: 5, RangeThreshold: 0.02}

	// Decreasing trend in the last 10 periods
	deco := GeneratePriceSeries(100.0, 15, -0.5)
	if IsHighConsolidation(ctx, deco, params) {
		t.Fatalf("expected false when trend is not up")
	}
}

func TestIsHighConsolidation_Failure_Range(t *testing.T) {
	ctx, err := NewGameMasterContext("BTCUSD", "Enter", 1, 0, "phase", 0, nil, "stage", 1622520000, "inv", nil, nil, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error creating context: %v", err)
	}
	params := IndicatorParams{TrendLookback: 10, MinConsolidationPeriods: 5, RangeThreshold: 0.02}

	up := GeneratePriceSeries(100.0, 10, 0.5)
	// Large range consolidation
	cons := []float64{104.5, 107.5, 104.5, 107.5, 104.5}
	prices := append(up, cons...)

	if IsHighConsolidation(ctx, prices, params) {
		t.Fatalf("expected false when consolidation range exceeds threshold")
	}
}

func TestIsHighConsolidation_Failure_InsufficientData(t *testing.T) {
	ctx, err := NewGameMasterContext("BTCUSD", "Enter", 1, 0, "phase", 0, nil, "stage", 1622520000, "inv", nil, nil, "safe", false, true)
	if err != nil {
		t.Fatalf("unexpected error creating context: %v", err)
	}
	params := IndicatorParams{TrendLookback: 10, MinConsolidationPeriods: 5, RangeThreshold: 0.02}

	// Only 12 periods, but needed 15
	short := GeneratePriceSeries(100.0, 12, 0.5)
	if IsHighConsolidation(ctx, short, params) {
		t.Fatalf("expected false when insufficient number of periods")
	}
}

func TestMonitorDuration_Success(t *testing.T) {
	params := IndicatorParams{TrendLookback: 10, MinConsolidationPeriods: 5, RangeThreshold: 0.02}
	// Use same series as success case
	up := GeneratePriceSeries(100.0, 10, 0.5)
	cons := []float64{104.5, 104.51, 104.49, 104.5, 104.51}
	prices := append(up, cons...)
	dur := MonitorDuration(prices, params)
	if dur != 6 {
		t.Fatalf("expected MonitorDuration to return 6, got %d", dur)
	}
}
