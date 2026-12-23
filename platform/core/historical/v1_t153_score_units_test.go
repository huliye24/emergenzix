package historical

import (
	"math"
	"testing"
)

// TestV1T153_5_Normal verifies profit calculation with complete data.
func TestV1T153_5_Normal(t *testing.T) {
	start := 500.0
	cost := 200.0
	res := &ExperimentResult{ArmResults: []ArmResult{{
		Symbol:        "BTC",
		StrategyID:    "stratA",
		Position:      50.0,
		EquitySummary: 1000.0,
	}}}
	units := ScoreUnitsFromResult(res, &start, &cost)
	if len(units) != 1 {
		t.Fatalf("expected 1 unit, got %d", len(units))
	}
	u := units[0]
	if u.Profit != 300.0 {
		t.Fatalf("expected profit 300, got %v", u.Profit)
	}
}

// TestV1T153_5_ZeroEquity ensures profit is zero when equity is zero.
func TestV1T153_5_ZeroEquity(t *testing.T) {
	start := 500.0
	cost := 200.0
	res := &ExperimentResult{ArmResults: []ArmResult{{
		Symbol:        "BTC",
		StrategyID:    "stratB",
		Position:      0.0,
		EquitySummary: 0.0,
	}}}
	units := ScoreUnitsFromResult(res, &start, &cost)
	if units[0].Profit != 0.0 {
		t.Fatalf("expected profit 0, got %v", units[0].Profit)
	}
}

// TestV1T153_5_NaNEquity ensures profit is zero when equity is NaN.
func TestV1T153_5_NaNEquity(t *testing.T) {
	start := 500.0
	cost := 200.0
	res := &ExperimentResult{ArmResults: []ArmResult{{
		Symbol:        "BTC",
		StrategyID:    "stratC",
		Position:      10.0,
		EquitySummary: math.NaN(),
	}}}
	units := ScoreUnitsFromResult(res, &start, &cost)
	if units[0].Profit != 0.0 {
		t.Fatalf("expected profit 0 for NaN equity, got %v", units[0].Profit)
	}
}

// TestV1T153_5_MissingCaps ensures profit is zero when startCapital or costBase are missing.
func TestV1T153_5_MissingCaps(t *testing.T) {
	res := &ExperimentResult{ArmResults: []ArmResult{{
		Symbol:        "BTC",
		StrategyID:    "stratD",
		Position:      20.0,
		EquitySummary: 800.0,
	}}}
	// No caps provided
	units := ScoreUnitsFromResult(res, nil, nil)
	if units[0].Profit != 0.0 {
		t.Fatalf("expected profit 0 when caps missing, got %v", units[0].Profit)
	}
	// Only startCapital provided
	sc := 500.0
	units = ScoreUnitsFromResult(res, &sc, nil)
	if units[0].Profit != 0.0 {
		t.Fatalf("expected profit 0 when costBase missing, got %v", units[0].Profit)
	}
	// Only costBase provided
	cb := 200.0
	units = ScoreUnitsFromResult(res, nil, &cb)
	if units[0].Profit != 0.0 {
		t.Fatalf("expected profit 0 when startCapital missing, got %v", units[0].Profit)
	}
}
