package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

// helper to create a bar with given close, open, volume
func KRAC149newBar(open, close, volume float64) domain.Bar {
	return domain.Bar{
		Open:   open,
		Close:  close,
		Volume: volume,
	}
}

func TestKRAC149EvaluateFlightPattern_Rebound(t *testing.T) {
	bars := []domain.Bar{
		KRAC149newBar(100, 100, 100), // bar0
		KRAC149newBar(100, 94, 300),  // drop 6%, vol 300
		KRAC149newBar(94, 100, 100),  // rebound 6.3% in bar2
		KRAC149newBar(100, 100, 100),
	}
	found, rebound := KRAC149EvaluateFlightPattern(bars)
	if !found {
		t.Fatalf("expected pattern found, got false")
	}
	if !rebound {
		t.Fatalf("expected rebound, got false")
	}
}

func TestKRAC149EvaluateFlightPattern_NoRebound(t *testing.T) {
	bars := []domain.Bar{
		KRAC149newBar(100, 100, 100),
		KRAC149newBar(100, 94, 300),
		KRAC149newBar(94, 90, 100), // continued drop
		KRAC149newBar(90, 90, 100),
	}
	found, rebound := KRAC149EvaluateFlightPattern(bars)
	if !found {
		t.Fatalf("expected pattern found, got false")
	}
	if rebound {
		t.Fatalf("expected no rebound, got true")
	}
}

func TestKRAC149EvaluateFlightPattern_NoDrop(t *testing.T) {
	bars := []domain.Bar{
		KRAC149newBar(100, 100, 100),
		KRAC149newBar(100, 98, 300), // only 2% drop
		KRAC149newBar(98, 97, 100),
	}
	found, rebound := KRAC149EvaluateFlightPattern(bars)
	if found {
		t.Fatalf("expected pattern not found, got true")
	}
	if rebound {
		t.Fatalf("rebound should be false when pattern not found")
	}
}

func TestKRAC149EvaluateFlightPattern_LowVolume(t *testing.T) {
	bars := []domain.Bar{
		KRAC149newBar(100, 100, 200),
		KRAC149newBar(100, 94, 100), // drop 6% but volume below 2*avg
		KRAC149newBar(94, 100, 200),
	}
	found, rebound := KRAC149EvaluateFlightPattern(bars)
	if found {
		t.Fatalf("expected pattern not found due to low volume, got true")
	}
	if rebound {
		t.Fatalf("rebound should be false when pattern not found")
	}
}
