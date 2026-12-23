package historical

import "testing"

func TestLoss213C6_Normal(t *testing.T) {
	l, err := NewLoss213C6(49369.10, 49447.10, 0.002, 1, false)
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

func TestLoss213C6_PostFork(t *testing.T) {
	l, err := NewLoss213C6(49369.10, 49447.10, 0.002, 1, true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := l.Loss(); got != 0 {
		t.Fatalf("expected zero loss after fork, got %f", got)
	}
	if detail := l.LossDetail(); detail != "post‑fork zero loss" {
		t.Fatalf("expected post‑fork zero loss detail, got %s", detail)
	}
}

func TestLoss213C6_AbsAfterFork(t *testing.T) {
	l, _ := NewLoss213C6(49369.10, 49447.10, 0.002, 1, true)
	if got := l.AbsLoss(); got != 0 {
		t.Fatalf("expected abs loss 0 after fork, got %f", got)
	}
}

func TestLoss213C6_InvalidSide(t *testing.T) {
	if _, err := NewLoss213C6(0, 0, 0.001, 0, false); err == nil {
		t.Fatalf("expected error for invalid side, got nil")
	}
}

func TestLoss213C6_InvalidQty(t *testing.T) {
	if _, err := NewLoss213C6(0, 0, 0, 1, false); err == nil {
		t.Fatalf("expected error for zero qty, got nil")
	}
}
