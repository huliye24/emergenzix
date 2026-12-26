package historical

import (
	"math"
	"math/rand"
	"testing"
	"time"
)

func c183ExpectEqualSlices(t *testing.T, a, b []int) {
	if len(a) != len(b) {
		t.Fatalf("length mismatch: %v vs %v", a, b)
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("index %d: %d vs %d", i, a[i], b[i])
		}
	}
}

func c183AssertSupDiff(t *testing.T, got, want float64, tolerance float64) {
	if math.Abs(got-want) > tolerance {
		t.Fatalf("sup diff %v differ from expected %v > tol %v", got, want, tolerance)
	}
}

func TestC183UniformGrid(t *testing.T) {
	u := make([]float64, 10)
	for i := 0; i < 10; i++ {
		u[i] = float64(i) / 10.0
	}
	h, err := ResearchPITHistogram(u, 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedCounts := make([]int, 10)
	for i := 0; i < 10; i++ {
		expectedCounts[i] = 1
	}
	c183ExpectEqualSlices(t, h.Counts, expectedCounts)
	c183AssertSupDiff(t, h.SupDiff, 0.0, 1e-12)
}

func TestC183ConcentratedValues(t *testing.T) {
	u := []float64{0.1, 0.1, 0.8, 0.8, 0.8}
	h, err := ResearchPITHistogram(u, 5)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	wantCounts := []int{2, 0, 0, 0, 3}
	c183ExpectEqualSlices(t, h.Counts, wantCounts)
	c183AssertSupDiff(t, h.SupDiff, 0.4, 1e-12)
}

func TestC183ExactEndpoints(t *testing.T) {
	u := []float64{0.0, 0.25, 0.5, 0.75, 1.0}
	h, err := ResearchPITHistogram(u, 4)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	wantCounts := []int{1, 1, 1, 2}
	c183ExpectEqualSlices(t, h.Counts, wantCounts)
	c183AssertSupDiff(t, h.SupDiff, 0.15, 1e-12)
}

func TestC183EmptyBins(t *testing.T) {
	u := []float64{0.3, 0.3, 0.3, 0.3, 0.3}
	h, err := ResearchPITHistogram(u, 3)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	wantCounts := []int{5, 0, 0}
	c183ExpectEqualSlices(t, h.Counts, wantCounts)
	c183AssertSupDiff(t, h.SupDiff, 2.0/3.0, 1e-12)
}

func TestC183InvalidBins(t *testing.T) {
	u := []float64{0.5}
	_, err := ResearchPITHistogram(u, 1)
	if err == nil {
		t.Fatalf("expected error for 1 bin")
	}
	_, err = ResearchPITHistogram(u, 101)
	if err == nil {
		t.Fatalf("expected error for 101 bins")
	}
}

func TestC183InvalidValues(t *testing.T) {
	inputs := []float64{math.NaN(), -0.1, 1.1, math.Inf(1)}
	for _, v := range inputs {
		_, err := ResearchPITHistogram([]float64{v}, 5)
		if err == nil {
			t.Fatalf("expected error for value %v", v)
		}
	}
}

func TestC183PermutationInvariance(t *testing.T) {
	base := []float64{0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9}
	h1, err := ResearchPITHistogram(base, 9)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	rand.Seed(time.Now().UnixNano())
	shuffled := make([]float64, len(base))
	copy(shuffled, base)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})
	h2, err := ResearchPITHistogram(shuffled, 9)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	c183ExpectEqualSlices(t, h1.Counts, h2.Counts)
}

func c183EqualFloatSlices(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestC183NoMutation(t *testing.T) {
	original := []float64{0.1, 0.2, 0.3}
	copyOrig := append([]float64(nil), original...)
	_, err := ResearchPITHistogram(original, 3)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if !c183EqualFloatSlices(original, copyOrig) {
		t.Fatalf("input slice mutated")
	}
}

func TestC183BoundaryNextafter(t *testing.T) {
	u := []float64{math.Nextafter(0.3, 0), 0.3, math.Nextafter(0.3, math.Inf(1))}
	h, err := ResearchPITHistogram(u, 10)
	if err != nil {
		t.Fatal(err)
	}
	want := make([]int, 10)
	want[2] = 1
	want[3] = 2
	c183ExpectEqualSlices(t, h.Counts, want)
}
