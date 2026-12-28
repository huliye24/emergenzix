package strategy

import (
    "reflect"
    "testing"
)

func TestDetectWavesFlat(t *testing.T) {
    prices := []float64{5, 5, 5}
    expected := []int{1, 1, 1}
    got := DetectWaves(prices)
    if !reflect.DeepEqual(got, expected) {
        t.Fatalf("got %v, expected %v", got, expected)
    }
}

func TestDetectWavesSingleTrends(t *testing.T) {
    prices := []float64{1, 2, 3, 4, 5}
    expected := []int{1, 1, 1, 1, 1}
    got := DetectWaves(prices)
    if !reflect.DeepEqual(got, expected) {
        t.Fatalf("got %v, expected %v", got, expected)
    }
}

func TestDetectWavesReversals(t *testing.T) {
    prices := []float64{1, 2, 3, 2, 1, 2, 3}
    expected := []int{1, 1, 1, 2, 2, 3, 3}
    got := DetectWaves(prices)
    if !reflect.DeepEqual(got, expected) {
        t.Fatalf("got %v, expected %v", got, expected)
    }
}

func TestDetectWavesAlternating(t *testing.T) {
    prices := []float64{1, 2, 1, 2, 1, 2, 1}
    expected := []int{1, 2, 3, 4, 5, 6, 7}
    got := DetectWaves(prices)
    if !reflect.DeepEqual(got, expected) {
        t.Fatalf("got %v, expected %v", got, expected)
    }
}

func TestValidateWaves(t *testing.T) {
    waves := []int{1, 1, 2, 3, 3, 4}
    max, err := ValidateWaves(waves)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if max != 4 {
        t.Fatalf("max wave should be 4, got %d", max)
    }
}
