package historical

import "testing"

func TestKILDNEDN11Analyze(t *testing.T) {
	judgments := []KILDNEDN11Judgment{
		{ID: "sample1", Source: "source1", Grade: KILDNEDN11Grade("S"), Reviewer: "rev1"},
		{ID: "sample1", Source: "source1", Grade: KILDNEDN11Grade("D"), Reviewer: "rev2"},
		{ID: "sample1", Source: "source1", Grade: KILDNEDN11Grade("S"), Reviewer: "rev3"},
		{ID: "sample2", Source: "source2", Grade: KILDNEDN11Grade("A"), Reviewer: "rev1"},
		{ID: "sample2", Source: "source2", Grade: KILDNEDN11Grade("A"), Reviewer: "rev2"},
		{ID: "sample2", Source: "source2", Grade: KILDNEDN11Grade("B"), Reviewer: "rev3"},
		{ID: "sample3", Source: "source3", Grade: KILDNEDN11Grade("B"), Reviewer: "rev1"},
		{ID: "sample3", Source: "source3", Grade: KILDNEDN11Grade("C"), Reviewer: "rev2"},
		{ID: "sample4", Source: "source4", Grade: KILDNEDN11Grade("S"), Reviewer: "rev1"},
		{ID: "sample5", Source: "source5", Grade: KILDNEDN11Grade("D"), Reviewer: "rev2"},
	}

	res := KILDNEDN11Analyze(judgments)

	if res.TotalSamples != 5 {
		t.Fatalf("TotalSamples expected 5, got %d", res.TotalSamples)
	}
	if res.TotalPairs != 7 {
		t.Fatalf("TotalPairs expected 7, got %d", res.TotalPairs)
	}
	if res.AgreePairs != 2 {
		t.Fatalf("AgreePairs expected 2, got %d", res.AgreePairs)
	}
	if res.DisagreePairs != 5 {
		t.Fatalf("DisagreePairs expected 5, got %d", res.DisagreePairs)
	}
	if !res.SeriousMismatch {
		t.Fatalf("SeriousMismatch expected true")
	}
	if len(res.SampleMissing) != 1 || res.SampleMissing[0] != "sample5" {
		t.Fatalf("SampleMissing expected [sample5], got %v", res.SampleMissing)
	}
	expectedExamples := map[string]bool{"sample1": true, "sample2": true, "sample3": true}
	if len(res.ExampleIDs) != 3 {
		t.Fatalf("Expected 3 ExampleIDs, got %d", len(res.ExampleIDs))
	}
	for _, id := range res.ExampleIDs {
		if !expectedExamples[id] {
			t.Fatalf("Unexpected ExampleID %s", id)
		}
	}
	// Cross‑tab checks
	if res.CrossTab[KILDNEDN11Grade("S")][KILDNEDN11Grade("D")] != 2 {
		t.Fatalf("CrossTab [S][D] expected 2, got %d", res.CrossTab[KILDNEDN11Grade("S")][KILDNEDN11Grade("D")])
	}
	if res.CrossTab[KILDNEDN11Grade("S")][KILDNEDN11Grade("S")] != 1 {
		t.Fatalf("CrossTab [S][S] expected 1, got %d", res.CrossTab[KILDNEDN11Grade("S")][KILDNEDN11Grade("S")])
	}
	if res.CrossTab[KILDNEDN11Grade("A")][KILDNEDN11Grade("A")] != 1 {
		t.Fatalf("CrossTab [A][A] expected 1, got %d", res.CrossTab[KILDNEDN11Grade("A")][KILDNEDN11Grade("A")])
	}
	if res.CrossTab[KILDNEDN11Grade("A")][KILDNEDN11Grade("B")] != 2 {
		t.Fatalf("CrossTab [A][B] expected 2, got %d", res.CrossTab[KILDNEDN11Grade("A")][KILDNEDN11Grade("B")])
	}
	if res.CrossTab[KILDNEDN11Grade("B")][KILDNEDN11Grade("C")] != 1 {
		t.Fatalf("CrossTab [B][C] expected 1, got %d", res.CrossTab[KILDNEDN11Grade("B")][KILDNEDN11Grade("C")])
	}
}
