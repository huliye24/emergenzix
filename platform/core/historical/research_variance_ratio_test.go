package historical

import (
    "math"
    "testing"
)

func approxEqual(a, b, tol float64) bool {
    return math.Abs(a-b) <= tol
}

func TestOverlapVarianceRatio_ZeroVariance(t *testing.T) {
    values := []float64{1, 1, 1, 1}
    if _, err := OverlapVarianceRatio(values, 2); err == nil {
        t.Fatalf("expected error for zero variance, got nil")
    }
}

func TestOverlapVarianceRatio_Linear(t *testing.T) {
    values := []float64{0, 1, 2, 3}
    if _, err := OverlapVarianceRatio(values, 2); err == nil {
        t.Fatalf("expected error for zero variance on linear series, got nil")
    }
}

func TestOverlapVarianceRatio_Alternating(t *testing.T) {
    values := []float64{0, 1, 0, 1, 0}
    ratio, err := OverlapVarianceRatio(values, 2)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !approxEqual(ratio, 0, 1e-12) {
        t.Fatalf("expected ratio 0, got %f", ratio)
    }
}

func TestOverlapVarianceRatio_Example(t *testing.T) {
    values := []float64{0, 1, 3, 6}
    ratio, err := OverlapVarianceRatio(values, 2)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !approxEqual(ratio, 1, 1e-12) {
        t.Fatalf("expected ratio 1, got %f", ratio)
    }
}

func TestOverlapVarianceRatio_InvalidQ(t *testing.T) {
    values := []float64{0, 1, 2, 3}
    if _, err := OverlapVarianceRatio(values, 1); err == nil {
        t.Fatalf("expected error for q<2, got nil")
    }
    if _, err := OverlapVarianceRatio(values, 4); err == nil {
        t.Fatalf("expected error for q>=n, got nil")
    }
}

func TestOverlapVarianceRatio_InputImmutable(t *testing.T) {
    original := []float64{0, 1, 3, 6}
    copySlice := append([]float64(nil), original...)
    if _, err := OverlapVarianceRatio(copySlice, 2); err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    for i, v := range original {
        if v != copySlice[i] {
            t.Fatalf("input mutated at index %d", i)
        }
    }
}

func TestOverlapVarianceRatioHandCalculation(t *testing.T) {
    values := []float64{0, 1, 3, 6, 10}
    got, err := OverlapVarianceRatio(values, 2)
    if err != nil {
        t.Fatal(err)
    }
    const want = 1.2
    if !approxEqual(got, want, 1e-12) {
        t.Fatalf("hand variance ratio: got %v want %v", got, want)
    }
}

func TestOverlapVarianceRatioWorkLimit(t *testing.T) {
    values := make([]float64, 100001)
    if _, err := OverlapVarianceRatio(values, 100); err == nil {
        t.Fatal("excessive n*q work was accepted")
    }
}

func TestOverlapVarianceRatio_Deterministic(t *testing.T) {
    values := []float64{0, 1, 3, 6}
    r1, err1 := OverlapVarianceRatio(values, 2)
    r2, err2 := OverlapVarianceRatio(values, 2)
    if err1 != nil || err2 != nil {
        t.Fatalf("unexpected error: %v %v", err1, err2)
    }
    if !approxEqual(r1, r2, 1e-12) {
        t.Fatalf("deterministic test failed: %f vs %f", r1, r2)
    }
}
