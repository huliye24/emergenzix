package strategy

import "testing"

func TestC254PersistentBreakout(t *testing.T) {
	strat := &C254Strategy{ID: "s1", Name: "breakout", Threshold: 2.0, Horizon: 3}

	// Hitting threshold all three periods
	histGood := []float64{2.1, 3.0, 4.2}
	if !strat.IsPersistentBreakout(histGood) {
		t.Fatalf("expected breakout to be true, got false")
	}

	// One period below threshold
	histBad := []float64{2.1, 1.9, 4.2}
	if strat.IsPersistentBreakout(histBad) {
		t.Fatalf("expected breakout to be false, got true")
	}

	// Not enough history
	shortHist := []float64{3.0, 4.0}
	if strat.IsPersistentBreakout(shortHist) {
		t.Fatalf("expected breakout to be false due to insufficient history")
	}
}

func TestC254IsAllowedChild(t *testing.T) {
	parent := &C254Strategy{Threshold: 1.5, Horizon: 2}
	childValid := &C254Strategy{Threshold: 1.5, Horizon: 3}
	childInvalidThreshold := &C254Strategy{Threshold: 1.6, Horizon: 3}
	childInvalidHorizon := &C254Strategy{Threshold: 1.5, Horizon: 1}

	if !IsChildAllowed(parent, childValid) {
		t.Fatalf("expected child to be allowed")
	}
	if IsChildAllowed(parent, childInvalidThreshold) {
		t.Fatalf("expected child with mismatched threshold to be rejected")
	}
	if IsChildAllowed(parent, childInvalidHorizon) {
		t.Fatalf("expected child with smaller horizon to be rejected")
	}
}
