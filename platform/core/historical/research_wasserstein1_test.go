package historical

import (
	"math"
	"math/rand"
	"sort"
	"testing"
)

// helper: compute empirical Wasserstein-1 by matching sorted samples
// assumes len(a)==len(b)
func T900x150sortedMatchDist(a, b []float64) float64 {
	aCopy := make([]float64, len(a))
	bCopy := make([]float64, len(b))
	copy(aCopy, a)
	copy(bCopy, b)
	sort.Float64s(aCopy)
	sort.Float64s(bCopy)
	sum := 0.0
	for i := range aCopy {
		sum += math.Abs(aCopy[i] - bCopy[i])
	}
	return sum / float64(len(aCopy))
}

func TestT900x150W1Singleton(t *testing.T) {
	d, err := T900x150W1Distance([]float64{1}, []float64{4})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != 3 {
		t.Fatalf("expected 3, got %v", d)
	}
	d, err = T900x150W1Distance([]float64{10}, []float64{10})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != 0 {
		t.Fatalf("expected 0, got %v", d)
	}
}

func TestT900x150W1Symmetry(t *testing.T) {
	a := []float64{1, 3, 5}
	b := []float64{2, 4, 6}
	da, err := T900x150W1Distance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	db, err := T900x150W1Distance(b, a)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(da-db) > 1e-12 {
		t.Fatalf("symmetry failed: %v vs %v", da, db)
	}
}

func TestT900x150W1Shift(t *testing.T) {
	a := []float64{0.5, 2.0, 3.5}
	b := []float64{1.5, 3.0, 4.5}
	da, err := T900x150W1Distance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	shift := 10.0
	sa := make([]float64, len(a))
	sb := make([]float64, len(b))
	for i, v := range a {
		sa[i] = v + shift
	}
	for i, v := range b {
		sb[i] = v + shift
	}
	db, err := T900x150W1Distance(sa, sb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(da-db) > 1e-12 {
		t.Fatalf("shift invariance failed: %v vs %v", da, db)
	}
}

func TestT900x150W1Identity(t *testing.T) {
	a := []float64{1, 2, 3}
	b := []float64{3, 2, 1}
	d, err := T900x150W1Distance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != 0 {
		t.Fatalf("expected 0, got %v", d)
	}
}

func TestT900x150W1Duplicates(t *testing.T) {
	a := []float64{1, 1, 1}
	b := []float64{1, 1}
	d, err := T900x150W1Distance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d != 0 {
		t.Fatalf("expected 0, got %v", d)
	}
}

func TestT900x150W1UnequalLength(t *testing.T) {
	a := []float64{0}
	b := []float64{1, 2, 3}
	d, err := T900x150W1Distance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(d-2) > 1e-12 {
		t.Fatalf("expected 2, got %v", d)
	}
}

func TestT900x150W1SortedMatch(t *testing.T) {
	a := []float64{0, 2}
	b := []float64{1, 1}
	d, err := T900x150W1Distance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	exp := T900x150sortedMatchDist(a, b)
	if math.Abs(d-exp) > 1e-12 {
		t.Fatalf("expected %v, got %v", exp, d)
	}
}

func TestT900x150W1ErrorEmpty(t *testing.T) {
	_, err := T900x150W1Distance([]float64{}, []float64{1, 2})
	if err == nil {
		t.Fatalf("expected error for empty slice")
	}
}

func TestT900x150W1ErrorNonFinite(t *testing.T) {
	_, err := T900x150W1Distance([]float64{1, math.NaN()}, []float64{1, 2})
	if err == nil {
		t.Fatalf("expected error for NaN")
	}

	_, err = T900x150W1Distance([]float64{1, math.Inf(1)}, []float64{1, 2})
	if err == nil {
		t.Fatalf("expected error for Inf")
	}
}

func TestT900x150W1LargeSample(t *testing.T) {
	rand.Seed(42)
	n := 1000
	a := make([]float64, n)
	b := make([]float64, n*2)
	for i := 0; i < n; i++ {
		a[i] = rand.Float64() * 100
	}
	for i := 0; i < n*2; i++ {
		b[i] = rand.Float64() * 100
	}
	d, err := T900x150W1Distance(a, b)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d < 0 {
		t.Fatalf("distance negative: %v", d)
	}
}
