package strategy

import (
	"strings"
	"testing"
)

func TestReviewSummary(t *testing.T) {
	summary := map[string]string{"main": "unchanged", "util": "added"}
	risks := []string{"risk1", "risk2"}
	recps := []string{"alice", "bob"}
	rev, err := NewReview("orig", "rev", summary, risks, recps)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Simple check that summary string contains expected markers.
	got := rev.Summary()
	if !strings.Contains(got, "Original Card:") || !strings.Contains(got, "Revised Card:") {
		t.Fatalf("summary missing basic headings: %s", got)
	}
	if !strings.Contains(got, "Unresolved Risks:") {
		t.Fatalf("expected Unresolved Risks in summary")
	}
	if !strings.Contains(got, "Suggested Recipients:") {
		t.Fatalf("expected Suggested Recipients in summary")
	}
	if rev.CountRisks() != 2 || rev.CountSuggestions() != 2 {
		t.Fatalf("risk/suggestion counts incorrect: %d, %d", rev.CountRisks(), rev.CountSuggestions())
	}
}

func TestReviewEmptyCard(t *testing.T) {
	if _, err := NewReview("", "rev", nil, nil, nil); err == nil {
		t.Fatalf("expected error for empty original card")
	}
	if _, err := NewReview("orig", "", nil, nil, nil); err == nil {
		t.Fatalf("expected error for empty revised card")
	}
}
