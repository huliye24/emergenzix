package historical

import (
    "math"
    "testing"
)

func TestPerfectPredictionsZeroBrier(t *testing.T) {
    probs := []float64{0.0, 0.0, 1.0, 1.0}
    outs := []int{0, 0, 1, 1}
    res, err := ComputeBrierReliability(probs, outs)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if math.Abs(res.Brier-0.0) > 1e-12 {
        t.Fatalf("expected Brier 0, got %v", res.Brier)
    }
    if math.Abs(res.ECE-0.0) > 1e-12 {
        t.Fatalf("expected ECE 0, got %v", res.ECE)
    }
}

func TestReversedPredictionsMaxBrier(t *testing.T) {
    probs := []float64{0.0, 0.0, 1.0, 1.0}
    outs := []int{1, 1, 0, 0}
    res, err := ComputeBrierReliability(probs, outs)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if math.Abs(res.Brier-1.0) > 1e-12 {
        t.Fatalf("expected Brier 1, got %v", res.Brier)
    }
}

func TestConstantPrediction(t *testing.T) {
    probs := make([]float64, 10)
    for i := range probs {
        probs[i] = 0.7
    }
    outs := []int{0, 0, 0, 0, 0, 1, 1, 1, 1, 1}
    res, err := ComputeBrierReliability(probs, outs)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    // Brier = (p^2)*5 + ((1-p)^2)*5 divided by 10
    expectedBrier := (0.7*0.7*5 + (0.3*0.3)*5) / 10
    if math.Abs(res.Brier-expectedBrier) > 1e-12 {
        t.Fatalf("expected Brier %v, got %v", expectedBrier, res.Brier)
    }
}

func TestEmptyBins(t *testing.T) {
    probs := []float64{0.0, 1.0}
    outs := []int{0, 1}
    res, err := ComputeBrierReliability(probs, outs)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    nonEmpty := 0
    for _, b := range res.Bins {
        if b.Count > 0 {
            nonEmpty++
        }
    }
    if nonEmpty != 2 {
        t.Fatalf("expected 2 non-empty bins, got %d", nonEmpty)
    }
}

func TestInvalidInputs(t *testing.T) {
    probs := []float64{math.NaN(), 0.5}
    outs := []int{0, 1}
    if _, err := ComputeBrierReliability(probs, outs); err == nil {
        t.Fatalf("expected error for NaN probability")
    }
    probs = []float64{0.5}
    outs = []int{2}
    if _, err := ComputeBrierReliability(probs, outs); err == nil {
        t.Fatalf("expected error for invalid outcome")
    }
}

func TestPermutationEquivalence(t *testing.T) {
    probs := []float64{0.1, 0.2, 0.3, 0.4}
    outs := []int{0, 1, 0, 1}
    res1, err := ComputeBrierReliability(probs, outs)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    probs2 := []float64{0.4, 0.3, 0.2, 0.1}
    outs2 := []int{1, 0, 1, 0}
    res2, err := ComputeBrierReliability(probs2, outs2)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if math.Abs(res1.Brier-res2.Brier) > 1e-12 {
        t.Fatalf("Brier differs for permuted input: %v vs %v", res1.Brier, res2.Brier)
    }
}

func TestCallerBinCount(t *testing.T) {
    res, err := ComputeBrierReliability([]float64{0.25, 0.75, 1.0}, []int{0, 1, 1}, 2)
    if err != nil {
        t.Fatal(err)
    }
    if len(res.Bins) != 2 || res.Bins[0].Count != 1 || res.Bins[1].Count != 2 {
        t.Fatalf("unexpected bins for caller count: %+v", res.Bins)
    }
    for _, n := range []int{0, 101} {
        if _, err := ComputeBrierReliability([]float64{0.5}, []int{1}, n); err == nil {
            t.Fatalf("invalid bin count %d accepted", n)
        }
    }
}

func TestNoMutation(t *testing.T) {
    probs := []float64{0.2, 0.8}
    outs := []int{0, 1}
    res, err := ComputeBrierReliability(probs, outs)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    probs[0] = 0.9
    outs[0] = 1
    if math.Abs(res.Brier-0.04) > 1e-12 {
        t.Fatalf("modifying inputs changed result")
    }
}
