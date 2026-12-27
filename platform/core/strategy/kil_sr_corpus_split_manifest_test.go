package strategy

import "testing"

func TestKILSR04KilSR04SplitCorpusDeterministic(t *testing.T) {
	corpus := []string{"famA_1", "famA_2", "famB_1", "famB_2", "famB_3", "famC_1"}
	seed := int64(42)

	m, err := KILSR04SplitCorpus(corpus, seed, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Ensure each expression appears in exactly one split.
	seen := map[string]bool{}
	for _, e := range m.Train {
		seen[e] = true
	}
	for _, e := range m.Dev {
		seen[e] = true
	}
	for _, e := range m.Sealed {
		seen[e] = true
	}
	if len(seen) != len(corpus) {
		t.Errorf("not all expressions assigned: got %d, want %d", len(seen), len(corpus))
	}

	// Validate split kilsr04Contains no duplicate families.
	if err := KILSR04ValidateSplit(m); err != nil {
		t.Errorf("validation failed: %v", err)
	}

	// Count expressions per family.
	familyCounts := map[string]int{}
	for _, e := range m.Train {
		familyCounts[kilsr04ExtractFamily(e)]++
	}
	for _, e := range m.Dev {
		familyCounts[kilsr04ExtractFamily(e)]++
	}
	for _, e := range m.Sealed {
		familyCounts[kilsr04ExtractFamily(e)]++
	}

	expected := map[string]int{"famA": 2, "famB": 3, "famC": 1}
	for fam, exp := range expected {
		if got := familyCounts[fam]; got != exp {
			t.Errorf("family %s count mismatch: got %d, want %d", fam, got, exp)
		}
	}
}

func TestKILSR04KilSR04SplitCorpusInsufficientFamilies(t *testing.T) {
	corpus := []string{"famA_1", "famB_1"}
	seed := int64(0)
	_, err := KILSR04SplitCorpus(corpus, seed, 2, 1)
	if err == nil {
		t.Fatalf("expected error due to insufficient families, got nil")
	}
}
