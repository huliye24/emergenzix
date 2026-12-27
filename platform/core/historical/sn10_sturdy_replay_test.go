package historical

import (
	"math"
	"testing"
)

func sn10AlmostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestReplaySturdyAllocationSimple(t *testing.T) {
	weightMap := map[string]float64{"poolA": 1.0}
	cash := 1000.0
	poolNames := []string{"poolA"}
	poolReturns := [][]float64{{0.10}, {0.05}}
	sideCost := 0.0

	res, err := ReplaySturdyAllocation(weightMap, cash, poolReturns, poolNames, sideCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedCand := []float64{0.10, 0.05}
	expectedEqual := []float64{0.10, 0.05}
	expectedCash := []float64{0.0, 0.0}

	for i, r := range res.CandidatePeriodReturns {
		if !sn10AlmostEqual(r, expectedCand[i], 1e-12) {
			t.Errorf("candidate period %d: got %v, want %v", i, r, expectedCand[i])
		}
	}
	for i, r := range res.EqualPeriodReturns {
		if !sn10AlmostEqual(r, expectedEqual[i], 1e-12) {
			t.Errorf("equal period %d: got %v, want %v", i, r, expectedEqual[i])
		}
	}
	for i, r := range res.CashPeriodReturns {
		if !sn10AlmostEqual(r, expectedCash[i], 1e-12) {
			t.Errorf("cash period %d: got %v, want %v", i, r, expectedCash[i])
		}
	}

	// cumulative returns
	expectedCum := (1+0.10)*(1+0.05) - 1
	if !sn10AlmostEqual(res.CandidateCumReturn, expectedCum, 1e-12) {
		t.Errorf("candidate cum: got %v, want %v", res.CandidateCumReturn, expectedCum)
	}
	if !sn10AlmostEqual(res.EqualCumReturn, expectedCum, 1e-12) {
		t.Errorf("equal cum: got %v, want %v", res.EqualCumReturn, expectedCum)
	}
	if !sn10AlmostEqual(res.CashCumReturn, 0, 1e-12) {
		t.Errorf("cash cum: got %v, want 0", res.CashCumReturn)
	}
	if !sn10AlmostEqual(res.MaxDrawdown, 0, 1e-12) {
		t.Errorf("max drawdown: got %v, want 0", res.MaxDrawdown)
	}
	if !sn10AlmostEqual(res.BaselineDiff, 0, 1e-12) {
		t.Errorf("baseline diff: got %v, want 0", res.BaselineDiff)
	}
}

func TestReplaySturdyAllocationMixed(t *testing.T) {
	weightMap := map[string]float64{"A": 0.6, "B": 0.4}
	cash := 1000.0
	poolNames := []string{"A", "B"}
	poolReturns := [][]float64{{0.10, 0.20}}
	sideCost := 0.0

	res, err := ReplaySturdyAllocation(weightMap, cash, poolReturns, poolNames, sideCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedCand := []float64{0.6*0.10 + 0.4*0.20}
	expectedEqual := []float64{(0.10 + 0.20) / 2}

	if !sn10AlmostEqual(res.CandidatePeriodReturns[0], expectedCand[0], 1e-12) {
		t.Errorf("candidate period 0: got %v, want %v", res.CandidatePeriodReturns[0], expectedCand[0])
	}
	if !sn10AlmostEqual(res.EqualPeriodReturns[0], expectedEqual[0], 1e-12) {
		t.Errorf("equal period 0: got %v, want %v", res.EqualPeriodReturns[0], expectedEqual[0])
	}

	// baseline diff should equal cumCandidate - cumEqual
	if !sn10AlmostEqual(res.BaselineDiff, res.CandidateCumReturn-res.EqualCumReturn, 1e-12) {
		t.Errorf("baseline diff mismatch: got %v, expected %v", res.BaselineDiff, res.CandidateCumReturn-res.EqualCumReturn)
	}
}
