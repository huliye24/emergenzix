package historical

import (
	"strings"
	"testing"
)

func TestKILDNEDN04RecipeRevisionValidate(t *testing.T) {
	r := KILDNEDN04RecipeRevision{
		ID:       "rev-1",
		Parent:   "root",
		Receipt:  "receipt-token",
		Evidence: []string{"obs-1", "obs-2"},
	}
	if err := r.Validate(); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestKILDNEDN04RecipeRevisionValidateEmptyID(t *testing.T) {
	r := KILDNEDN04RecipeRevision{Parent: "root", Receipt: "token", Evidence: []string{"obs"}}
	if err := r.Validate(); err == nil || err.Error() != "validation error: empty ID" {
		t.Fatalf("expected empty ID error, got %v", err)
	}
}

func TestKILDNEDN04RecipeRevisionValidateEmptyReceipt(t *testing.T) {
	r := KILDNEDN04RecipeRevision{ID: "rev", Evidence: []string{"obs"}}
	if err := r.Validate(); err == nil || err.Error() != "validation error: empty receipt" {
		t.Fatalf("expected empty receipt error, got %v", err)
	}
}

func TestKILDNEDN04RecipeRevisionValidateEmptyEvidence(t *testing.T) {
	r := KILDNEDN04RecipeRevision{ID: "rev", Receipt: "token", Evidence: []string{"obs", ""}}
	if err := r.Validate(); err == nil || err.Error() != "validation error: evidence at index 1 is empty" {
		t.Fatalf("expected empty evidence error, got %v", err)
	}
}

func TestKILDNEDN04ValidateAll(t *testing.T) {
	revs := []KILDNEDN04RecipeRevision{
		{ID: "1", Parent: "", Receipt: "a", Evidence: []string{"x"}},
		{ID: "2", Parent: "1", Receipt: "b", Evidence: []string{"y"}},
		{ID: "1", Parent: "2", Receipt: "c", Evidence: []string{"z"}}, // duplicate ID
		{ID: "3", Parent: "2", Receipt: "", Evidence: []string{"w"}},  // missing receipt
	}
	err := KILDNEDN04ValidateAll(revs)
	if len(err) != 2 {
		t.Fatalf("expected 2 errors, got %d: %v", len(err), err)
	}
	foundDuplicate := false
	foundMissing := false
	for _, e := range err {
		if strings.Contains(e.Error(), "duplicate ID") {
			foundDuplicate = true
		}
		if strings.Contains(e.Error(), "empty receipt") {
			foundMissing = true
		}
	}
	if !foundDuplicate || !foundMissing {
		t.Fatalf("expected specific errors, got %v", err)
	}
}
