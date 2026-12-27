package strategy

import "testing"

func TestKRAC115KRAClassicC115_Buy(t *testing.T) {
	k := KRAC115KRAClassicC115{}
	// ascending prices 1..20
	prices := make([]float64, 20)
	for i := 0; i < 20; i++ {
		prices[i] = float64(i + 1)
	}
	action, err := k.Evaluate(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if action != "BUY" {
		t.Fatalf("expected BUY, got %s", action)
	}
}

func TestKRAC115KRAClassicC115_Sell(t *testing.T) {
	k := KRAC115KRAClassicC115{}
	// descending prices 20..1
	prices := make([]float64, 20)
	for i := 0; i < 20; i++ {
		prices[i] = float64(20 - i)
	}
	action, err := k.Evaluate(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if action != "SELL" {
		t.Fatalf("expected SELL, got %s", action)
	}
}

func TestKRAC115KRAClassicC115_Hold(t *testing.T) {
	k := KRAC115KRAClassicC115{}
	// flat prices
	prices := make([]float64, 20)
	for i := range prices {
		prices[i] = 10
	}
	action, err := k.Evaluate(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if action != "HOLD" {
		t.Fatalf("expected HOLD, got %s", action)
	}
}

func TestKRAC115KRAClassicC115_Insufficient(t *testing.T) {
	k := KRAC115KRAClassicC115{}
	prices := []float64{1, 2, 3}
	_, err := k.Evaluate(prices)
	if err == nil {
		t.Fatalf("expected error for insufficient data")
	}
}
