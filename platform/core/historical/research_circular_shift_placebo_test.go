package historical

import (
    "math"
    "testing"
)

func TestComputePlaceboSimple(t *testing.T) {
    x := []float64{1, 2, 3, 4}
    y := []float64{4, 1, 2, 3}
    shifts := []int{1}
    res, err := ComputePlacebo(x, y, shifts)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(res.Shifts) != 1 || res.Shifts[0] != 1 {
        t.Errorf("unexpected shifts: %v", res.Shifts)
    }
    if math.Abs(res.Observed-(-0.2)) > 1e-9 {
        t.Errorf("observed correlation expected -0.2 got %v", res.Observed)
    }
    if math.Abs(res.Placebo[0]-1) > 1e-9 {
        t.Errorf("placebo correlation expected 1 got %v", res.Placebo[0])
    }
    if res.Min != 1 || res.Max != 1 {
        t.Errorf("min max expected 1 got %v %v", res.Min, res.Max)
    }
    if res.Fraction != 1 {
        t.Errorf("fraction expected 1 got %v", res.Fraction)
    }
}

func TestComputePlaceboConstant(t *testing.T) {
    x := []float64{3, 3, 3, 3}
    y := []float64{1, 2, 3, 4}
    shifts := []int{1, 2}
    res, err := ComputePlacebo(x, y, shifts)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !math.IsNaN(res.Observed) {
        t.Errorf("expected observed NaN got %v", res.Observed)
    }
    for _, c := range res.Placebo {
        if !math.IsNaN(c) {
            t.Errorf("expected placebo correlation NaN got %v", c)
        }
    }
    if res.Fraction != 0 {
        t.Errorf("expected fraction 0 got %v", res.Fraction)
    }
}

func TestComputePlaceboWorkLimit(t *testing.T) {
    n := 5000
    x := make([]float64, n)
    y := make([]float64, n)
    shifts := make([]int, n-1)
    for i := range shifts {
        shifts[i] = i + 1
    }
    if _, err := ComputePlacebo(x, y, shifts); err == nil {
        t.Fatal("excessive placebo work was accepted")
    }
}

func TestComputePlaceboInvalidShifts(t *testing.T) {
    x := []float64{1, 2, 3}
    y := []float64{1, 2, 3}
    _, err := ComputePlacebo(x, y, []int{1, 1})
    if err == nil {
        t.Fatalf("expected error for duplicate shifts")
    }
    _, err = ComputePlacebo(x, y, []int{0})
    if err == nil {
        t.Fatalf("expected error for out of bounds shift")
    }
}

func TestComputePlaceboWrapIndices(t *testing.T) {
    x := []float64{1, 2, 3}
    y := []float64{2, 3, 1}
    shifts := []int{2}
    res, err := ComputePlacebo(x, y, shifts)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(res.Placebo) != 1 {
        t.Fatalf("expected 1 placebo correlation")
    }
    if math.Abs(res.Placebo[0]-1) > 1e-9 {
        t.Errorf("expected placebo correlation 1 got %v", res.Placebo[0])
    }
}

func TestComputePlaceboNoMutation(t *testing.T) {
    x := []float64{1, 2, 3, 4}
    y := []float64{4, 1, 2, 3}
    shifts := []int{1}
    xCopy := append([]float64(nil), x...)
    yCopy := append([]float64(nil), y...)
    _, err := ComputePlacebo(x, y, shifts)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    for i := range x {
        if x[i] != xCopy[i] {
            t.Errorf("x mutated at index %d: %v vs %v", i, x[i], xCopy[i])
        }
    }
    for i := range y {
        if y[i] != yCopy[i] {
            t.Errorf("y mutated at index %d: %v vs %v", i, y[i], yCopy[i])
        }
    }
}

func TestComputePlaceboInfiniteValues(t *testing.T) {
    if _, err := ComputePlacebo([]float64{math.Inf(1), 1, 2}, []float64{1, 2, 3}, []int{1}); err == nil {
        t.Fatal("infinite input was accepted")
    }
    if _, err := ComputePlacebo([]float64{math.NaN(), 1, 2}, []float64{1, 2, 3}, []int{1}); err == nil {
        t.Fatal("NaN input was accepted")
    }
}
