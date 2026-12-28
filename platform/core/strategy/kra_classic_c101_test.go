package strategy

import "testing"

func TestKRAC101KRAClassicC101_RunProfit(t *testing.T) {
	// synthetic price path: 1.0 -> 2.0 -> 1.5 -> 3.0
	// With exposure 1 ETH initially, profit increments: +1, -0.5, +1.5 = 2.0
	// No roll occurs because profit never reaches 20% of 1*initial price gap.
	k := KRAC101New()
	profit, err := k.Run([]float64{1.0, 2.0, 1.5, 3.0})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	expected := 2.0
	if profit != expected {
		t.Fatalf("expected profit %.2f, got %.2f", expected, profit)
	}
}

func TestKRAC101KRAClassicC101_RunEmpty(t *testing.T) {
	k := KRAC101New()
	if _, err := k.Run([]float64{}); err == nil {
		t.Fatalf("expected error on empty price list")
	}
}
