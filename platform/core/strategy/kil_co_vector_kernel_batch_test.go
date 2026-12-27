package strategy

import (
	"math"
	"testing"
)

func TestKILCO06AddBatchLengthMismatch(t *testing.T) {
	a := []float64{1, 2, 3}
	b := []float64{4, 5}
	_, err := KILCO06AddBatch(a, b, nil, 2)
	if err == nil {
		t.Fatalf("expected error for length mismatch, got nil")
	}
}

func TestKILCO06AddBatchMaskMismatch(t *testing.T) {
	a := []float64{1, 2, 3}
	b := []float64{4, 5, 6}
	mask := []bool{true, false}
	_, err := KILCO06AddBatch(a, b, mask, 2)
	if err == nil {
		t.Fatalf("expected error for mask length mismatch, got nil")
	}
}

func TestKILCO06AddBatchMaskZero(t *testing.T) {
	a := []float64{1, 2, 3}
	b := []float64{4, 5, 6}
	mask := []bool{false, true, false}
	res, err := KILCO06AddBatch(a, b, mask, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []float64{0, 7, 0}
	if len(res) != len(expected) {
		t.Fatalf("length mismatch: %d vs %d", len(res), len(expected))
	}
	for i, v := range res {
		if v != expected[i] {
			t.Fatalf("at %d expected %f got %f", i, expected[i], v)
		}
	}
}

func TestKILCO06AddBatchChunkBoundary(t *testing.T) {
	// 10 elements, chunk size 3, ensures boundary at index 9
	a := make([]float64, 10)
	b := make([]float64, 10)
	for i := 0; i < 10; i++ {
		a[i] = float64(i)
		b[i] = float64(10 - i)
	}
	res, err := KILCO06AddBatch(a, b, nil, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []float64{10, 10, 10, 10, 10, 10, 10, 10, 10, 10}
	for i, v := range res {
		if v != expected[i] {
			t.Fatalf("at %d expected %f got %f", i, expected[i], v)
		}
	}
}

func TestKILCO06AddBatchNaN(t *testing.T) {
	a := []float64{1, math.NaN(), 3}
	b := []float64{4, 5, math.NaN()}
	res, err := KILCO06AddBatch(a, b, nil, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []float64{5, 0, 0}
	for i, v := range res {
		if v != expected[i] {
			t.Fatalf("at %d expected %f got %f", i, expected[i], v)
		}
	}
}

// Benchmark same workload
func BenchmarkKILCO06AddBatch(bm *testing.B) {
	a := make([]float64, 1000)
	b := make([]float64, 1000)
	for i := 0; i < 1000; i++ {
		a[i] = float64(i)
		b[i] = float64(1000 - i)
	}
	bm.ResetTimer()
	for i := 0; i < bm.N; i++ {
		_, _ = KILCO06AddBatch(a, b, nil, 32)
	}
}
