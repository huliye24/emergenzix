package strategy

import (
	"math"
	"testing"
)

// referenceStd computes the standard deviation of data[start:end+1] using
// the same definition as KRAClassicC220 (divide by n).
func referenceStd(data []float64, start, end int) float64 {
	n := end - start + 1
	sum := 0.0
	for i := start; i <= end; i++ {
		sum += data[i]
	}
	mean := sum / float64(n)
	varSum := 0.0
	for i := start; i <= end; i++ {
		diff := data[i] - mean
		varSum += diff * diff
	}
	return math.Sqrt(varSum / float64(n))
}

func TestKRAClassicC220VolatilityImage(t *testing.T) {
	returns := []float64{0.01, -0.01, 0.02, -0.02, 0.03, -0.03, 0.04}
	windows := []int{3, 5}
	krac := &KRAClassicC220{}
	vol := krac.VolatilityImage(returns, windows)

	if len(vol) != len(windows) {
		t.Fatalf("expected %d windows, got %d", len(windows), len(vol))
	}

	for wi, w := range windows {
		if len(vol[wi]) != len(returns) {
			t.Fatalf("window %d: result length %d != data length %d", w, len(vol[wi]), len(returns))
		}
		// index 0..w-2 should be zero
		for i := 0; i < w-1 && i < len(returns); i++ {
			if vol[wi][i] != 0 {
				t.Fatalf("window %d: expected zero at index %d, got %f", w, i, vol[wi][i])
			}
		}
		// compute expected values for indices >= w-1
		for i := w - 1; i < len(returns); i++ {
			expected := referenceStd(returns, i-w+1, i)
			if math.Abs(vol[wi][i]-expected) > 1e-9 {
				t.Fatalf("window %d: mismatch at index %d: got %f, want %f", w, i, vol[wi][i], expected)
			}
		}
	}
}
