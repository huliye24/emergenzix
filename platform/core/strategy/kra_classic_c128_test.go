package strategy

import "testing"

func TestKRAC128KRAClassicC128_EvaluatePositive(t *testing.T) {
	prices := []float64{10, 9, 8, 7, 8.2}
	strat := KRAC128NewKRAClassicC128(prices)
	if !strat.Evaluate() {
		t.Fatalf("expected positive evaluation for down‑trend rebound")
	}
	plan := strat.NextPlan()
	if plan != "short at 8.20" {
		t.Fatalf("unexpected plan: %s", plan)
	}
}

func TestKRAC128KRAClassicC128_EvaluateNoRebound(t *testing.T) {
	prices := []float64{10, 9, 8, 7}
	strat := KRAC128NewKRAClassicC128(prices)
	if strat.Evaluate() {
		t.Fatalf("expected negative evaluation when no rebound")
	}
	if strat.ReasonForRejection() != "no rebound in last candle" {
		t.Fatalf("unexpected rejection reason: %s", strat.ReasonForRejection())
	}
}

func TestKRAC128KRAClassicC128_EvaluateNonDecreasing(t *testing.T) {
	prices := []float64{10, 11, 12, 13}
	strat := KRAC128NewKRAClassicC128(prices)
	if strat.Evaluate() {
		t.Fatalf("expected negative evaluation for non‑decreasing trend")
	}
	if strat.ReasonForRejection() != "price not strictly decreasing" {
		t.Fatalf("unexpected rejection reason: %s", strat.ReasonForRejection())
	}
}

// End of file
