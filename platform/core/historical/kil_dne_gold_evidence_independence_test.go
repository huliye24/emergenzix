package historical

import "testing"

func TestKILDNEDN07EvidenceHashAndValidation(t *testing.T) {
	src, rev, ts := "sourceA", "reviewerB", "2026-12-26T12:00:00Z"
	e := KILDNEDN07NewKILDNEDN07Evidence(src, rev, ts)
	if e.Source != src || e.Reviewer != rev || e.Timestamp != ts {
		t.Fatalf("unexpected fields: %+v", e)
	}
	// Correct hash should match computed value
	expectedHash := KILDNEDN07ComputeEvidenceHash(src, rev, ts)
	if e.Hash != expectedHash {
		t.Fatalf("hash mismatch: got %s expected %s", e.Hash, expectedHash)
	}

	if err := e.Validate(); err != nil {
		t.Fatalf("validation failed for correct evidence: %v", err)
	}
}

func TestKILDNEDN07EvidenceValidationFailure(t *testing.T) {
	// Tamper with hash
	e := KILDNEDN07Evidence{Hash: "bad", Source: "x", Reviewer: "y", Timestamp: "t"}
	if err := e.Validate(); err == nil {
		t.Fatalf("expected validation error for bad hash")
	}

	// Missing field
	e2 := KILDNEDN07Evidence{Hash: "", Source: "x", Reviewer: "y", Timestamp: "t"}
	if err := e2.Validate(); err == nil {
		t.Fatalf("expected validation error for missing hash")
	}
}

func TestKILDNEDN07EvaluationIndependent(t *testing.T) {
	e := KILDNEDN07NewKILDNEDN07Evidence("source", "reviewer", "ts")
	eval := KILDNEDN07EvaluateEvidence(e)
	if !eval.Verdict {
		t.Fatalf("expected verdict true but got false: %s", eval.Note)
	}
}

func TestKILDNEDN07EvaluationNotIndependent(t *testing.T) {
	e := KILDNEDN07NewKILDNEDN07Evidence("same", "same", "ts")
	eval := KILDNEDN07EvaluateEvidence(e)
	if eval.Verdict {
		t.Fatalf("expected verdict false for identical source/reviewer")
	}
	if eval.Note != "source and reviewer are identical" {
		t.Fatalf("unexpected note: %s", eval.Note)
	}
}

func TestKILDNEDN07EvaluationInvalidEntity(t *testing.T) {
	// Hash invalid
	e := KILDNEDN07Evidence{Hash: "bad", Source: "x", Reviewer: "y", Timestamp: "t"}
	eval := KILDNEDN07EvaluateEvidence(e)
	if eval.Verdict {
		t.Fatalf("expected verdict false for bad hash")
	}
	if eval.Note != "hash mismatch" {
		t.Fatalf("unexpected note for bad hash: %s", eval.Note)
	}
}
