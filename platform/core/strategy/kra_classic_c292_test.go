package strategy

import "testing"

func TestKraClassicC292Trend(t *testing.T) {
	// price series trending up
	prices := []float64{100, 102, 105}
	k := NewKraClassicC292(prices, true)
	res := k.Evaluate()
	if res.NetReturn <= 0 {
		t.Fatalf("expected positive net return in trend, got %v", res.NetReturn)
	}
}

func TestKraClassicC292Oscillation(t *testing.T) {
	// price series oscillating down
	prices := []float64{100, 98, 95}
	k := NewKraClassicC292(prices, false)
	res := k.Evaluate()
	if res.NetReturn >= 0 {
		t.Fatalf("expected negative net return in oscillation, got %v", res.NetReturn)
	}
}
