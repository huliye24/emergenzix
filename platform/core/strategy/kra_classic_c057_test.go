package strategy

import "testing"

func TestKRAC057CoveredCall_InTheMoney(t *testing.T) {
	cc := KRAC057CoveredCall{S0: 100, Path: []float64{111, 115, 120}, Strike: 110, Premium: 5}
	expected := float64(110 + 5 - 100) // min(120,110)+5-100
	if got := cc.PnL(); got != expected {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func TestKRAC057CoveredCall_OutOfTheMoney(t *testing.T) {
	cc := KRAC057CoveredCall{S0: 100, Path: []float64{90, 95, 98}, Strike: 110, Premium: 5}
	expected := float64(98 + 5 - 100) // final 98 + premium - 100
	if got := cc.PnL(); got != expected {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}

func TestKRAC057CoveredCall_EmptyPath(t *testing.T) {
	cc := KRAC057CoveredCall{S0: 100, Path: []float64{}, Strike: 110, Premium: 5}
	expected := 0.0
	if got := cc.PnL(); got != expected {
		t.Fatalf("expected %v, got %v", expected, got)
	}
}
