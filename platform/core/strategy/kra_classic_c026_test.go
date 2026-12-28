package strategy

import (
	"math"
	"testing"
)

func T900x340almostEqual(a, b, eps float64) bool {
	return math.Abs(a-b) < eps
}

func TestT900x340ChaikinMoneyFlow_ComputedValues(t *testing.T) {
	candles := []T900x340Candlestick{
		{High: 10, Low: 5, Close: 8, Volume: 100},
		{High: 12, Low: 6, Close: 11, Volume: 200},
		{High: 13, Low: 7, Close: 12, Volume: 150},
		{High: 14, Low: 8, Close: 13, Volume: 120},
	}
	cmf, err := T900x340ChaikinMoneyFlow(candles, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cmf) != 2 {
		t.Fatalf("expected 2 CMF values, got %d", len(cmf))
	}
	if !T900x340almostEqual(cmf[0], 1500.0/450.0, 1e-6) {
		t.Fatalf("first CMF mismatch: got %v, want %v", cmf[0], 1500.0/450.0)
	}
	if !T900x340almostEqual(cmf[1], 1880.0/470.0, 1e-6) {
		t.Fatalf("second CMF mismatch: got %v, want %v", cmf[1], 1880.0/470.0)
	}
}

func TestT900x340ChaikinMoneyFlow_EdgeCases(t *testing.T) {
	// Period zero error
	_, err := T900x340ChaikinMoneyFlow([]T900x340Candlestick{}, 0)
	if err == nil {
		t.Fatalf("expected error for period 0, got nil")
	}
	// Period greater than length returns empty slice
	candles := []T900x340Candlestick{{High: 10, Low: 5, Close: 8, Volume: 100}}
	res, err := T900x340ChaikinMoneyFlow(candles, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("expected empty slice, got %d items", len(res))
	}
	// Zero volume handling
	zeroVol := []T900x340Candlestick{{High: 10, Low: 5, Close: 8, Volume: 0}}
	res, err = T900x340ChaikinMoneyFlow(zeroVol, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 1 || res[0] != 0 {
		t.Fatalf("expected CMF 0 for zero volume, got %v", res)
	}
}
