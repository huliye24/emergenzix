package historical

import (
	"testing"
)

// Test successful creation and delta calculation.
func TestKILDA16MatchedCounterfactualDelta(t *testing.T) {
	cand := KILDA16_BuildSyntheticRecords(3, 42, "cand")
	// Create control records identical but with slightly different outcome values.
	ctrl := make([]KILDA16_Record, 0, len(cand))
	for _, r := range cand {
		ctrl = append(ctrl, KILDA16_Record{ID: r.ID, Decision: r.Decision, Outcome: r.Outcome - 1.5})
	}
	mc, err := KILDA16_NewMatchedCounterfactual(cand, ctrl)
	if err != nil {
		t.Fatalf("unexpected error creating matched counterfactual: %v", err)
	}
	for _, r := range cand {
		delta, err := mc.KILDA16_DeltaForID(r.ID)
		if err != nil {
			t.Fatalf("error retrieving delta for %s: %v", r.ID, err)
		}
		expected := 1.5
		if delta != expected {
			t.Fatalf("delta mismatch for %s: got %v, want %v", r.ID, delta, expected)
		}
	}
	all := mc.KILDA16_AllDeltas()
	if len(all) != len(cand) {
		t.Fatalf("AllDeltas length %d expected %d", len(all), len(cand))
	}
	for _, expected := range []float64{1.5, 1.5, 1.5} {
		for id, val := range all {
			if val != expected {
				t.Fatalf("AllDeltas value for %s is %v, want %v", id, val, expected)
			}
		}
	}
}

// Test mismatched length error.
func TestKILDA16MatchedCounterfactualLengthMismatch(t *testing.T) {
	cand := KILDA16_BuildSyntheticRecords(2, 10, "cand")
	ctrl := KILDA16_BuildSyntheticRecords(1, 10, "cand")
	if _, err := KILDA16_NewMatchedCounterfactual(cand, ctrl); err == nil {
		t.Fatal("expected error for length mismatch, got nil")
	}
}

// Test duplicate ID detection.
func TestKILDA16MatchedCounterfactualDuplicateIDs(t *testing.T) {
	// Create candidate with duplicate ID
	cand := []KILDA16_Record{{ID: "dup", Decision: "a", Outcome: 1}, {ID: "dup", Decision: "b", Outcome: 2}}
	ctrl := []KILDA16_Record{{ID: "dup", Decision: "c", Outcome: 3}}
	if _, err := KILDA16_NewMatchedCounterfactual(cand, ctrl); err == nil {
		t.Fatal("expected error for duplicate candidate IDs, got nil")
	}
}
