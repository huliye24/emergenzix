package historical

import (
    "math"
    "testing"
)

func TestMMDIdenticalSamples(t *testing.T) {
    x := []float64{1, 2, 3}
    y := []float64{1, 2, 3}
    d, err := MMD(x, y, 1.0)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if math.Abs(d) > 1e-8 {
        t.Fatalf("expected zero distance, got %v", d)
    }
}

func TestMMDShiftedSample(t *testing.T) {
    x := []float64{1, 2, 3}
    y := []float64{4, 5, 6}
    d, err := MMD(x, y, 1.0)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if d <= 0 {
        t.Fatalf("expected positive distance, got %v", d)
    }
}

func TestMMDSymmetry(t *testing.T) {
    x := []float64{0.1, 0.5, 0.9}
    y := []float64{1.0, 1.5, 2.0}
    d1, err1 := MMD(x, y, 2.0)
    d2, err2 := MMD(y, x, 2.0)
    if err1 != nil || err2 != nil {
        t.Fatalf("unexpected error: %v, %v", err1, err2)
    }
    if math.Abs(d1-d2) > 1e-12 {
        t.Fatalf("symmetry failed: d1=%v d2=%v", d1, d2)
    }
}

func TestMDMPermutationInvariance(t *testing.T) {
    x := []float64{1, 2, 3}
    y := []float64{4, 5, 6}
    yPerm := []float64{6, 5, 4}
    d1, _ := MMD(x, y, 1.5)
    d2, _ := MMD(x, yPerm, 1.5)
    if math.Abs(d1-d2) > 1e-12 {
        t.Fatalf("permutation invariance failed: %v vs %v", d1, d2)
    }
}

func TestMMDConstantSamples(t *testing.T) {
    x := []float64{2, 2, 2}
    y := []float64{2, 2, 2}
    d, err := MMD(x, y, 0.5)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if math.Abs(d) > 1e-12 {
        t.Fatalf("expected zero for constant samples, got %v", d)
    }
}

func TestMMDOverflowGuard(t *testing.T) {
	d, err := MMD([]float64{math.MaxFloat64}, []float64{-math.MaxFloat64}, 1e200)
	if err != nil {
		t.Fatalf("finite extreme inputs should not fail: %v", err)
	}
	if math.IsNaN(d) || math.IsInf(d, 0) || d < 0 {
		t.Fatalf("MMD must return finite nonnegative distance, got %v", d)
	}
}

func TestMMDTinyBandwidthFinite(t *testing.T) {
    for _, sigma := range []float64{1e-200, 1e-300, math.SmallestNonzeroFloat64} {
        d, err := MMD([]float64{1, 2}, []float64{3, 4}, sigma)
        if err != nil {
            t.Fatalf("sigma=%g unexpected error: %v", sigma, err)
        }
        if math.IsNaN(d) || math.IsInf(d, 0) || d < 0 {
            t.Fatalf("sigma=%g MMD must be finite nonnegative, got %v", sigma, d)
        }
    }
}

func TestMMDInvalidInput(t *testing.T) {
    _, err := MMD([]float64{}, []float64{1}, 1.0)
    if err == nil {
        t.Fatal("expected error for empty sample")
    }
    _, err = MMD([]float64{math.NaN()}, []float64{1}, 1.0)
    if err == nil {
        t.Fatal("expected error for NaN in sample")
    }
    _, err = MMD([]float64{1}, []float64{2}, -1)
    if err == nil {
        t.Fatal("expected error for negative sigma")
    }
}
