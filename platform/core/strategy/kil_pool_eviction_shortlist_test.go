package strategy

import (
	"math"
	"testing"
)

func TestKILAP04CandidateRemovalShortlist(t *testing.T) {
	// Helper to construct candidate slice.
	candidates := func(ids []string, weights []float64, evidence []bool) []KILAP04Candidate {
		res := make([]KILAP04Candidate, len(ids))
		for i := range ids {
			res[i] = KILAP04Candidate{ID: ids[i], Weight: weights[i], Evidence: evidence[i]}
		}
		return res
	}

	// 1. Basic eviction
	cand1 := candidates([]string{"c1", "c2", "c3", "c4", "c5"}, []float64{5, 4, 3, 2, 1}, []bool{true, true, true, true, true})
	list, err := KILAP04CandidateRemovalShortlist(cand1, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected1 := []string{"c5", "c4"}
	if !KILAP04equalStringSlices(list, expected1) {
		t.Fatalf("expected %v got %v", expected1, list)
	}

	// 2. Evidence protection
	cand2 := candidates([]string{"protected", "c1", "c2", "c3", "c4"}, []float64{0, 5, 4, 3, 2}, []bool{false, true, true, true, true})
	list2, err2 := KILAP04CandidateRemovalShortlist(cand2, 3)
	if err2 != nil {
		t.Fatalf("unexpected error: %v", err2)
	}
	expected2 := []string{"c4", "c3"}
	if !KILAP04equalStringSlices(list2, expected2) {
		t.Fatalf("expected %v got %v", expected2, list2)
	}

	// 3. Insufficient evidence
	cand3 := candidates([]string{"c1", "c2", "c3"}, []float64{1, 2, 3}, []bool{false, false, false})
	if _, err := KILAP04CandidateRemovalShortlist(cand3, 1); err == nil {
		t.Fatalf("expected error due to insufficient evidence, got nil")
	}

	// 4. Duplicate IDs
	cand4 := []KILAP04Candidate{{"c1", 1, true}, {"c1", 2, true}, {"c2", 3, true}}
	if _, err := KILAP04CandidateRemovalShortlist(cand4, 2); err == nil {
		t.Fatalf("expected error due to duplicate IDs, got nil")
	}

	// 5. Non‑finite weight
	cand5 := []KILAP04Candidate{{"c1", math.NaN(), true}, {"c2", 2, true}}
	if _, err := KILAP04CandidateRemovalShortlist(cand5, 1); err == nil {
		t.Fatalf("expected error due to non‑finite weight, got nil")
	}

	// 6. Tie‑breaking
	cand6 := []KILAP04Candidate{{"c1", 1, true}, {"c2", 1, true}, {"c3", 1, true}}
	list6, err6 := KILAP04CandidateRemovalShortlist(cand6, 2)
	if err6 != nil {
		t.Fatalf("unexpected error: %v", err6)
	}
	expected6 := []string{"c1"}
	if !KILAP04equalStringSlices(list6, expected6) {
		t.Fatalf("expected %v got %v", expected6, list6)
	}

	// 7. No eviction when within capacity
	cand7 := []KILAP04Candidate{{"c1", 1, true}, {"c2", 2, true}}
	list7, err7 := KILAP04CandidateRemovalShortlist(cand7, 5)
	if err7 != nil {
		t.Fatalf("unexpected error: %v", err7)
	}
	if len(list7) != 0 {
		t.Fatalf("expected empty list, got %v", list7)
	}
}

func KILAP04equalStringSlices(a, b []string) bool {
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
