package historical

import (
    "math"
    "testing"
)

func almostEqual(a, b, eps float64) bool {
    return math.Abs(a-b) <= eps
}

func TestJSDisIdentical(t *testing.T) {
    p := []int{3, 7}
    q := []int{30, 70}
    jsd, pTot, qTot, err := JSDis(p, q)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !almostEqual(jsd, 0, 1e-12) {
        t.Errorf("jsd expected 0, got %v", jsd)
    }
    if pTot != 10 || qTot != 100 {
        t.Errorf("unexpected totals: %v %v", pTot, qTot)
    }
}

func TestJSDisDisjoint(t *testing.T) {
    p := []int{1, 0}
    q := []int{0, 1}
    jsd, _, _, err := JSDis(p, q)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !almostEqual(jsd, 1, 1e-12) {
        t.Errorf("jsd expected 1, got %v", jsd)
    }
}

func TestJSDisPartialOverlap(t *testing.T) {
    p := []int{1, 1, 0}
    q := []int{0, 1, 1}
    jsd, _, _, err := JSDis(p, q)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    expected := 0.5 // pre‑computed value
    if !almostEqual(jsd, expected, 1e-12) {
        t.Errorf("jsd expected %v, got %v", expected, jsd)
    }
}

func TestJSDisOneCell(t *testing.T) {
    p := []int{5}
    q := []int{7}
    jsd, _, _, err := JSDis(p, q)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !almostEqual(jsd, 0, 1e-12) {
        t.Errorf("jsd expected 0, got %v", jsd)
    }
}

func TestJSDisRejectsTotalOverflow(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	if int64(maxInt) < 1<<62 {
		t.Skip("32-bit int cannot construct an int64 count total overflow fixture")
	}
	if _, _, _, err := JSDis([]int{maxInt, 1}, []int{1, 1}); err == nil {
		t.Fatal("integer total overflow was not rejected")
	}
}

func TestJSDisRejectsOversizedVocabulary(t *testing.T) {
    p := make([]int, MaxJSVocabularySize+1)
    p[0] = 1
    if _, _, _, err := JSDis(p, make([]int, len(p))); err == nil {
        t.Fatal("oversized vocabulary was accepted")
    }
}

func TestJSDisZeroTotal(t *testing.T) {
    p := []int{0, 0}
    q := []int{1, 1}
    _, _, _, err := JSDis(p, q)
    if err == nil {
        t.Fatalf("expected error for zero total")
    }
}

func TestJSDisNegative(t *testing.T) {
    p := []int{1, -1}
    q := []int{1, 1}
    _, _, _, err := JSDis(p, q)
    if err == nil {
        t.Fatalf("expected error for negative count")
    }
}

func TestJSDisPermutation(t *testing.T) {
    p := []int{1, 2, 3}
    q1 := []int{3, 2, 1}
    jsd1, _, _, err1 := JSDis(p, q1)
    jsd2, _, _, err2 := JSDis(q1, p) // symmetry check
    if err1 != nil || err2 != nil {
        t.Fatalf("unexpected error: %v %v", err1, err2)
    }
    if !almostEqual(jsd1, jsd2, 1e-12) {
        t.Errorf("jsd symmetry mismatch: %v vs %v", jsd1, jsd2)
    }
}
