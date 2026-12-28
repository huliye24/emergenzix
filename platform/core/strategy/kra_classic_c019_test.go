package strategy

import (
	"math"
	"testing"
)

func TestT900x331ComputeVWAPExactTarget(t *testing.T) {
	trades := []T900x331Trade{{Price: 10, Volume: 100}, {Price: 12, Volume: 200}}
	vwap, err := T900x331ComputeVWAP(trades, 150)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := 10.666666666666668 // (10*100 + 12*50)/150
	if math.Abs(vwap-expected) > 1e-9 {
		t.Fatalf("expected %v, got %v", expected, vwap)
	}
}

func TestT900x331ComputeVWAPTargetGreaterThanTrades(t *testing.T) {
	trades := []T900x331Trade{{Price: 10, Volume: 100}, {Price: 12, Volume: 200}}
	vwap, err := T900x331ComputeVWAP(trades, 400) // target > total volume 300
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := (10*100 + 12*200) / 300.0
	if math.Abs(vwap-expected) > 1e-9 {
		t.Fatalf("expected %v, got %v", expected, vwap)
	}
}

func TestT900x331ComputeVWAPZeroVolume(t *testing.T) {
	trades := []T900x331Trade{{Price: 10, Volume: 0}, {Price: 12, Volume: 0}}
	vwap, err := T900x331ComputeVWAP(trades, 50)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vwap != 0 {
		t.Fatalf("expected 0, got %v", vwap)
	}
}

func TestT900x331ComputeVWAPNegativeTarget(t *testing.T) {
	trades := []T900x331Trade{{Price: 10, Volume: 100}}
	_, err := T900x331ComputeVWAP(trades, -10)
	if err == nil {
		t.Fatalf("expected error for negative target")
	}
}
