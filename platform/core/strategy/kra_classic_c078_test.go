package strategy

import "testing"

func TestKRAC078Evaluate_AverageAboveThreshold(t *testing.T) {
	proxy := KRAC078NewAttentionProxy(0.5)
	avg, ok := proxy.Evaluate([]float64{1, 2, 3})
	if !ok {
		t.Fatalf("expected ok to be true, got false with avg %.2f", avg)
	}
	if avg != 2 {
		t.Fatalf("expected avg 2, got %.2f", avg)
	}
}

func TestKRAC078Evaluate_AverageBelowThreshold(t *testing.T) {
	proxy := KRAC078NewAttentionProxy(1.0)
	avg, ok := proxy.Evaluate([]float64{0.1, 0.2})
	if ok {
		t.Fatalf("expected ok to be false, got true with avg %.2f", avg)
	}
	if avg != 0.15 {
		t.Fatalf("expected avg 0.15, got %.2f", avg)
	}
}

func TestKRAC078Evaluate_EmptySlice(t *testing.T) {
	proxy := KRAC078NewAttentionProxy(0.1)
	avg, ok := proxy.Evaluate([]float64{})
	if ok {
		t.Fatalf("expected ok to be false for empty slice, got true with avg %.2f", avg)
	}
	if avg != 0 {
		t.Fatalf("expected avg 0 for empty slice, got %.2f", avg)
	}
}

func TestKRAC078BaselineCheck(t *testing.T) {
	proxy := KRAC078NewAttentionProxy(0.5)
	new := []float64{1, 2, 3}
	base := []float64{0.5, 0.6}
	if !proxy.BaselineCheck(new, base, 0.4) {
		t.Fatalf("expected baseline check to pass")
	}
}
