package strategy

import "testing"

func TestKILAP08AcceptedAdd(t *testing.T) {
	h := KILAP08NewKILPoolRevisionHistory(2)
	tr := KILAP08Transition{
		OldRevision: "root",
		NewRevision: "hash1",
		Candidate:   "A",
		Evicted:     "",
		ExpectedCap: 2,
		ActualCap:   1,
		Outcome:     "accepted",
		EvidenceIDs: []string{"e1"},
	}
	if err := h.AddTransition(tr); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if len(h.PoolSnapshot()) != 1 {
		t.Errorf("pool size should be 1")
	}
}

func TestKILAP08CapacityOverflow(t *testing.T) {
	h := KILAP08NewKILPoolRevisionHistory(2)
	// first add A
	tr1 := KILAP08Transition{OldRevision: "root", NewRevision: "h1", Candidate: "A", Evicted: "", ExpectedCap: 2, ActualCap: 1, Outcome: "accepted", EvidenceIDs: []string{"e1"}}
	if err := h.AddTransition(tr1); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	// second add B
	tr2 := KILAP08Transition{OldRevision: "h1", NewRevision: "h2", Candidate: "B", Evicted: "", ExpectedCap: 2, ActualCap: 2, Outcome: "accepted", EvidenceIDs: []string{"e2"}}
	if err := h.AddTransition(tr2); err != nil {
		t.Fatalf("setup failed: %v", err)
	}
	// third add C should overflow
	tr3 := KILAP08Transition{OldRevision: "h2", NewRevision: "h3", Candidate: "C", Evicted: "", ExpectedCap: 2, ActualCap: 3, Outcome: "accepted", EvidenceIDs: []string{"e3"}}
	if err := h.AddTransition(tr3); err == nil {
		t.Fatalf("expected overflow error, got nil")
	}
}

func TestKILAP08AddWithEviction(t *testing.T) {
	h := KILAP08NewKILPoolRevisionHistory(2)
	// add A, B
	tr1 := KILAP08Transition{OldRevision: "root", NewRevision: "h1", Candidate: "A", Evicted: "", ExpectedCap: 2, ActualCap: 1, Outcome: "accepted", EvidenceIDs: []string{"e1"}}
	tr2 := KILAP08Transition{OldRevision: "h1", NewRevision: "h2", Candidate: "B", Evicted: "", ExpectedCap: 2, ActualCap: 2, Outcome: "accepted", EvidenceIDs: []string{"e2"}}
	_ = h.AddTransition(tr1)
	_ = h.AddTransition(tr2)
	// add C evict B
	aCandidateC := KILAP08Transition{OldRevision: "h2", NewRevision: "h3", Candidate: "C", Evicted: "B", ExpectedCap: 2, ActualCap: 2, Outcome: "accepted", EvidenceIDs: []string{"e3"}}
	if err := h.AddTransition(aCandidateC); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	pool := h.PoolSnapshot()
	if len(pool) != 2 || (KILAP08containsStr(pool, "A") && !KILAP08containsStr(pool, "C")) {
		t.Errorf("pool contents incorrect: %v", pool)
	}
}

func TestKILAP08DuplicateCandidate(t *testing.T) {
	h := KILAP08NewKILPoolRevisionHistory(3)
	tr1 := KILAP08Transition{OldRevision: "root", NewRevision: "h1", Candidate: "X", Evicted: "", ExpectedCap: 3, ActualCap: 1, Outcome: "accepted", EvidenceIDs: []string{"e1"}}
	_ = h.AddTransition(tr1)
	tr2 := KILAP08Transition{OldRevision: "h1", NewRevision: "h2", Candidate: "X", Evicted: "", ExpectedCap: 3, ActualCap: 2, Outcome: "accepted", EvidenceIDs: []string{"e2"}}
	if err := h.AddTransition(tr2); err == nil {
		t.Fatalf("expected duplicate candidate error, got nil")
	}
}

func TestKILAP08Rollback(t *testing.T) {
	h := KILAP08NewKILPoolRevisionHistory(2)
	tr1 := KILAP08Transition{OldRevision: "root", NewRevision: "h1", Candidate: "A", Evicted: "", ExpectedCap: 2, ActualCap: 1, Outcome: "accepted", EvidenceIDs: []string{"e1"}}
	_ = h.AddTransition(tr1)
	// rollback
	tr2 := KILAP08Transition{OldRevision: "h1", NewRevision: "h2", Candidate: "", Evicted: "", ExpectedCap: 2, ActualCap: 0, Outcome: "rollback", EvidenceIDs: []string{}}
	if err := h.AddTransition(tr2); err != nil {
		t.Fatalf("rollback failed: %v", err)
	}
	if len(h.PoolSnapshot()) != 0 {
		t.Errorf("pool should be empty after rollback")
	}
}

func TestKILAP08StaleParent(t *testing.T) {
	h := KILAP08NewKILPoolRevisionHistory(2)
	tr1 := KILAP08Transition{OldRevision: "root", NewRevision: "h1", Candidate: "A", Evicted: "", ExpectedCap: 2, ActualCap: 1, Outcome: "accepted", EvidenceIDs: []string{"e1"}}
	_ = h.AddTransition(tr1)
	// stale parent try with wrong old
	tr2 := KILAP08Transition{OldRevision: "wrong", NewRevision: "h2", Candidate: "B", Evicted: "", ExpectedCap: 2, ActualCap: 2, Outcome: "accepted", EvidenceIDs: []string{"e2"}}
	if err := h.AddTransition(tr2); err == nil {
		t.Fatalf("expected parent mismatch error, got nil")
	}
}

func KILAP08containsStr(slice []string, val string) bool {
	for _, s := range slice {
		if s == val {
			return true
		}
	}
	return false
}
