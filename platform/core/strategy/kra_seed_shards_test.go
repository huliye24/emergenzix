package strategy

import "testing"

func TestValidateSeedRangesValid(t *testing.T) {
	ranges := []SeedRange{{Start: 1, End: 1000}, {Start: 1001, End: 2000}}
	if err := ValidateSeedRanges(ranges, 2000); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateSeedRangesGap(t *testing.T) {
	ranges := []SeedRange{{Start: 1, End: 1000}, {Start: 1002, End: 2000}}
	if err := ValidateSeedRanges(ranges, 2000); err == nil {
		t.Fatalf("expected gap error, got nil")
	}
}

func TestValidateSeedRangesOverlap(t *testing.T) {
	ranges := []SeedRange{{Start: 1, End: 1500}, {Start: 1000, End: 2000}}
	if err := ValidateSeedRanges(ranges, 2000); err == nil {
		t.Fatalf("expected overlap error, got nil")
	}
}

func TestValidateSeedRangesDuplicate(t *testing.T) {
	ranges := []SeedRange{{Start: 1, End: 1000}, {Start: 1, End: 1000}}
	if err := ValidateSeedRanges(ranges, 1000); err == nil {
		t.Fatalf("expected duplicate error, got nil")
	}
}

func TestValidateSeedRangesStartNotOne(t *testing.T) {
	ranges := []SeedRange{{Start: 2, End: 1000}}
	if err := ValidateSeedRanges(ranges, 1000); err == nil {
		t.Fatalf("expected start not one error, got nil")
	}
}

func TestSeedShardHashManifest(t *testing.T) {
	ranges := []SeedRange{{Start: 1, End: 1000}, {Start: 1001, End: 2000}}
	m, err := SeedShardHashManifest(ranges)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(m) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(m))
	}
	if _, ok := m[1]; !ok {
		t.Fatalf("missing shard 1 in manifest")
	}
}

func TestBuildSeedShardsFromStartCount(t *testing.T) {
	ranges, err := BuildSeedShardsFromStartCount(1, 16000, 16)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ranges) != 16 {
		t.Fatalf("expected 16 ranges, got %d", len(ranges))
	}
	// Verify contiguity
	for i, r := range ranges {
		if r.Start != (uint64(i)*1000 + 1) {
			t.Fatalf("range %d start expected %d got %d", i, uint64(i)*1000+1, r.Start)
		}
	}
}

// New tests for boundary conditions
func TestBuildSeedShardsOverCount(t *testing.T) {
	_, err := BuildSeedShardsFromStartCount(1, 10, 11)
	if err == nil {
		t.Fatalf("expected error when count exceeds total seeds")
	}
}

func TestBuildSeedShardsOverflow(t *testing.T) {
	// Using very large values that still fit in uint64 without overflow
	maxMinusOne := ^uint64(0) - 1
	_, err := BuildSeedShardsFromStartCount(1, maxMinusOne, 2)
	if err != nil {
		t.Fatalf("unexpected error for large values: %v", err)
	}
}
