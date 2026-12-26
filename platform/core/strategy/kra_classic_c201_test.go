package strategy

import "testing"

func TestAdverseSelectionBuy(t *testing.T) {
	c := &KRAClassicC201{}
	// price 100, BUY direction, windows relative changes
	windows := []float64{0.02, -0.05, 0.01} // -5% is worst for buy
	expected := -0.05
	got := c.AdverseSelection(100.0, Buy, windows)
	if got != expected {
		t.Fatalf("expected %f, got %f", expected, got)
	}
}

func TestAdverseSelectionSell(t *testing.T) {
	c := &KRAClassicC201{}
	// price 100, SELL direction, windows relative changes
	windows := []float64{0.02, -0.04, 0.03} // +3% is worst for sell
	expected := 0.03
	got := c.AdverseSelection(100.0, Sell, windows)
	if got != expected {
		t.Fatalf("expected %f, got %f", expected, got)
	}
}

func TestAdverseSelectionEmpty(t *testing.T) {
	c := &KRAClassicC201{}
	windows := []float64{}
	got := c.AdverseSelection(100, Buy, windows)
	if got != 0.0 {
		t.Fatalf("expected 0.0 for empty windows, got %f", got)
	}
}
