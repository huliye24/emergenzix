package strategy

import "testing"

// helper to normalize map of weights
func kilev06CreateSnapshot(eq float64, pairs ...float64) KILEV06Snapshot {
	weights := make(map[string]float64)
	symbols := []string{"A", "B", "C", "D", "E"}
	for i, w := range pairs {
		if i < len(symbols) {
			weights[symbols[i]] = w
		}
	}
	return KILEV06Snapshot{Equity: eq, Weights: weights}
}

func TestKILEV06AuditTurnover_FullyInvestedRebalance(t *testing.T) {
	prev := KILEV06Snapshot{Equity: 1000, Weights: map[string]float64{}}
	curr := kilev06CreateSnapshot(1000, 0.2, 0.2, 0.2, 0.2, 0.2)
	fills := []KILEV06Fill{{"A", 200}, {"B", 200}, {"C", 200}, {"D", 200}, {"E", 200}}
	report := KILEV06AuditTurnover(prev, curr, fills)

	if report.GrossNotional != 1000 {
		t.Errorf("expected gross notional 1000, got %v", report.GrossNotional)
	}
	if report.HalfSumWeightChange != 0.5 {
		t.Errorf("expected half sum weight change 0.5, got %v", report.HalfSumWeightChange)
	}
	if report.RebalanceWeightChange != 1 {
		t.Errorf("expected rebalance weight change 1, got %v", report.RebalanceWeightChange)
	}
	if report.DriftWeightChange != 0 {
		t.Errorf("expected drift weight change 0, got %v", report.DriftWeightChange)
	}
}

func TestKILEV06AuditTurnover_NoFills_Drift(t *testing.T) {
	prev := kilev06CreateSnapshot(1000, 0.2, 0.2, 0.2, 0.2, 0.2)
	curr := kilev06CreateSnapshot(1000, 0.25, 0.25, 0.15, 0.15, 0.2)
	fills := []KILEV06Fill{}
	report := KILEV06AuditTurnover(prev, curr, fills)

	// compute expected weight changes
	expectedHalfSum := 0.5 * (0.05 + 0.05 + 0.05 + 0.05 + 0.0)
	if report.HalfSumWeightChange != expectedHalfSum {
		t.Errorf("expected half sum weight change %v, got %v", expectedHalfSum, report.HalfSumWeightChange)
	}
	if report.GrossNotional != 0 {
		t.Errorf("expected gross notional 0, got %v", report.GrossNotional)
	}
	if report.RebalanceWeightChange != 0 {
		t.Errorf("expected rebalance weight change 0, got %v", report.RebalanceWeightChange)
	}
}

func TestKILEV06AuditTurnover_LongShortFlip(t *testing.T) {
	prev := kilev06CreateSnapshot(1000, 0.2, 0.2, 0.2, 0.2, 0.2)
	curr := kilev06CreateSnapshot(1000, -0.2, -0.2, -0.2, -0.2, -0.2)
	fills := []KILEV06Fill{}
	report := KILEV06AuditTurnover(prev, curr, fills)

	expectedHalfSum := 0.5 * (0.4 * 5)
	if report.HalfSumWeightChange != expectedHalfSum {
		t.Errorf("expected half sum weight change %v, got %v", expectedHalfSum, report.HalfSumWeightChange)
	}
}

func TestKILEV06AuditTurnover_ExternalCashflow(t *testing.T) {
	prev := kilev06CreateSnapshot(1000, 0.2, 0.2, 0.2, 0.2, 0.2)
	// equity increases to 1100, weights remain same => weight changes due to equity shift
	curr := kilev06CreateSnapshot(1100, 0.2, 0.2, 0.2, 0.2, 0.2)
	fills := []KILEV06Fill{}
	report := KILEV06AuditTurnover(prev, curr, fills)
	// No weight change expected, half sum should be zero
	if report.HalfSumWeightChange != 0 {
		t.Errorf("expected half sum weight change 0, got %v", report.HalfSumWeightChange)
	}
}

func TestKILEV06AuditTurnover_ZeroOrOverflow(t *testing.T) {
	// zero equity should yield zero report
	prev := KILEV06Snapshot{Equity: 0, Weights: map[string]float64{}}
	curr := KILEV06Snapshot{Equity: 0, Weights: map[string]float64{}}
	report := KILEV06AuditTurnover(prev, curr, []KILEV06Fill{})
	if report.GrossNotional != 0 || report.HalfSumWeightChange != 0 {
		t.Errorf("expected zero report for zero equity, got %+v", report)
	}
}
