package historical

import (
	"math"
	"testing"
	"time"
)

func TestME30BaselineValidation(t *testing.T) {
	_, err := ME30NewHorizonDecay(0)
	if err == nil {
		t.Fatalf("expected error on zero baseline, got nil")
	}
	_, err = ME30NewHorizonDecay(-5)
	if err == nil {
		t.Fatalf("expected error on negative baseline, got nil")
	}
}

func TestME30AddAndDecay(t *testing.T) {
	// Baseline 100. 1m horizon measurement 95.
	hd, err := ME30NewHorizonDecay(100.0)
	if err != nil {
		t.Fatalf("unexpected error creating HorizonDecay: %v", err)
	}
	if err := hd.Add(time.Minute, 95.0); err != nil {
		t.Fatalf("unexpected error adding sample: %v", err)
	}
	normDec, err := hd.Decay(time.Minute)
	if err != nil {
		t.Fatalf("unexpected error getting decay: %v", err)
	}
	// Expected decay (100-95)/100 = 0.05
	if math.Abs(normDec-0.05) > 1e-12 {
		t.Fatalf("expected decay 0.05, got %v", normDec)
	}
}

func TestME30DuplicateHorizon(t *testing.T) {
	hd, _ := ME30NewHorizonDecay(120.0)
	if err := hd.Add(time.Minute, 110); err != nil {
		t.Fatalf("unexpected error on first add: %v", err)
	}
	if err := hd.Add(time.Minute, 115); err == nil {
		t.Fatalf("expected error on duplicate horizon, got nil")
	}
}

func TestME30SummaryAggregate(t *testing.T) {
	hd, _ := ME30NewHorizonDecay(100.0)
	hd.Add(1*time.Minute, 95.0)
	hd.Add(15*time.Minute, 80.0)
	m, err := hd.Summary()
	if err != nil {
		t.Fatalf("unexpected error getting summary: %v", err)
	}
	if len(m) != 2 {
		t.Fatalf("expected 2 horizons, got %d", len(m))
	}
	if math.Abs(m[1*time.Minute]-0.05) > 1e-12 {
		t.Fatalf("1m decay mismatch: %v", m[1*time.Minute])
	}
	if math.Abs(m[15*time.Minute]-0.20) > 1e-12 {
		t.Fatalf("15m decay mismatch: %v", m[15*time.Minute])
	}
}

func TestME30UnknownHorizonError(t *testing.T) {
	hd, _ := ME30NewHorizonDecay(100.0)
	hd.Add(5*time.Minute, 90)
	_, err := hd.Decay(10 * time.Minute)
	if err == nil {
		t.Fatalf("expected error for unknown horizon, got nil")
	}
}

func TestME30NaNValue(t *testing.T) {
	hd, _ := ME30NewHorizonDecay(100.0)
	if err := hd.Add(time.Minute, math.NaN()); err == nil {
		t.Fatalf("expected error for NaN value, got nil")
	}
}
