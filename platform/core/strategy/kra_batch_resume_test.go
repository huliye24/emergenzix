package strategy

import "testing"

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
