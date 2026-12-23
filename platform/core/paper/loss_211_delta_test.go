package paper

import (
	"math"
	"testing"
)

func TestLoss211C1(t *testing.T) {
	trades := []Trade{
		{TradeID: "1", Symbol: "BTC", Qty: -0.002},
		{TradeID: "2", Symbol: "ETH", Qty: -0.058},
		{TradeID: "3", Symbol: "BTC", Qty: 0.001},
		{TradeID: "4", Symbol: "ETH", Qty: 0.014},
	}
	expected := map[string]float64{"BTC": -0.001, "ETH": -0.044}
	got := Loss211C1(trades)
	if len(got) != len(expected) {
		t.Fatalf("expected %v, got %v", expected, got)
	}
	for k, v := range expected {
		if g, ok := got[k]; !ok || math.Abs(g-v) > 1e-9 {
			t.Errorf("symbol %s: expected %f, got %f", k, v, g)
		}
	}

	// Test duplicate ID is ignored
	dupTrades := []Trade{
		{TradeID: "1", Symbol: "BTC", Qty: -0.002},
		{TradeID: "1", Symbol: "BTC", Qty: -0.001}, // duplicate, should be ignored
		{TradeID: "3", Symbol: "BTC", Qty: 0.001},
	}
	expectedDup := map[string]float64{"BTC": -0.001}
	gotDup := Loss211C1(dupTrades)
	if len(gotDup) != len(expectedDup) {
		t.Fatalf("dup: expected %v, got %v", expectedDup, gotDup)
	}
	for k, v := range expectedDup {
		if g, ok := gotDup[k]; !ok || math.Abs(g-v) > 1e-9 {
			t.Errorf("dup symbol %s: expected %f, got %f", k, v, g)
		}
	}
}
