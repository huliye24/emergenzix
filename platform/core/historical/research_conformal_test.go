package historical

import (
	"math"
	"testing"
	"time"
)

func timesFromNow(n int) []time.Time {
	now := time.Now()
	res := make([]time.Time, n)
	for i := 0; i < n; i++ {
		res[i] = now.Add(time.Duration(i) * time.Minute)
	}
	return res
}

func TestSplitConformalQuantileBasics(t *testing.T) {
	residuals := []float64{5, 1, 3, 2}
	times := timesFromNow(len(residuals))
	cutoff := times[len(times)-1]
	alpha := 0.5
	q, err := SplitConformalQuantile(residuals, times, cutoff, alpha)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := 3.0
	if q != expected {
		t.Fatalf("expected %v, got %v", expected, q)
	}
}

func TestSplitConformalQuantileTies(t *testing.T) {
	residuals := []float64{1, 1, 1, 1}
	times := timesFromNow(len(residuals))
	cutoff := times[len(times)-1]
	alpha := 0.25
	q, err := SplitConformalQuantile(residuals, times, cutoff, alpha)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if q != 1.0 {
		t.Fatalf("expected 1.0, got %v", q)
	}
}

func TestSplitConformalQuantilePermutationInvariant(t *testing.T) {
	residuals := []float64{5, 1, 3, 2}
	times := timesFromNow(len(residuals))
	cutoff := times[len(times)-1]
	alpha := 0.5
	q1, err := SplitConformalQuantile(residuals, times, cutoff, alpha)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// shuffle residuals
	shuffleFloat64s(residuals)
	q2, err := SplitConformalQuantile(residuals, times, cutoff, alpha)
	if err != nil {
		t.Fatalf("unexpected error after shuffle: %v", err)
	}
	if q1 != q2 {
		t.Fatalf("result changed after permutation: %v vs %v", q1, q2)
	}
}

func TestSplitConformalQuantileInsufficientData(t *testing.T) {
	residuals := []float64{5, 1, 3, 2}
	times := timesFromNow(len(residuals))
	cutoff := times[len(times)-1]
	alpha := 0.01 // very low alpha makes k huge
	_, err := SplitConformalQuantile(residuals, times, cutoff, alpha)
	if err == nil {
		t.Fatalf("expected error for insufficient data, got nil")
	}
}

func TestSplitConformalQuantileInvalidAlpha(t *testing.T) {
	residuals := []float64{5, 1, 3, 2}
	times := timesFromNow(len(residuals))
	cutoff := times[len(times)-1]
	_, err := SplitConformalQuantile(residuals, times, cutoff, 0.0)
	if err == nil {
		t.Fatalf("expected error for alpha=0, got nil")
	}
	_, err = SplitConformalQuantile(residuals, times, cutoff, 1.0)
	if err == nil {
		t.Fatalf("expected error for alpha=1, got nil")
	}
}

func TestSplitConformalQuantileRejectsNaNAndInfAlpha(t *testing.T) {
	residuals := []float64{1, 2, 3, 4}
	times := timesFromNow(len(residuals))
	cutoff := times[len(times)-1]
	for _, alpha := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := SplitConformalQuantile(residuals, times, cutoff, alpha); err == nil {
			t.Fatalf("invalid alpha %v was accepted", alpha)
		}
	}
}

func TestSplitConformalQuantileNegativeResidual(t *testing.T) {
	residuals := []float64{-1, 2, 3}
	times := timesFromNow(len(residuals))
	cutoff := times[len(times)-1]
	_, err := SplitConformalQuantile(residuals, times, cutoff, 0.5)
	if err == nil {
		t.Fatalf("expected error for negative residual, got nil")
	}
}

func TestSplitConformalQuantileInvalidResidualValue(t *testing.T) {
	residuals := []float64{math.NaN(), 2, 3}
	times := timesFromNow(len(residuals))
	cutoff := times[len(times)-1]
	_, err := SplitConformalQuantile(residuals, times, cutoff, 0.5)
	if err == nil {
		t.Fatalf("expected error for NaN residual, got nil")
	}
}

func TestSplitConformalQuantileTimeViolation(t *testing.T) {
	residuals := []float64{5, 1, 3}
	times := timesFromNow(len(residuals))
	// set one time after cutoff
	cutoff := times[len(times)-2]
	_, err := SplitConformalQuantile(residuals, times, cutoff, 0.5)
	if err == nil {
		t.Fatalf("expected error for time violation, got nil")
	}
}

func TestSplitConformalQuantileEmpty(t *testing.T) {
	residuals := []float64{}
	times := timesFromNow(0)
	cutoff := time.Now()
	_, err := SplitConformalQuantile(residuals, times, cutoff, 0.5)
	if err == nil {
		t.Fatalf("expected error for empty residuals, got nil")
	}
}

