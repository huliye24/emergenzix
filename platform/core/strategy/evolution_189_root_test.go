package strategy

import "testing"

func TestEvolution189C1_RegisterSuccess(t *testing.T) {
	parent := &Evolution189Strategy{ID: "p1", ResearchMotivation: "alpha"}
	child := &Evolution189Strategy{ID: "c1", ResearchMotivation: "alpha"}
	family := &Evolution189C1{Parent: parent, Children: []*Evolution189Strategy{child}}
	if err := family.Register(); err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
}

func TestEvolution189C1_RegisterFailurePerformance(t *testing.T) {
	parent := &Evolution189Strategy{ID: "p1", ResearchMotivation: "alpha"}
	child := &Evolution189Strategy{ID: "c1", ResearchMotivation: "alpha", Performance: 0.5}
	family := &Evolution189C1{Parent: parent, Children: []*Evolution189Strategy{child}}
	if err := family.Register(); err == nil {
		t.Fatalf("expected error due to inherited performance, got nil")
	}
}

func TestEvolution189C1_RegisterFailureResearchMismatch(t *testing.T) {
	parent := &Evolution189Strategy{ID: "p1", ResearchMotivation: "alpha"}
	child := &Evolution189Strategy{ID: "c1", ResearchMotivation: "beta"}
	family := &Evolution189C1{Parent: parent, Children: []*Evolution189Strategy{child}}
	if err := family.Register(); err == nil {
		t.Fatalf("expected error due to research mismatch, got nil")
	}
}

func TestIsAllowedChild(t *testing.T) {
	parent := &Evolution189Strategy{ResearchMotivation: "alpha"}
	validChild := &Evolution189Strategy{ResearchMotivation: "alpha"}
	invalidChild := &Evolution189Strategy{ResearchMotivation: "alpha", Risk: 1.0}
	if !IsAllowedChild(parent, validChild) {
		t.Fatalf("expected child to be allowed")
	}
	if IsAllowedChild(parent, invalidChild) {
		t.Fatalf("expected child to be rejected due to risk")
	}
}
