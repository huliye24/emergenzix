package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
)

func KILRL10expectedID(seed int64, gen int, ordinal int) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%d:%d:%d", seed, gen, ordinal)))
	return hex.EncodeToString(h[:])
}

func TestKILRL10ResetDeterministic(t *testing.T) {
	runSeed := int64(123456789)
	generation := 0
	ordinal := 0
	ep1, err := KILRL10ResetEpisode(runSeed, generation, ordinal)
	if err != nil {
		t.Fatalf("first reset failed: %v", err)
	}
	if ep1.ID != KILRL10expectedID(runSeed, generation, ordinal) {
		t.Fatalf("computed ID %s does not match expected %s", ep1.ID, KILRL10expectedID(runSeed, generation, ordinal))
	}
	// second attempt should error because ordinal used
	if _, err := KILRL10ResetEpisode(runSeed, generation, ordinal); err == nil {
		t.Fatalf("second reset with same ordinal should fail")
	}
	// new ordinal
	ordinal2 := 1
	ep2, err := KILRL10ResetEpisode(runSeed, generation, ordinal2)
	if err != nil {
		t.Fatalf("reset with new ordinal failed: %v", err)
	}
	if ep2.ID != KILRL10expectedID(runSeed, generation, ordinal2) {
		t.Fatalf("ID mismatch for new ordinal")
	}
	if ep1.ID == ep2.ID {
		t.Fatalf("different ordinal produced same ID")
	}
}

func TestKILRL10NegativeOrdinal(t *testing.T) {
	if _, err := KILRL10ResetEpisode(42, 0, -1); err == nil {
		t.Fatalf("negative ordinal should error")
	}
}
