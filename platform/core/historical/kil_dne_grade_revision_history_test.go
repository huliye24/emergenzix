package historical

import "testing"

// testEvidence is a minimal synthetic evidence type used by the test
// suite. It supports an optional ParentID field for future‑referencing
// checks.
type KILDNEDN08testEvidence struct {
	ParentID string
	Data     string
}

func TestKILDNEDN08GradeRevisionChain(t *testing.T) {
	// C → A → S is valid.
	revC, err := KILDNEDN08NewRevision(nil, KILDNEDN08GradeC, KILDNEDN08testEvidence{Data: "c data"})
	if err != nil {
		t.Fatalf("expected first revision to succeed, got %v", err)
	}
	if revC.KILDNEDN08Grade != KILDNEDN08GradeC {
		t.Fatalf("expected grade C, got %v", revC.KILDNEDN08Grade)
	}

	revA, err := KILDNEDN08NewRevision(revC, KILDNEDN08GradeA, KILDNEDN08testEvidence{ParentID: revC.ID, Data: "a data"})
	if err != nil {
		t.Fatalf("expected A transition to succeed, got %v", err)
	}
	if revA.KILDNEDN08Grade != KILDNEDN08GradeA {
		t.Fatalf("expected grade A, got %v", revA.KILDNEDN08Grade)
	}

	revS, err := KILDNEDN08NewRevision(revA, KILDNEDN08GradeS, KILDNEDN08testEvidence{ParentID: revA.ID, Data: "s data"})
	if err != nil {
		t.Fatalf("expected S transition to succeed, got %v", err)
	}
	if revS.KILDNEDN08Grade != KILDNEDN08GradeS {
		t.Fatalf("expected grade S, got %v", revS.KILDNEDN08Grade)
	}
}

func TestKILDNEDN08InvalidTransitions(t *testing.T) {
	revC, _ := KILDNEDN08NewRevision(nil, KILDNEDN08GradeC, KILDNEDN08testEvidence{Data: "c"})
	if _, err := KILDNEDN08NewRevision(revC, KILDNEDN08GradeS, KILDNEDN08testEvidence{ParentID: revC.ID, Data: "s"}); err == nil {
		t.Fatalf("expected C→S to be invalid")
	}
}

func TestKILDNEDN08DowngradeAndStaleContext(t *testing.T) {
	revC, _ := KILDNEDN08NewRevision(nil, KILDNEDN08GradeC, KILDNEDN08testEvidence{Data: "c"})
	revA, _ := KILDNEDN08NewRevision(revC, KILDNEDN08GradeA, KILDNEDN08testEvidence{ParentID: revC.ID, Data: "a"})
	revS, _ := KILDNEDN08NewRevision(revA, KILDNEDN08GradeS, KILDNEDN08testEvidence{ParentID: revA.ID, Data: "s"})
	if _, err := KILDNEDN08NewRevision(revS, KILDNEDN08GradeD, KILDNEDN08testEvidence{ParentID: revS.ID, Data: "d"}); err != nil {
		t.Fatalf("expected S→D downgrade to succeed: %v", err)
	}
	if _, err := KILDNEDN08NewRevision(revA, KILDNEDN08GradeB, KILDNEDN08testEvidence{ParentID: revA.ID, Data: "b"}); err != nil {
		t.Fatalf("expected A→B stale context to succeed: %v", err)
	}
}

func TestKILDNEDN08DuplicateEvidence(t *testing.T) {
	revC, _ := KILDNEDN08NewRevision(nil, KILDNEDN08GradeC, KILDNEDN08testEvidence{Data: "c"})
	if _, err := KILDNEDN08NewRevision(revC, KILDNEDN08GradeA, KILDNEDN08testEvidence{ParentID: revC.ID, Data: "c"}); err == nil {
		t.Fatalf("expected duplicate evidence to be rejected")
	}
}

func TestKILDNEDN08MissingParent(t *testing.T) {
	if _, err := KILDNEDN08NewRevision(nil, KILDNEDN08GradeA, KILDNEDN08testEvidence{Data: "a"}); err == nil {
		t.Fatalf("expected missing parent error for A grade")
	}
}

func TestKILDNEDN08FutureEvidence(t *testing.T) {
	revC, _ := KILDNEDN08NewRevision(nil, KILDNEDN08GradeC, KILDNEDN08testEvidence{Data: "c"})
	// referencing unknown parent
	if _, err := KILDNEDN08NewRevision(revC, KILDNEDN08GradeA, KILDNEDN08testEvidence{ParentID: "unknown", Data: "a"}); err == nil {
		t.Fatalf("expected future evidence error")
	}
}
