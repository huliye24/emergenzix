package strategy

import (
	"reflect"
	"testing"
)

// helper to create partitions
func kilsr07Part(name string, diff int, family string) KILSR07Partition {
	return KILSR07Partition{Name: name, Difficulty: diff, Family: family}
}

func TestKILSR07DeterministicBuildSameSeed(t *testing.T) {
	parts := []KILSR07Partition{
		kilsr07Part("A", 1, "opA"),
		kilsr07Part("B", 2, "opB"),
		kilsr07Part("C", 1, "opC"),
		kilsr07Part("D", 3, "opD"),
	}
	seed := int64(42)
	c1 := KILSR07BuildCurriculum(parts, seed)
	c2 := KILSR07BuildCurriculum(parts, seed)
	if !reflect.DeepEqual(c1.Steps, c2.Steps) {
		t.Fatalf("steps differ for same seed: %v vs %v", c1.Steps, c2.Steps)
	}
	if !reflect.DeepEqual(c1.QuotaPerDiff, c2.QuotaPerDiff) {
		t.Fatalf("quota maps differ for same seed: %v vs %v", c1.QuotaPerDiff, c2.QuotaPerDiff)
	}
	if c1.FailedExamples != 0 || c1.InvalidPartitions != 0 {
		t.Fatalf("unexpected errors for valid parts: %+v", c1)
	}
}

func TestKILSR07SeedAffectsShuffling(t *testing.T) {
	parts := []KILSR07Partition{
		kilsr07Part("A", 1, "opA"),
		kilsr07Part("B", 2, "opB"),
		kilsr07Part("C", 1, "opC"),
		kilsr07Part("D", 3, "opD"),
	}
	c1 := KILSR07BuildCurriculum(parts, 42)
	c2 := KILSR07BuildCurriculum(parts, 99)
	// Shuffled order should differ in most cases; if same, retry with another seed.
	if reflect.DeepEqual(c1.Steps, c2.Steps) {
		t.Fatal("steps order identical for different seeds; unlikely but possible")
	}
}

func TestKILSR07DuplicateAndInvalidHandling(t *testing.T) {
	parts := []KILSR07Partition{
		kilsr07Part("A", 1, "opA"),
		kilsr07Part("B", 2, "opB"),
		kilsr07Part("C", 1, "opC"),
		kilsr07Part("D", 3, "opD"),
		kilsr07Part("A", 2, "opDup"),          // duplicate name
		kilsr07Part("", 0, "opInvalid"),       // empty name
		kilsr07Part("E", -1, "opInvalidDiff"), // negative difficulty
	}
	c := KILSR07BuildCurriculum(parts, 42)
	if got := c.FailedExamples; got != 1 {
		t.Fatalf("expected 1 duplicate, got %d", got)
	}
	if got := c.InvalidPartitions; got != 2 {
		t.Fatalf("expected 2 invalid, got %d", got)
	}
	// steps should contain only 4 valid unique partitions
	if n := len(c.Steps); n != 4 {
		t.Fatalf("expected 4 steps, got %d", n)
	}
	// quota per difficulty should match valid partitions
	expectedQuota := map[int]int{1: 2, 2: 1, 3: 1}
	if !reflect.DeepEqual(c.QuotaPerDiff, expectedQuota) {
		t.Fatalf("quota mismatch: expected %+v got %+v", expectedQuota, c.QuotaPerDiff)
	}
}
