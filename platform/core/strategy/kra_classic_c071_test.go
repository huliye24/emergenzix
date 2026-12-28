package strategy

import (
	"math"
	"testing"
)

func TestKRAC071AnalyzeMarket_Simple(t *testing.T) {
	data := []KRAC071Milestone{
		{Date: 1, BTCShare: 0.6, AltShare: 0.4, FrozenPool: 100},
		{Date: 2, BTCShare: 0.7, AltShare: 0.3, FrozenPool: 110},
		{Date: 3, BTCShare: 0.65, AltShare: 0.35, FrozenPool: 120},
	}
	avg, change, err := KRAC071AnalyzeMarket(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedAvg := (0.6 + 0.7 + 0.65) / 3
	if math.Abs(avg-expectedAvg) > 1e-9 {
		t.Fatalf("expected avg %f, got %f", expectedAvg, avg)
	}

	expectedChange := 20.0
	if math.Abs(change-expectedChange) > 1e-9 {
		t.Fatalf("expected change %f, got %f", expectedChange, change)
	}
}

func TestKRAC071AnalyzeMarket_Empty(t *testing.T) {
	_, _, err := KRAC071AnalyzeMarket(nil)
	if err == nil {
		t.Fatalf("expected error on empty data, got nil")
	}
}

// The following test ensures the function handles negative frozen pool change.
func TestKRAC071AnalyzeMarket_NegativeFrozenChange(t *testing.T) {
	data := []KRAC071Milestone{
		{Date: 1, BTCShare: 0.5, AltShare: 0.5, FrozenPool: 150},
		{Date: 2, BTCShare: 0.55, AltShare: 0.45, FrozenPool: 140}, // decreased
	}
	_, change, err := KRAC071AnalyzeMarket(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(change-(-10)) > 1e-9 {
		t.Fatalf("expected change -10, got %f", change)
	}
}
