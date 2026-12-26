package strategy

import "testing"

func TestAutocorrelationBenchmark(t *testing.T) {
	// Sequence of wins followed by losses: no serial dependence.
	data := []int{1, 1, 1, 1, 1, 1, 1, 1, -1, -1, -1, -1, -1, -1, -1, -1}
	r := Autocorrelation(data)
	if r < -0.1 || r > 0.1 {
		t.Fatalf("expected near 0 autocorrelation, got %v", r)
	}
	if IsSignificant(data, 4, 200, 0.05) {
		t.Fatalf("expected non‑significant autocorrelation")
	}
}

func TestAutocorrelationSignificant(t *testing.T) {
	// Alternating wins and losses: strong negative autocorrelation.
	data := []int{1, -1, 1, -1, 1, -1, 1, -1, 1, -1}
	r := Autocorrelation(data)
	if r > -0.8 {
		t.Fatalf("expected strong negative autocorrelation, got %v", r)
	}
	if !IsSignificant(data, 3, 300, 0.05) {
		t.Fatalf("expected significant autocorrelation")
	}
}
