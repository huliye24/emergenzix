package ktb

import "testing"

func TestV1T155_4_NewPaperClaims(t *testing.T) {
	pc := NewPaperClaims()
	if pc == nil {
		t.Fatal("expected non-nil PaperClaims")
	}
	if len(pc.Dependencies) != 0 {
		t.Fatalf("expected empty dependencies, got %v", pc.Dependencies)
	}
	if !pc.IsComplete() {
		t.Fatalf("expected no outstanding items, got %v", pc.Outstanding)
	}
}

func TestV1T155_4_ImmutableBehavior(t *testing.T) {
	pc := NewPaperClaims().WithOfflineVerification("id1", "id2")
	if got := pc.OfflineVerification; len(got) != 2 || got[0] != "id1" {
		t.Fatalf("unexpected offline verification slice: %v", pc.OfflineVerification)
	}
	// original returned by With… should not be changed after further mutation
	pc2 := pc.WithOfflineVerification("id3")
	if len(pc2.OfflineVerification) != 1 || pc2.OfflineVerification[0] != "id3" {
		t.Fatalf("expected pc2 to contain only id3, got %v", pc2.OfflineVerification)
	}
	if len(pc.OfflineVerification) != 2 {
		t.Fatalf("original pc mutated, got %v", pc.OfflineVerification)
	}
}

func TestV1T155_4_Merge(t *testing.T) {
	a := NewPaperClaims().WithOfflineVerification("a1").WithDependency("depA", "v1")
	b := NewPaperClaims().WithActualObservation("b1").WithDependency("depB", "v2")
	merged := a.Merge(b)
	if len(merged.OfflineVerification) != 1 || merged.OfflineVerification[0] != "a1" {
		t.Fatalf("offline verification merge wrong: %v", merged.OfflineVerification)
	}
	if len(merged.ActualObservation) != 1 || merged.ActualObservation[0] != "b1" {
		t.Fatalf("actual observation merge wrong: %v", merged.ActualObservation)
	}
	if v, ok := merged.Dependencies["depA"]; !ok || v != "v1" {
		t.Fatalf("missing depA: %v, %v", merged.Dependencies, ok)
	}
	if v, ok := merged.Dependencies["depB"]; !ok || v != "v2" {
		t.Fatalf("missing depB: %v, %v", merged.Dependencies, ok)
	}
}
