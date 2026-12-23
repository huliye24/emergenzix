package historical

import (
	"math"
	"testing"
)

// helper for approximate float comparison
func floatEq(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestLoss213C4_BTC(t *testing.T) {
	l, err := NewLoss213C4(49369.10, 49447.10, 0.002, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := 0.156
	if got := l.Loss(); !floatEq(got, expected, 1e-6) {
		t.Fatalf("expected loss %f, got %f", expected, got)
	}
	if detail := l.LossDetail(); detail != "slippage loss" {
		t.Fatalf("expected slippage loss detail, got %s", detail)
	}
}

func TestLoss213C4_ETH(t *testing.T) {
	l, err := NewLoss213C4(49369.10, 49447.10, 0.002, -1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := -0.156
	if got := l.Loss(); !floatEq(got, expected, 1e-6) {
		t.Fatalf("expected loss %f, got %f", expected, got)
	}
	if detail := l.LossDetail(); detail != "slippage gain" {
		t.Fatalf("expected slippage gain detail, got %s", detail)
	}
}

func TestLoss213C4_Abs(t *testing.T) {
	l, _ := NewLoss213C4(49369.10, 49447.10, 0.002, 1)
	if got := l.AbsLoss(); !floatEq(got, 0.156, 1e-6) {
		t.Fatalf("expected abs loss 0.156, got %f", got)
	}
}

func TestLoss213C4_InvalidSide(t *testing.T) {
	if _, err := NewLoss213C4(0, 0, 0.001, 0); err == nil {
		t.Fatalf("expected error for invalid side, got nil")
	}
}

func TestLoss213C4_InvalidQty(t *testing.T) {
	if _, err := NewLoss213C4(0, 0, 0, 1); err == nil {
		t.Fatalf("expected error for zero qty, got nil")
	}
}
