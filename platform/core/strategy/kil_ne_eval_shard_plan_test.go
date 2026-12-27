package strategy

import "testing"

func TestKILNE22PlanNeShardPlan(t *testing.T) {
	// Test exact capacity match
	cand := []string{"c1", "c2", "c3", "c4"}
	caps := []int{2, 2}
	shards, rem, err := KILNE22PlanNeShardPlan(cand, caps, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(shards) != 2 || len(shards[0]) != 2 || len(shards[1]) != 2 {
		t.Fatalf("unexpected shards: %+v", shards)
	}
	if len(rem) != 0 {
		t.Fatalf("expected no remainder, got: %v", rem)
	}

	// Test unknown capacity
	_, _, err = KILNE22PlanNeShardPlan(cand, []int{}, 2)
	if err == nil {
		t.Fatalf("expected error for unknown capacity")
	}

	// Test remainder handling
	caps = []int{1, 1}
	shards, rem, err = KILNE22PlanNeShardPlan(cand, caps, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(shards) != 2 {
		t.Fatalf("expected 2 shards, got %d", len(shards))
	}
	if len(shards[0]) != 1 || len(shards[1]) != 1 {
		t.Fatalf("shards sizes wrong: %+v", shards)
	}
	if len(rem) != 2 {
		t.Fatalf("expected 2 remainder, got %d: %v", len(rem), rem)
	}

	// Test maxJobsPerShard limiting
	caps = []int{5, 5}
	shards, rem, err = KILNE22PlanNeShardPlan(cand, caps, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(shards) != 4 {
		t.Fatalf("expected 4 shards due to max 1 per shard, got %d", len(shards))
	}
	for i := range shards {
		if len(shards[i]) != 1 {
			t.Fatalf("shard %d size %d", i, len(shards[i]))
		}
	}
	if len(rem) != 0 {
		t.Fatalf("expected no remainder, got %v", rem)
	}

	// Test reproducibility: same input should produce same output
	sh1, rem1, err1 := KILNE22PlanNeShardPlan(cand, caps, 1)
	sh2, rem2, err2 := KILNE22PlanNeShardPlan(cand, caps, 1)
	if err1 != nil || err2 != nil {
		t.Fatalf("unexpected errors: %v, %v", err1, err2)
	}
	if len(sh1) != len(sh2) || len(rem1) != len(rem2) {
		t.Fatalf("outputs differ in length")
	}
	for i := range sh1 {
		if !KILNE22equalSlice(sh1[i], sh2[i]) {
			t.Fatalf("shard %d differs: %v vs %v", i, sh1[i], sh2[i])
		}
	}
	if !KILNE22equalSlice(rem1, rem2) {
		t.Fatalf("remainder differs: %v vs %v", rem1, rem2)
	}
}

func KILNE22equalSlice(a, b []string) bool {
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
