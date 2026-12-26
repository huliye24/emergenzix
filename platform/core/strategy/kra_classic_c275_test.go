package strategy

import "testing"

func TestC275SignalBull(t *testing.T) {
	// monotonically increasing series
	price := make([]float64, 30)
	for i := 0; i < 30; i++ {
		price[i] = float64(i)
	}
	if got := KraClassicC275Signal(price); got != 1 {
		t.Fatalf("expected signal 1 for bullish, got %d", got)
	}
}

func TestC275SignalBear(t *testing.T) {
	// monotonically decreasing series
	price := make([]float64, 30)
	for i := 0; i < 30; i++ {
		price[i] = float64(30 - i)
	}
	if got := KraClassicC275Signal(price); got != -1 {
		t.Fatalf("expected signal -1 for bearish, got %d", got)
	}
}

func TestC275SignalSideways(t *testing.T) {
	// flat series: neutral
	price := make([]float64, 30)
	for i := 0; i < 30; i++ {
		price[i] = 10.0
	}
	if got := KraClassicC275Signal(price); got != 0 {
		t.Fatalf("expected signal 0 for sideways, got %d", got)
	}
}

func TestC275SignalInsufficientData(t *testing.T) {
	price := []float64{10, 10}
	if got := KraClassicC275Signal(price); got != 0 {
		t.Fatalf("expected 0 for insufficient data, got %d", got)
	}
}
