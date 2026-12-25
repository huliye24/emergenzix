package historical

import (
    "math"
    "testing"
)

func TestCorrelationLagsPerfect(t *testing.T) {
    x := []float64{1, 2, 3, 4, 5}
    // y is x shifted by +2, perfectly correlated
    y := []float64{3, 4, 5, 6, 7}
    maxLag := 2
    res, err := CorrelationLags(x, y, maxLag)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(res) != 5 {
        t.Fatalf("expected 5 results, got %d", len(res))
    }
    for _, rc := range res {
        if !math.IsNaN(rc.Corr) && rc.Corr != 1 {
            t.Fatalf("lag %d expected corr 1, got %f", rc.Lag, rc.Corr)
        }
    }
}

func TestCorrelationLagsZero(t *testing.T) {
    x := []float64{10, 20, 30, 40}
    y := []float64{10, 20, 30, 40}
    res, err := CorrelationLags(x, y, 0)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(res) != 1 || res[0].Lag != 0 || res[0].Corr != 1 {
        t.Fatalf("expected corr 1 at lag0, got %+v", res)
    }
}

func TestCorrelationLagsNegative(t *testing.T) {
    x := []float64{1, 2, 3, 4}
    y := []float64{4, 3, 2, 1}
    res, err := CorrelationLags(x, y, 0)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(res) != 1 {
        t.Fatalf("expected 1 result, got %d", len(res))
    }
    if res[0].Corr != -1 {
        t.Fatalf("expected corr -1, got %f", res[0].Corr)
    }
}

func TestCorrelationConstantArray(t *testing.T) {
    x := []float64{5, 5, 5, 5}
    y := []float64{1, 2, 3, 4}
    res, err := CorrelationLags(x, y, 0)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(res) != 1 {
        t.Fatalf("expected 1 result, got %d", len(res))
    }
    if !math.IsNaN(res[0].Corr) {
        t.Fatalf("expected NaN due to zero variance, got %f", res[0].Corr)
    }
}

func TestCorrelationShortOverlap(t *testing.T) {
    x := []float64{1, 2, 3}
    y := []float64{4, 5, 6}
    res, err := CorrelationLags(x, y, 2)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    // Result length should be 5 (-2 to 2)
    if len(res) != 5 {
        t.Fatalf("expected 5 results, got %d", len(res))
    }
    // Lag 2 and -2 should produce NaN due to overlap length 1
    if !math.IsNaN(res[0].Corr) || !math.IsNaN(res[4].Corr) {
        t.Fatalf("expected NaN for +/-2 lags, got %+v", res)
    }
}

func TestCorrelationNaNInput(t *testing.T) {
    x := []float64{1, math.NaN(), 3}
    y := []float64{4, 5, 6}
    res, err := CorrelationLags(x, y, 0)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(res) != 1 {
        t.Fatalf("expected 1 result, got %d", len(res))
    }
    if !math.IsNaN(res[0].Corr) {
        t.Fatalf("expected NaN due to input NaN, got %f", res[0].Corr)
    }
}

func TestCorrelationLengthMismatch(t *testing.T) {
    x := []float64{1, 2, 3}
    y := []float64{4, 5}
    _, err := CorrelationLags(x, y, 0)
    if err == nil {
        t.Fatalf("expected error on length mismatch, got nil")
    }
}
