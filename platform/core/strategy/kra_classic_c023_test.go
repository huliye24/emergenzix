package strategy

import "testing"

func TestT900x336AroonTrend_Up(t *testing.T) {
	prices := []float64{100, 101, 102, 103, 104}
	if got := T900x336AroonTrend(prices, 5); got != "up" {
		t.Fatalf("expected up, got %s", got)
	}
}

func TestT900x336AroonTrend_Down(t *testing.T) {
	prices := []float64{104, 103, 102, 101, 100}
	if got := T900x336AroonTrend(prices, 5); got != "down" {
		t.Fatalf("expected down, got %s", got)
	}
}

func TestT900x336AroonTrend_Sideways(t *testing.T) {
	// same distance for high and low
	prices := []float64{100, 101, 100, 101, 100}
	if got := T900x336AroonTrend(prices, 5); got != "sideways" {
		t.Fatalf("expected sideways, got %s", got)
	}
}

func TestT900x336AroonTrend_WindowBoundary(t *testing.T) {
	// when window is larger than data, should use all
	prices := []float64{100, 95, 90, 95, 100}
	if got := T900x336AroonTrend(prices, 10); got != "up" {
		t.Fatalf("expected up due to recent high at last bar, got %s", got)
	}
}
