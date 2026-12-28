package strategy

import (
	"math"
	"testing"
)

func TestT900x350KRAClassicC040_RealizedVol(t *testing.T) {
	c := T900x350KRAClassicC040{ImpliedVol: 0.0}
	prices := []float64{10, 11, 9, 12}
	real, err := c.RealizedVol(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// compute expected manually
	returns := []float64{math.Log(11 / 10), math.Log(9 / 11), math.Log(12 / 9)}
	mean := 0.0
	for _, r := range returns {
		mean += r
	}
	mean /= float64(len(returns))
	varSum := 0.0
	for _, r := range returns {
		varSum += (r - mean) * (r - mean)
	}
	expected := math.Sqrt(varSum / float64(len(returns)))
	if math.Abs(real-expected) > 1e-9 {
		t.Fatalf("realized vol mismatch: got %v, expected %v", real, expected)
	}
}

func TestT900x350KRAClassicC040_Premium(t *testing.T) {
	implied := 0.08
	c := T900x350KRAClassicC040{ImpliedVol: implied}
	prices := []float64{100, 102, 101, 103, 104}
	premium, err := c.Premium(prices)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// calculate realized vol for verification
	real, _ := c.RealizedVol(prices)
	expected := real - implied
	if math.Abs(premium-expected) > 1e-9 {
		t.Fatalf("premium mismatch: got %v, expected %v", premium, expected)
	}
}

func TestT900x350KRAClassicC040_RealizedVolErrors(t *testing.T) {
	c := T900x350KRAClassicC040{ImpliedVol: 0.0}
	_, err := c.RealizedVol([]float64{100})
	if err == nil {
		t.Fatalf("expected error for single price")
	}
	_, err = c.RealizedVol([]float64{100, -101})
	if err == nil {
		t.Fatalf("expected error for non‑positive price")
	}
}
