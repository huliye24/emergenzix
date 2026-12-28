package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

func TestKRAC064PersistenceRateAllPositive(t *testing.T) {
	rates := []float64{0.1, 0.2, 0.3, 0.4}
	p, err := KRAC064PersistenceRate(rates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p != 1.0 {
		t.Fatalf("expected persistence 1.0, got %v", p)
	}
}

func TestKRAC064PersistenceRateAlternating(t *testing.T) {
	rates := []float64{0.1, -0.1, 0.1, -0.1}
	p, err := KRAC064PersistenceRate(rates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p != 0.0 {
		t.Fatalf("expected persistence 0.0, got %v", p)
	}
}

func TestKRAC064PersistenceRateWithZeros(t *testing.T) {
	rates := []float64{0.1, 0, 0.1}
	p, err := KRAC064PersistenceRate(rates)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p != 1.0 {
		t.Fatalf("expected persistence 1.0 with zeros, got %v", p)
	}
}

func TestKRAC064PersistenceRateInsufficientData(t *testing.T) {
	rates := []float64{0.1}
	if _, err := KRAC064PersistenceRate(rates); err == nil {
		t.Fatalf("expected error for insufficient data")
	}
}

func TestKRAC064IsHighPersistenceThresholds(t *testing.T) {
	rates := []float64{0.1, 0.2}
	if !KRAC064IsHighPersistence(rates, -1) {
		t.Fatalf("threshold <=0 should always be high")
	}
	if KRAC064IsHighPersistence(rates, 2) {
		t.Fatalf("threshold >=1 should always be low")
	}
}

func TestKRAC064SuggestDecisionAndPosition(t *testing.T) {
	rates := []float64{0.1, 0.2}
	dec := KRAC064SuggestDecision(rates)
	if dec.Side != domain.Long {
		t.Fatalf("expected decision side Long, got %v", dec.Side)
	}
	pos := KRAC064SuggestPosition(rates)
	if pos.Side != domain.Long {
		t.Fatalf("expected position side Long, got %v", pos.Side)
	}

	rates = []float64{0.1, -0.1}
	dec = KRAC064SuggestDecision(rates)
	if dec.Side != domain.Flat {
		t.Fatalf("expected decision side Flat, got %v", dec.Side)
	}
	pos = KRAC064SuggestPosition(rates)
	if pos.Side != domain.Short {
		t.Fatalf("expected position side Short, got %v", pos.Side)
	}
}
