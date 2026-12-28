package strategy

import "testing"

func TestT900x339WilliamsRSimple(t *testing.T) {
	highs := []float64{100, 102, 104, 106, 108}
	lows := []float64{90, 91, 92, 93, 94}
	closes := []float64{99, 101, 103, 105, 107}
	period := 3
	w := T900x339WilliamsRSimple(highs, lows, closes, period)
	if w < -10 || w > -5 {
		t.Fatalf("unexpected w%%R value: %f", w)
	}
}

func TestT900x339IsReversal(t *testing.T) {
	// Overbought to oversold reversal
	highs := []float64{100, 102, 104, 106, 108, 110}
	lows := []float64{90, 91, 92, 93, 94, 95}
	closes := []float64{99, 101, 103, 105, 107, 99}
	period := 3
	if !T900x339IsReversal(highs, lows, closes, period) {
		t.Fatalf("expected reversal not detected")
	}
}
