package strategy

import (
	"testing"
	"time"
)

func TestKRAC069NewPriceAnomalyDetector_Valid(t *testing.T) {
	da, err := KRAC069NewPriceAnomalyDetector(1.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if da.Factor != 1.5 {
		t.Fatalf("expected factor 1.5, got %v", da.Factor)
	}
}

func TestKRAC069NewPriceAnomalyDetector_Invalid(t *testing.T) {
	if _, err := KRAC069NewPriceAnomalyDetector(0); err == nil {
		t.Fatal("expected error for factor 0")
	}
	if _, err := KRAC069NewPriceAnomalyDetector(-1); err == nil {
		t.Fatal("expected error for negative factor")
	}
}

func TestKRAC069IsSpike_Upward(t *testing.T) {
	da, _ := KRAC069NewPriceAnomalyDetector(1.3)
	if !da.IsSpike(100, 150) {
		t.Fatalf("expected spike for 100 -> 150 with factor 1.3")
	}
	// Should not spike at edge of threshold
	if da.IsSpike(100, 130) {
		t.Fatalf("expected no spike for 100 -> 130 exactly factor 1.3")
	}
}

func TestKRAC069IsSpike_Downward(t *testing.T) {
	da, _ := KRAC069NewPriceAnomalyDetector(1.3)
	if !da.IsSpike(100, 70) {
		t.Fatalf("expected spike for 100 -> 70 with factor 1.3")
	}
	if da.IsSpike(100, 77) {
		t.Fatalf("expected no spike for 100 -> 77 barely above lower bound")
	}
}

func TestKRAC069IsSpike_NoSpike(t *testing.T) {
	da, _ := KRAC069NewPriceAnomalyDetector(1.3)
	if da.IsSpike(100, 120) {
		t.Fatalf("expected no spike for 100 -> 120 with factor 1.3")
	}
}

func TestKRAC069IsDelayed_True(t *testing.T) {
	t1 := time.Unix(0, 0)
	t2 := t1.Add(5 * time.Hour)
	if !KRAC069IsDelayed(t1, t2, 4*time.Hour) {
		t.Fatalf("expected delayed flag for 5h interval with 4h threshold")
	}
}

func TestKRAC069IsDelayed_False(t *testing.T) {
	t1 := time.Unix(0, 0)
	t2 := t1.Add(3 * time.Hour)
	if KRAC069IsDelayed(t1, t2, 4*time.Hour) {
		t.Fatalf("expected no delayed flag for 3h interval with 4h threshold")
	}
}

func TestKRAC069Mark(t *testing.T) {
	da, _ := KRAC069NewPriceAnomalyDetector(1.5)
	t1 := time.Unix(0, 0)
	t2 := t1.Add(6 * time.Hour)
	spike, delayed := da.Mark(100, 160, t1, t2, 4*time.Hour)
	if !spike {
		t.Fatalf("expected spike with 100 -> 160 factor 1.5")
	}
	if !delayed {
		t.Fatalf("expected delayed flag for 6h interval with 4h threshold")
	}
}
