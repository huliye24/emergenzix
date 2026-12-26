package historical

import (
	"math"
	"testing"
)

func TestLookbackWindowOK(t *testing.T) {
	wnd := NewLookbackWindow(5)
	obs := []int64{1000, 1001, 1002, 1003, 1004}
	if err := wnd.IsReady(obs); err != nil {
		t.Fatalf("expected ready, got error: %v", err)
	}
}

func TestLookbackWindowWarmup(t *testing.T) {
	wnd := NewLookbackWindow(5)
	obs := []int64{1000, 1001, 1002, 1003}
	if err := wnd.IsReady(obs); err == nil {
		t.Fatalf("expected warmup error, got nil")
	}
}

func TestLookbackWindowGap(t *testing.T) {
	wnd := NewLookbackWindow(5)
	obs := []int64{1000, 1001, 1003, 1004, 1005}
	if err := wnd.IsReady(obs); err == nil {
		t.Fatalf("expected gap error, got nil")
	}
}

func TestLookbackWindowDuplicate(t *testing.T) {
	wnd := NewLookbackWindow(5)
	obs := []int64{1000, 1001, 1002, 1002, 1004}
	if err := wnd.IsReady(obs); err == nil {
		t.Fatalf("expected duplicate error, got nil")
	}
}

func TestLookbackWindowOutOfOrder(t *testing.T) {
	wnd := NewLookbackWindow(5)
	obs := []int64{1000, 1002, 1001, 1003, 1004}
	if err := wnd.IsReady(obs); err == nil {
		t.Fatalf("expected out‑of‑order error, got nil")
	}
}

func TestLookbackWindowOverflow(t *testing.T) {
	wnd := NewLookbackWindow(5)
	obs := []int64{math.MaxInt64 - 2, math.MaxInt64 - 1, math.MaxInt64, math.MaxInt64}
	if err := wnd.IsReady(obs); err == nil {
		t.Fatalf("expected overflow error, got nil")
	}
}
