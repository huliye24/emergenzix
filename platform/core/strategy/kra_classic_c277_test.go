package strategy

import (
	"strings"
	"testing"
)

func TestC277Lifecycle(t *testing.T) {
	c := NewC277()
	id := "C277-Test"
	ver := 1

	if err := c.Register(id, ver); err != nil {
		t.Fatalf("register error: %v", err)
	}
	// duplicate register should error
	if err := c.Register(id, ver); err == nil {
		t.Fatalf("expected duplicate register error")
	}

	hash := strings.Repeat("a", 64)
	histRec := EvidenceRecord{Kind: EvidenceHistorical, RunID: "run1", ArtifactPath: "/path/hist", Hash: hash}
	if err := c.AddEvidence(id, ver, histRec); err != nil {
		t.Fatalf("add hist evidence failed: %v", err)
	}

	// promote to historical
	if err := c.Promote(id, ver, StateHistorical, false); err != nil {
		t.Fatalf("promote historical failed: %v", err)
	}

	// try promote to paper without paper evidence should error
	if err := c.Promote(id, ver, StatePaper, false); err == nil {
		t.Fatalf("expected promotion to paper without paper evidence to fail")
	}

	paperRec := EvidenceRecord{Kind: EvidencePaper, RunID: "run2", ArtifactPath: "/path/paper", Hash: hash}
	if err := c.AddEvidence(id, ver, paperRec); err != nil {
		t.Fatalf("add paper evidence failed: %v", err)
	}

	if err := c.Promote(id, ver, StatePaper, false); err != nil {
		t.Fatalf("promote paper failed: %v", err)
	}

	// get evidence
	ev, ok := c.Get(id, ver)
	if !ok {
		t.Fatalf("get evidence failed")
	}
	if ev.State != StatePaper {
		t.Fatalf("unexpected state got %v", ev.State)
	}
	if len(ev.Records) != 2 {
		t.Fatalf("expected 2 records")
	}
}
