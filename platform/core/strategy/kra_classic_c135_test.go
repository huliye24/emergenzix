package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

// helper to create a 4‑hour bar slice with specified highs and lows.
func KRAC135bars(low, high float64, n int) []domain.Bar {
	out := make([]domain.Bar, n)
	for i := range out {
		out[i] = domain.Bar{Close: (low + high) / 2, Low: low, High: high}
	}
	return out
}

func TestKRAC135DetectMiddleLineDirection(t *testing.T) {
	dailyHigh := 105.0
	dailyLow := 95.0
	dailyClose := 106.0
	daily := domain.Bar{Close: dailyClose, High: dailyHigh, Low: dailyLow}

	// Mid‑line lower than daily close -> Long
	fourH1 := KRAC135bars(90, 100, 3)
	side, ok := KRAC135DetectMiddleLineDirection(daily, fourH1)
	if !ok || side != domain.Long {
		t.Fatalf("expected Long, got %v, ok=%v", side, ok)
	}

	// Mid‑line higher than daily close -> Short
	fourH2 := KRAC135bars(110, 120, 3)
	side, ok = KRAC135DetectMiddleLineDirection(daily, fourH2)
	if !ok || side != domain.Short {
		t.Fatalf("expected Short, got %v, ok=%v", side, ok)
	}

	// Daily close exactly on mid‑line -> Flat, false
	avg := (110.0 + 120.0) / 2
	dailyMid := domain.Bar{Close: avg}
	side, ok = KRAC135DetectMiddleLineDirection(dailyMid, fourH2)
	if ok || side != domain.Flat {
		t.Fatalf("expected Flat & false, got %v, ok=%v", side, ok)
	}

	// No four‑hour bars -> Flat, false
	side, ok = KRAC135DetectMiddleLineDirection(daily, []domain.Bar{})
	if ok || side != domain.Flat {
		t.Fatalf("expected Flat & false with empty 4H, got %v, ok=%v", side, ok)
	}
}
