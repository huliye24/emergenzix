package historical

import (
	"math"
	"testing"
)

// Helper to compare two float64 with tolerance
func mahalanobisAlmostEqual(a, b, tol float64) bool {
	if math.IsNaN(a) || math.IsNaN(b) {
		return false
	}
	diff := math.Abs(a - b)
	max := math.Max(math.Abs(a), math.Abs(b))
	if max == 0 {
		return diff < tol
	}
	return diff/max < tol
}

func TestH211_MahalanobisIdentity(t *testing.T) {
	mean := []float64{0, 0}
	x := []float64{3, 4}
	l := [][]float64{{1, 0}, {0, 1}}
	dist, err := MahalanobisDistance(mean, x, l)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !mahalanobisAlmostEqual(dist, 5, 1e-12) {
		t.Fatalf("expected 5, got %v", dist)
	}
}

func TestH211_MahalanobisDiagonalScale(t *testing.T) {
	mean := []float64{0}
	x := []float64{2}
	l := [][]float64{{2}}
	dist, err := MahalanobisDistance(mean, x, l)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !mahalanobisAlmostEqual(dist, 1, 1e-12) {
		t.Fatalf("expected 1, got %v", dist)
	}
}

func TestH211_MahalanobisCorrelated(t *testing.T) {
	mean := []float64{0, 0}
	x := []float64{2, 0}
	l := [][]float64{{1, 0}, {0.5, 1}}
	dist, err := MahalanobisDistance(mean, x, l)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Expected: Solve L*z = x => z0=2, z1=-1 -> sum=4+1=5, sqrt=~2.23607
	if !mahalanobisAlmostEqual(dist, math.Sqrt(5), 1e-12) {
		t.Fatalf("expected sqrt(5), got %v", dist)
	}
}

func TestH211_MahalanobisZeroDistance(t *testing.T) {
	mean := []float64{1, 2}
	x := []float64{1, 2}
	l := [][]float64{{1, 0}, {0, 1}}
	dist, err := MahalanobisDistance(mean, x, l)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dist != 0 {
		t.Fatalf("expected 0, got %v", dist)
	}
}

func TestH211_MahalanobisInvalidShape(t *testing.T) {
	mean := []float64{0, 0, 0}
	x := []float64{1, 2}
	l := [][]float64{{1, 0}, {0, 1}}
	if _, err := MahalanobisDistance(mean, x, l); err == nil {
		t.Fatalf("expected error for mismatched dims")
	}
}

func TestH211_MahalanobisUpperNonZero(t *testing.T) {
	mean := []float64{0, 0}
	x := []float64{1, 1}
	l := [][]float64{{1, 1}, {0, 1}}
	if _, err := MahalanobisDistance(mean, x, l); err == nil {
		t.Fatalf("expected error for upper non-zero")
	}
}

func TestH211_MahalanobisZeroDiagonal(t *testing.T) {
	mean := []float64{0}
	x := []float64{1}
	l := [][]float64{{0}}
	if _, err := MahalanobisDistance(mean, x, l); err == nil {
		t.Fatalf("expected error for zero diagonal")
	}
}

func TestH211_MahalanobisTinyDiagonal(t *testing.T) {
	mean := []float64{0}
	x := []float64{1}
	l := [][]float64{{1e-13}}
	if _, err := MahalanobisDistance(mean, x, l); err == nil {
		t.Fatalf("expected error for tiny diagonal")
	}
}

func TestH211_MahalanobisNonFinite(t *testing.T) {
	mean := []float64{math.NaN()}
	x := []float64{0}
	l := [][]float64{{1}}
	if _, err := MahalanobisDistance(mean, x, l); err == nil {
		t.Fatalf("expected error for nonfinite mean")
	}
}

func TestH211_MahalanobisOverflow(t *testing.T) {
	mean := []float64{0}
	x := []float64{1e308}
	l := [][]float64{{1}}
	_, err := MahalanobisDistance(mean, x, l)
	if err == nil {
		t.Fatalf("expected overflow error")
	}
}

func TestH211_MahalanobisNoMutation(t *testing.T) {
	mean := []float64{1, 2}
	x := []float64{3, 4}
	l := [][]float64{{1, 0}, {0, 2}}
	mCopy := make([]float64, len(mean))
	xCopy := make([]float64, len(x))
	for i := range mean {
		mCopy[i] = mean[i]
		xCopy[i] = x[i]
	}
	_, err := MahalanobisDistance(mean, x, l)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i := range mean {
		if mean[i] != mCopy[i] || x[i] != xCopy[i] {
			t.Fatalf("input slices mutated")
		}
	}
}

func TestFrozenDistance(t *testing.T) {
	m := []float64{0, 0}
	x := []float64{2, 5}
	l := [][]float64{{2, 0}, {1, 2}}
	d, q, e := FrozenMahalanobis("train", .1, m, x, l)
	if e != nil || math.Abs(q-5) > 1e-12 || d != math.Sqrt(5) || x[1] != 5 || l[1][0] != 1 {
		t.Fatal(d, q, e)
	}
	for _, id := range []string{"", "train"} {
		floor := .1
		if id != "" {
			floor = 2
		}
		if _, _, e := FrozenMahalanobis(id, floor, m, x, l); e == nil {
			t.Fatal(id)
		}
	}
}

func TestFrozenNegativeDiagonal(t *testing.T) {
	if _, _, e := FrozenMahalanobis("train", 1e-12, []float64{0}, []float64{1}, [][]float64{{-1}}); e == nil {
		t.Fatal("negative diagonal")
	}
}
