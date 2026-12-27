package strategy

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

// helper to make simple matrix
func KILAP05makeDiag(n int, val float64) [][]float64 {
	m := make([][]float64, n)
	for i := 0; i < n; i++ {
		row := make([]float64, n)
		for j := 0; j < n; j++ {
			if i == j {
				row[j] = val
			} else {
				row[j] = 0
			}
		}
		m[i] = row
	}
	return m
}

func KILAP05almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestKILAP05DropRefit2x2Symmetric(t *testing.T) {
	gram := KILAP05makeDiag(2, 2.0)
	target := []float64{3, 3}
	weights := []float64{1, 1}
	pool, err := KILAP05NewKILPool(gram, target, weights, nil)
	if err != nil {
		t.Fatalf("NewKILPool failed: %v", err)
	}
	// Drop index 0
	dropped, err := pool.DropRefit(0)
	if err != nil {
		t.Fatalf("DropRefit failed: %v", err)
	}
	if len(dropped.Weights) != 1 {
		t.Fatalf("expected 1 weight, got %d", len(dropped.Weights))
	}
	if !KILAP05almostEqual(dropped.Weights[0], 1.5) {
		t.Fatalf("expected weight 1.5, got %v", dropped.Weights[0])
	}
	// original pool unchanged
	if !KILAP05almostEqual(pool.Weights[0], 1) || !KILAP05almostEqual(pool.Weights[1], 1) {
		t.Fatalf("original pool mutated")
	}
}

func TestKILAP05DropRefit3x3Identity(t *testing.T) {
	gram := KILAP05makeDiag(3, 2.0)
	target := []float64{2, 2, 2}
	weights := []float64{1, 1, 1}
	pool, err := KILAP05NewKILPool(gram, target, weights, nil)
	if err != nil {
		t.Fatalf("NewKILPool failed: %v", err)
	}
	dropped, err := pool.DropRefit(0)
	if err != nil {
		t.Fatalf("DropRefit failed: %v", err)
	}
	exp := []float64{1, 1}
	if !reflect.DeepEqual(dropped.Weights, exp) {
		t.Fatalf("expected weights %v, got %v", exp, dropped.Weights)
	}

	dropped2, err := pool.DropRefit(1)
	if err != nil {
		t.Fatalf("DropRefit failed: %v", err)
	}
	if !reflect.DeepEqual(dropped2.Weights, exp) {
		t.Fatalf("expected weights %v, got %v", exp, dropped2.Weights)
	}
}

func TestKILAP05DuplicateIDError(t *testing.T) {
	gram := KILAP05makeDiag(2, 2.0)
	target := []float64{3, 3}
	weights := []float64{1, 1}
	_, err := KILAP05NewKILPool(gram, target, weights, []string{"X", "X"})
	if err == nil || !strings.Contains(err.Error(), "duplicate ID") {
		t.Fatalf("expected duplicate ID error, got %v", err)
	}
}

func TestKILAP05MismatchedLengths(t *testing.T) {
	gram := KILAP05makeDiag(2, 2.0)
	target := []float64{3}
	weights := []float64{1, 1}
	if _, err := KILAP05NewKILPool(gram, target, weights, nil); err == nil {
		t.Fatalf("expected error due to mismatched target length")
	}
}

func TestKILAP05DropLastFactor(t *testing.T) {
	gram := KILAP05makeDiag(1, 2.0)
	target := []float64{2}
	weights := []float64{1}
	pool, _ := KILAP05NewKILPool(gram, target, weights, nil)
	if _, err := pool.DropRefit(0); err == nil {
		t.Fatalf("expected error when dropping the last factor")
	}
}

func TestKILAP05DropIndexOutOfRange(t *testing.T) {
	gram := KILAP05makeDiag(2, 2.0)
	target := []float64{3, 3}
	weights := []float64{1, 1}
	pool, _ := KILAP05NewKILPool(gram, target, weights, nil)
	if _, err := pool.DropRefit(5); err == nil {
		t.Fatalf("expected out-of-range error")
	}
}

func TestKILAP05DropRefitByID(t *testing.T) {
	gram := KILAP05makeDiag(2, 2.0)
	target := []float64{3, 3}
	weights := []float64{1, 1}
	ids := []string{"A", "B"}
	pool, _ := KILAP05NewKILPool(gram, target, weights, ids)
	dropped, err := pool.DropRefitByID("A")
	if err != nil {
		t.Fatalf("DropRefitByID failed: %v", err)
	}
	if len(dropped.Weights) != 1 || !KILAP05almostEqual(dropped.Weights[0], 1.5) {
		t.Fatalf("expected weight 1.5, got %v", dropped.Weights)
	}
	if dropped.IDs[0] != "B" {
		t.Fatalf("expected remaining ID B, got %v", dropped.IDs)
	}
	if _, err := pool.DropRefitByID("C"); err == nil {
		t.Fatalf("expected error for unknown id")
	}
}
