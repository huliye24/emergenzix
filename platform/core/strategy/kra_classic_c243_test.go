package strategy

import "testing"

func TestSubPeriodTrendUp(t *testing.T) {
	prices := []float64{1, 2, 3, 4, 5, 6}
	// window 3, first window avg 2, second avg 5
	if tr := SubPeriodTrend(prices, 3); tr != "up" {
		t.Fatalf("expected up, got %s", tr)
	}
}

func TestSubPeriodTrendDown(t *testing.T) {
	prices := []float64{6, 5, 4, 3, 2, 1}
	if tr := SubPeriodTrend(prices, 3); tr != "down" {
		t.Fatalf("expected down, got %s", tr)
	}
}

func TestSubPeriodTrendFlat(t *testing.T) {
	prices := []float64{3, 3, 3, 3, 3, 3}
	if tr := SubPeriodTrend(prices, 3); tr != "flat" {
		t.Fatalf("expected flat, got %s", tr)
	}
}

func TestHasStructuralBreak(t *testing.T) {
	prices := []float64{1, 2, 3, 4, 5, 6, 5, 4, 3}
	// windows of 3: [1,2,3]->avg2, [4,5,6]->avg5 up then [5,4,3]->avg4 down
	if !HasStructuralBreak(prices, 3) {
		t.Fatalf("expected structural break, got none")
	}
}

func TestHasStructuralBreakNone(t *testing.T) {
	prices := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9}
	if HasStructuralBreak(prices, 3) {
		t.Fatalf("expected no structural break")
	}
}
