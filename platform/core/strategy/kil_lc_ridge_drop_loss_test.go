package strategy

import (
	"math"
	"reflect"
	"testing"
)

func KILLC05approx(a, b float64, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func KILLC05compareSlice(a, b []float64, eps float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if !KILLC05approx(a[i], b[i], eps) {
			return false
		}
	}
	return true
}

func TestKILLC05RidgeLossZeroWeight(t *testing.T) {
	A := [][]float64{{2, 0}, {0, 3}}
	w := []float64{2, 0}
	j := 1
	delta, refit, err := KILLC05RidgeLossDrop(A, w, j)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	if !KILLC05approx(delta, 0, 1e-12) {
		t.Fatalf("delta=%v", delta)
	}
	if !reflect.DeepEqual(refit, w) {
		t.Fatalf("refit != w")
	}
}

func TestKILLC05RidgeLossGeneral(t *testing.T) {
	A := [][]float64{{1, 0}, {0, 1}}
	w := []float64{2, 3}
	j := 1
	delta, refit, err := KILLC05RidgeLossDrop(A, w, j)
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	if !KILLC05approx(delta, 9, 1e-12) {
		t.Fatalf("delta=%v", delta)
	}
	exp := []float64{2, 0}
	if !reflect.DeepEqual(refit, exp) {
		t.Fatalf("refit=%v exp=%v", refit, exp)
	}
}

func TestKILLC05RidgeLossSingular(t *testing.T) {
	A := [][]float64{{1, 1}, {1, 1}}
	w := []float64{1, 1}
	_, _, err := KILLC05RidgeLossDrop(A, w, 0)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestKILLC05RidgeLossOutOfBounds(t *testing.T) {
	A := [][]float64{{1, 0}, {0, 1}}
	w := []float64{1, 1}
	_, _, err := KILLC05RidgeLossDrop(A, w, 2)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestKILLC05RidgeLossCorrelated(t *testing.T) {
	A := [][]float64{{2, 1}, {1, 2}}
	w := []float64{3, 4}
	j := 0
	delta, refit, err := KILLC05RidgeLossDrop(A, w, j)
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	if !KILLC05approx(delta, 13.5, 1e-12) {
		t.Fatalf("delta=%v", delta)
	}
	exp := []float64{0, 5.5}
	if !KILLC05compareSlice(refit, exp, 1e-12) {
		t.Fatalf("refit=%v exp=%v", refit, exp)
	}
}

// Additional edge case tests
func TestKILLC05RidgeLossEmptyMatrix(t *testing.T) {
	A := [][]float64{}
	w := []float64{}
	_, _, err := KILLC05RidgeLossDrop(A, w, 0)
	if err == nil {
		t.Fatalf("expected error on empty matrix")
	}
}

func TestKILLC05RidgeLossNonSquare(t *testing.T) {
	A := [][]float64{{1, 2, 3}, {4, 5, 6}}
	w := []float64{1, 2}
	_, _, err := KILLC05RidgeLossDrop(A, w, 0)
	if err == nil {
		t.Fatalf("expected error on non-square matrix")
	}
}

func TestKILLC05RidgeLossNegativeIndex(t *testing.T) {
	A := [][]float64{{1, 0}, {0, 1}}
	w := []float64{1, 1}
	_, _, err := KILLC05RidgeLossDrop(A, w, -1)
	if err == nil {
		t.Fatalf("expected error for negative index")
	}
}
