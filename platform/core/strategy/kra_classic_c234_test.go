package strategy

import "testing"

func TestFixedStopLoss_Long(t *testing.T) {
	f := FixedStopLoss{Threshold: 140, Side: "long"}
	if !f.Apply(139) {
		t.Fatalf("price 139 should trigger stop, got false")
	}
	if f.Apply(141) {
		t.Fatalf("price 141 should not trigger stop")
	}
}

func TestFixedStopLoss_Short(t *testing.T) {
	f := FixedStopLoss{Threshold: 150, Side: "short"}
	if !f.Apply(151) {
		t.Fatalf("price 151 should trigger short stop, got false")
	}
	if f.Apply(149) {
		t.Fatalf("price 149 should not trigger short stop")
	}
}

func TestVolatilityStopLoss_Long(t *testing.T) {
	// Historical data: mean 100, std ≈ 1.58
	hist := []float64{98, 102, 99, 101, 100}
	v := VolatilityStopLoss{EntryPrice: 105, Factor: 2, Historical: hist}
	if !v.Apply(101) { // stop ~101.84
		t.Fatalf("price 101 should trigger volatility long stop, got false")
	}
	if v.Apply(103) {
		t.Fatalf("price 103 should not trigger volatility long stop")
	}
}

func TestVolatilityStopLoss_Short(t *testing.T) {
	hist := []float64{98, 102, 99, 101, 100}
	v := VolatilityStopLoss{EntryPrice: -105, Factor: 2, Historical: hist}
	if !v.Apply(-101) { // stop ~ -101.84 (short stop is above entry)
		t.Fatalf("price -101 should trigger volatility short stop, got false")
	}
	if v.Apply(-103) {
		t.Fatalf("price -103 should not trigger volatility short stop")
	}
}
