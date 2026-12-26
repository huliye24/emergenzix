package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"reflect"
	"sort"
	"testing"
)

// computeHashBaseline is the verbatim legacy reference used only by tests and benchmarks.
func computeHashBaseline(seeds []int) string {
	if len(seeds) == 0 {
		return ""
	}
	sort.Ints(seeds)
	buf := ""
	for i, s := range seeds {
		if i > 0 {
			buf += ","
		}
		buf += fmt.Sprintf("%d", s)
	}
	sum := sha256.Sum256([]byte(buf))
	return hex.EncodeToString(sum[:])
}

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

func TestComputeHashProtocolAndInPlaceSort(t *testing.T) {
	seeds := []int{3, -1, 2, 2}
	got := computeHash(seeds)
	if !reflect.DeepEqual(seeds, []int{-1, 2, 2, 3}) {
		t.Fatalf("computeHash did not sort caller slices in place: %v", seeds)
	}
	wantSum := sha256.Sum256([]byte("-1,2,2,3"))
	want := hex.EncodeToString(wantSum[:])
	if got != want || len(got) != 64 {
		t.Fatalf("hash protocol changed: got %q want %q", got, want)
	}
	if again := computeHash([]int{2, 3, -1, 2}); again != got {
		t.Fatalf("hash depends on input permutation: %q vs %q", got, again)
	}
	empty := []int{}
	if computeHash(empty) != "" || len(empty) != 0 {
		t.Fatal("empty input must return empty string without mutation")
	}
}

func TestCheckpointResumeVerifyHashRegression(t *testing.T) {
	seeds := []int{3, 1, 2}
	hash := computeHash(append([]int(nil), seeds...))
	ck, err := NewCheckpoint(hash, seeds)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewCheckpoint("bad-hash", seeds); err == nil {
		t.Fatal("wrong checkpoint hash was accepted")
	}
	if _, err := ck.Resume([]int{2, 4}); err == nil {
		t.Fatal("overlapping seed was accepted")
	}
	missing, err := ck.Resume([]int{4, 5})
	if err != nil || !reflect.DeepEqual(missing, []int{4, 5}) {
		t.Fatalf("resume regression: missing=%v err=%v", missing, err)
	}
	if err := ck.VerifyHash([]int{2, 1, 3}); err != nil {
		t.Fatalf("valid reordered seed list rejected: %v", err)
	}
	if err := ck.VerifyHash([]int{1, 2}); err == nil {
		t.Fatal("mismatched VerifyHash seed list was accepted")
	}
}

// Test that computeHash produces the same result as the original baseline implementation.
func TestComputeHashEquivalence(t *testing.T) {
	// Define set of diverse test cases.
	cases := [][]int{
		{},
		{0, 0, 0},
		{-1, 0, 1},
		{minIntValue(), maxIntValue()},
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
			for i := 0; i < sz; i++ {
				orig[i] = i
			}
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
			for i := 0; i < sz; i++ {
				orig[i] = i
			}
			for i := 0; i < b.N; i++ {
				slice := make([]int, sz)
				copy(slice, orig)
				_ = computeHash(slice)
			}
		})
	}
}

func minIntValue() int { return -int(^uint(0)>>1) - 1 }
func maxIntValue() int { return int(^uint(0) >> 1) }
