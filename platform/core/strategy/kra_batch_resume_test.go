package strategy

import (
	"fmt"
	"math"
	"math/rand"
	"testing"
)

var completed = []int{1, 2, 3}

// Helper to build a checkpoint from a completed seed slice.
func buildCheckpoint(seeds []int) (*Checkpoint, error) {
	hash := computeHash(seeds)
	return NewCheckpoint(hash, seeds)
}

func TestResumeMissingSeeds(t *testing.T) {
	ck, err := buildCheckpoint(completed)
	if err != nil {
		t.Fatalf("setup error: %v", err)
	}
	// proposed seeds none overlap
	proposed := []int{4, 5, 6}
	missing, err := ck.Resume(proposed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(missing) != 3 || missing[0] != 4 || missing[1] != 5 || missing[2] != 6 {
		t.Fatalf("expected missing %v got %v", proposed, missing)
	}
}

func TestResumeDuplicateSeed(t *testing.T) {
	ck, _ := buildCheckpoint(completed)
	proposed := []int{4, 4}
	_, err := ck.Resume(proposed)
	if err == nil {
		t.Fatalf("expected duplicate error")
	}
}

func TestResumeOverlap(t *testing.T) {
	ck, _ := buildCheckpoint(completed)
	proposed := []int{2, 4}
	_, err := ck.Resume(proposed)
	if err == nil {
		t.Fatalf("expected overlap error")
	}
}

func TestResumeStaleCheckpoint(t *testing.T) {
	// wrong hash deliberately
	ck := &Checkpoint{Hash: "deadbeef", Completed: map[int]struct{}{1: {}, 2: {}, 3: {}}}
	_, err := ck.Resume([]int{4})
	if err == nil {
		t.Fatalf("expected stale checkpoint error")
	}
}

func TestVerifyHashMismatch(t *testing.T) {
	ck, _ := buildCheckpoint(completed)
	// Provide different seed list
	if err := ck.VerifyHash([]int{4, 5, 6}); err == nil {
		t.Fatalf("expected hash mismatch error")
	}
}

// Test that computeHash produces the same result as the original baseline implementation.
func TestComputeHashEquivalence(t *testing.T) {
	// Define set of diverse test cases.
	cases := [][]int{
		{},
		{0, 0, 0},
		{-1, 0, 1},
		{int(math.MinInt64), int(math.MaxInt64)},
		{1, 2, 3, 2, 1, 2},
	}
	for _, c := range cases {
		seed1 := make([]int, len(c))
		copy(seed1, c)
		hr1 := computeHash(seed1)
		seed2 := make([]int, len(c))
		copy(seed2, c)
		hr2 := computeHashBaseline(seed2)
		if hr1 != hr2 {
			t.Errorf("hash mismatch for %v: %s vs %s", c, hr1, hr2)
		}
	}

	// Random seed test
	rand.Seed(0)
	var randSeeds []int
	for i := 0; i < 100; i++ {
		randSeeds = append(randSeeds, rand.Intn(1000)-500)
	}
	seed1 := make([]int, len(randSeeds))
	copy(seed1, randSeeds)
	hr1 := computeHash(seed1)
	seed2 := make([]int, len(randSeeds))
	copy(seed2, randSeeds)
	hr2 := computeHashBaseline(seed2)
	if hr1 != hr2 {
		t.Errorf("hash mismatch random seeds: %s vs %s", hr1, hr2)
	}
}

// Benchmarks for computeHash.
func BenchmarkComputeHashBaseline(b *testing.B) {
	sizes := []int{32, 1000, 10000}
	for _, sz := range sizes {
		b.Run("Size="+fmt.Sprint(sz), func(b *testing.B) {
			orig := make([]int, sz)
			for i := 0; i < sz; i++ { orig[i] = i }
			for i := 0; i < b.N; i++ {
				slice := make([]int, sz)
				copy(slice, orig)
				_ = computeHashBaseline(slice)
			}
		})
	}
}

func BenchmarkComputeHashEfficient(b *testing.B) {
	sizes := []int{32, 1000, 10000}
	for _, sz := range sizes {
		b.Run("Size="+fmt.Sprint(sz), func(b *testing.B) {
			orig := make([]int, sz)
			for i := 0; i < sz; i++ { orig[i] = i }
			for i := 0; i < b.N; i++ {
				slice := make([]int, sz)
				copy(slice, orig)
				_ = computeHash(slice)
			}
		})
	}
}
