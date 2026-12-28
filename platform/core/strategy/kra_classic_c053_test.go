package strategy

import (
	"reflect"
	"testing"
)

func TestT900x367DetectWavesFlat(t *testing.T) {
	prices := []float64{5, 5, 5}
	expected := []int{1, 1, 1}
	got := T900x367DetectWaves(prices)
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("got %v, expected %v", got, expected)
	}
}

func TestT900x367DetectWavesSingleTrends(t *testing.T) {
	prices := []float64{1, 2, 3, 4, 5}
	expected := []int{1, 1, 1, 1, 1}
	got := T900x367DetectWaves(prices)
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("got %v, expected %v", got, expected)
	}
}

func TestT900x367DetectWavesReversals(t *testing.T) {
	prices := []float64{1, 2, 3, 2, 1, 2, 3}
	expected := []int{1, 1, 1, 2, 2, 3, 3}
	got := T900x367DetectWaves(prices)
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("got %v, expected %v", got, expected)
	}
}

func TestT900x367DetectWavesAlternating(t *testing.T) {
	prices := []float64{1, 2, 1, 2, 1, 2, 1}
	expected := []int{1, 2, 3, 4, 5, 6, 7}
	got := T900x367DetectWaves(prices)
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("got %v, expected %v", got, expected)
	}
}

func TestT900x367ValidateWaves(t *testing.T) {
	waves := []int{1, 1, 2, 3, 3, 4}
	max, err := T900x367ValidateWaves(waves)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if max != 4 {
		t.Fatalf("max wave should be 4, got %d", max)
	}
}
