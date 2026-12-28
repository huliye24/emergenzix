package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

// makeBars produces a slice of Bar with specified close values.
func T900x323makeBars(closes []float64) []domain.Bar {
	bars := make([]domain.Bar, len(closes))
	for i, c := range closes {
		bars[i] = domain.Bar{Close: c}
	}
	return bars
}

func TestT900x323K011TrendUp(t *testing.T) {
	k := T900x323K011{Fast: 3, Slow: 5, Signal: 2}
	closes := []float64{10, 12, 14, 16, 18, 20, 22, 24}
	_, _, trend := k.Positions(T900x323makeBars(closes))
	if !trend {
		t.Fatalf("expected upward trend, got false")
	}
}

func TestT900x323K011TrendDown(t *testing.T) {
	k := T900x323K011{Fast: 3, Slow: 5, Signal: 2}
	closes := []float64{24, 22, 20, 18, 16, 14, 12, 10}
	_, _, trend := k.Positions(T900x323makeBars(closes))
	if trend {
		t.Fatalf("expected downward trend, got true")
	}
}

func TestT900x323K011TrendFlat(t *testing.T) {
	k := T900x323K011{Fast: 3, Slow: 5, Signal: 2}
	// Constant prices produce zero difference.
	closes := []float64{15, 15, 15, 15, 15, 15, 15, 15}
	_, _, trend := k.Positions(T900x323makeBars(closes))
	if trend {
		t.Fatalf("expected flat trend, got true")
	}
}

func TestT900x323K011InsufficientBars(t *testing.T) {
	k := T900x323K011{Fast: 5, Slow: 10, Signal: 4}
	closes := []float64{10, 12, 14} // less than max period 10
	_, _, trend := k.Positions(T900x323makeBars(closes))
	if trend {
		t.Fatalf("expected false trend for insufficient bars, got true")
	}
}
