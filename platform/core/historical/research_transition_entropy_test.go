package historical

import (
    "math"
    "testing"
)

func floatClose(a, b, eps float64) bool {
    if math.IsNaN(a) && math.IsNaN(b) {
        return true
    }
    if math.IsInf(a, 0) && math.IsInf(b, 0) {
        return true
    }
    return math.Abs(a-b) <= eps
}

func TestZeroMatrix(t *testing.T) {
    zero := [][]int{{0, 0}, {0, 0}}
    _, err := ComputeTransitionEntropy(zero)
    if err == nil {
        t.Errorf("expected error for zero total, got nil")
    }
}

func TestUniformRow(t *testing.T) {
    uniform := [][]int{{1, 1, 1, 1}, {1, 1, 1, 1}, {1, 1, 1, 1}, {1, 1, 1, 1}}
    res, err := ComputeTransitionEntropy(uniform)
    if err != nil {t.Fatalf("unexpected error: %v", err)}
    expectedRowEntropy := math.Log2(4.0)
    if !floatClose(res.RowEntropies[0], expectedRowEntropy, 1e-12) {
        t.Errorf("row entropy %v, expected %v", res.RowEntropies[0], expectedRowEntropy)
    }
    if !floatClose(res.TotalEntropy, expectedRowEntropy, 1e-12) {
        t.Errorf("total entropy %v, expected %v", res.TotalEntropy, expectedRowEntropy)
    }
}

func TestMixedRows(t *testing.T) {
    mixed := [][]int{{1, 1, 0}, {1, 1, 1}, {0, 0, 0}}
    res, err := ComputeTransitionEntropy(mixed)
    if err != nil {t.Fatalf("unexpected error: %v", err)}
    r0Ent := 1.0 // entropy of uniform 2
    r1Ent := math.Log2(3.0)
    weighted := (2.0/5.0)*r0Ent + (3.0/5.0)*r1Ent
    if !floatClose(res.RowEntropies[0], r0Ent, 1e-12) {
        t.Errorf("row0 %v expected %v", res.RowEntropies[0], r0Ent)
    }
    if !floatClose(res.RowEntropies[1], r1Ent, 1e-12) {
        t.Errorf("row1 %v expected %v", res.RowEntropies[1], r1Ent)
    }
    if !floatClose(res.TotalEntropy, weighted, 1e-12) {
        t.Errorf("total %v expected %v", res.TotalEntropy, weighted)
    }
}

func TestZeroRow(t *testing.T) {
    data := [][]int{{1, 2}, {0, 0}}
    res, err := ComputeTransitionEntropy(data)
    if err != nil {t.Fatalf("error: %v", err)}
    if !math.IsNaN(res.RowEntropies[1]) {
        t.Errorf("expected NaN for zero row")
    }
    ent0 := - (1.0/3*math.Log2(1.0/3) + 2.0/3*math.Log2(2.0/3))
    if !floatClose(res.TotalEntropy, ent0, 1e-12) {
        t.Errorf("total %v expected %v", res.TotalEntropy, ent0)
    }
}

func TestBounds(t *testing.T) {
    uniform256 := make([][]int, 256)
    for r := range uniform256 {
        uniform256[r] = make([]int, 256)
        for i := range uniform256[r] {
            uniform256[r][i] = 1
        }
    }
    res, err := ComputeTransitionEntropy(uniform256)
    if err != nil {t.Fatalf("err %v", err)}
    if res.TotalEntropy > 8+1e-12 {
        t.Errorf("entropy out of bounds: %v", res.TotalEntropy)
    }
}

func TestRaggedMatrixRejected(t *testing.T) {
    if _, err := ComputeTransitionEntropy([][]int{{1, 2}, {3}}); err == nil {
        t.Fatal("ragged transition matrix was accepted")
    }
    if _, err := ComputeTransitionEntropy([][]int{{1, 2, 3}}); err == nil {
        t.Fatal("non-square transition matrix was accepted")
    }
}

func TestOverflowTotalsRejected(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	if _, err := ComputeTransitionEntropy([][]int{{maxInt, 0}, {1, 0}}); err == nil {
		t.Fatal("transition count total overflow was not rejected")
	}
}

func TestNegativeValues(t *testing.T) {
    neg := [][]int{{-1, 2}, {0, 0}}
    if _, err := ComputeTransitionEntropy(neg); err == nil {
        t.Errorf("expected error for negative count")
    }
}

func TestPermutation(t *testing.T) {
    a := [][]int{{1, 2}, {4, 5}}
    b := [][]int{{4, 5}, {1, 2}}
    ra, _ := ComputeTransitionEntropy(a)
    rb, _ := ComputeTransitionEntropy(b)
    if !floatClose(ra.TotalEntropy, rb.TotalEntropy, 1e-12) {
        t.Errorf("permutation changed entropy")
    }
}
