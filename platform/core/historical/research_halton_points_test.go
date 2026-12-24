package historical

import (
	"math"
	"testing"
)

var firstPrimes = []int{2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53}

func TestH204_HaltonKnownPoints(t *testing.T) {
	pts, err := HaltonPoints(1, 3, 1, []int{2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []float64{0.5, 0.25, 0.75}
	for i, v := range expected {
		if math.Abs(pts[i]-v) > 1e-12 {
			t.Fatalf("point %d expected %g got %g", i+1, v, pts[i])
		}
	}
	pts3, err := HaltonPoints(1, 2, 2, []int{2, 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(pts3[1]-1.0/3) > 1e-12 {
		t.Fatalf("expected 1/3 got %g", pts3[1])
	}
	if math.Abs(pts3[3]-2.0/3) > 1e-12 {
		t.Fatalf("expected 2/3 got %g", pts3[3])
	}
}

func TestH204_NonZeroStartEquivalence(t *testing.T) {
	// Start at 5 should give same points as indices 5,6,7... as start 1 with offset
	pts1, _ := HaltonPoints(1, 7, 1, []int{2})
	pts5, _ := HaltonPoints(5, 3, 1, []int{2})
	// compute expected from indices 5..7
	expected := pts1[4:]

	if len(pts5) != len(expected) {
		t.Fatalf("length mismatch")
	}
	for i, v := range expected {
		if math.Abs(pts5[i]-v) > 1e-12 {
			t.Fatalf("index %d expected %g got %g", i, v, pts5[i])
		}
	}
}

func TestH204_DeterministicRepeat(t *testing.T) {
	ptsA, _ := HaltonPoints(1, 5, 2, []int{2, 3})
	ptsB, _ := HaltonPoints(1, 5, 2, []int{2, 3})
	if len(ptsA) != len(ptsB) {
		t.Fatal("length mismatch")
	}
	for i := range ptsA {
		if math.Abs(ptsA[i]-ptsB[i]) > 1e-12 {
			t.Fatalf("point %d differed: %g vs %g", i, ptsA[i], ptsB[i])
		}
	}
}

func TestH204_BoundsAndOverflow(t *testing.T) {
	_, err := HaltonPoints(1, 1, 1, []int{2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// exceed 2^31-1 should error
	_, err = HaltonPoints((1<<31)-1, 2, 1, []int{2})
	if err == nil {
		t.Fatalf("expected overflow error")
	}
}

func TestH204_SyntheticIntegration(t *testing.T) {
	n := 10000
	pts, err := HaltonPoints(1, n, 2, []int{2, 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var sum float64
	for i := 0; i < n; i++ {
		x := pts[2*i]
		y := pts[2*i+1]
		sum += x + y
	}
	mean := sum / float64(n)
	// Expected mean for f(x,y)=x+y over unit square is 1.0
	if math.Abs(mean-1.0) > 0.02 {
		t.Fatalf("synthetic integration error too large: %g", mean)
	}
}

func TestHaltonDesignBudget(t *testing.T) {
	if _, e := HaltonPoints(1, 1, 2, []int{2, 2}); e == nil {
		t.Fatal("base")
	}
	for _, v := range [][3]int{{1, 2, 17}, {1, 1000001, 1}, {2147483647, 2, 1}} {
		if _, e := HaltonDesign(v[0], v[1], v[2]); e == nil {
			t.Fatal(v)
		}
	}
	a, e := HaltonDesign(1, 2, 2)
	if e != nil {
		t.Fatal(e)
	}
	a[0][0] = 0
	if a[1][0] != .25 {
		t.Fatal(a)
	}
}

func TestHaltonAbsoluteError(t *testing.T) {
	a, e := HaltonDesign(1, 1024, 2)
	if e != nil {
		t.Fatal(e)
	}
	sum := 0.
	for _, v := range a {
		sum += v[0] + v[1]
	}
	t.Logf("absolute error, x+y over unit square: %.10g", math.Abs(sum/1024-1))
}
