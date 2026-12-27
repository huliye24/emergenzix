package historical

import "testing"

func TestKILDAPDA03CaptureSyntheticWorks(t *testing.T) {
	md1 := KILDAPDA03Metadata{WorkflowKind: "experiment", SourceClass: "synthetic", RecordID: "ex1", Version: "v1", Event: "run", Attempt: "success"}
	md2 := KILDAPDA03Metadata{WorkflowKind: "backtest", SourceClass: "synthetic", RecordID: "bt1", Version: "v1", Event: "run", Attempt: "success"}
	md3 := KILDAPDA03Metadata{WorkflowKind: "decide", SourceClass: "synthetic", RecordID: "dec1", Version: "v2", Event: "run", Attempt: "success"}
	if _, err := KILDAPDA03Capture(md1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := KILDAPDA03Capture(md2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := KILDAPDA03Capture(md3); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestKILDAPDA03CaptureDuplicateReplay(t *testing.T) {
	md := KILDAPDA03Metadata{WorkflowKind: "experiment", SourceClass: "synthetic", RecordID: "dup1", Version: "v1", Event: "run", Attempt: "success"}
	rec1, err1 := KILDAPDA03Capture(md)
	if err1 != nil {
		t.Fatalf("first capture err: %v", err1)
	}
	rec2, err2 := KILDAPDA03Capture(md)
	if err2 != nil {
		t.Fatalf("duplicate capture err: %v", err2)
	}
	if rec1.Timestamp != rec2.Timestamp {
		t.Fatalf("duplicate timestamps differ: %d vs %d", rec1.Timestamp, rec2.Timestamp)
	}
}

func TestKILDAPDA03CaptureConflictingReplay(t *testing.T) {
	md1 := KILDAPDA03Metadata{WorkflowKind: "experiment", SourceClass: "synthetic", RecordID: "conf1", Version: "v1", Event: "run", Attempt: "success"}
	md2 := KILDAPDA03Metadata{WorkflowKind: "experiment", SourceClass: "synthetic", RecordID: "conf1", Version: "v1", Event: "fail", Attempt: "asleep"}
	if _, err := KILDAPDA03Capture(md1); err != nil {
		t.Fatalf("first capture err: %v", err)
	}
	if _, err := KILDAPDA03Capture(md2); err == nil {
		t.Fatalf("expected conflict error, got nil")
	}
}

func TestKILDAPDA03CaptureFailedAttempt(t *testing.T) {
	md := KILDAPDA03Metadata{WorkflowKind: "experiment", SourceClass: "synthetic", RecordID: "fail1", Version: "v1", Event: "run", Attempt: "failed"}
	rec, err := KILDAPDA03Capture(md)
	if err != nil {
		t.Fatalf("capture err: %v", err)
	}
	if rec.Outcome != "failed" {
		t.Fatalf("expected outcome failed, got %s", rec.Outcome)
	}
}

func TestKILDAPDA03CaptureMissingEvidence(t *testing.T) {
	md := KILDAPDA03Metadata{WorkflowKind: "experiment", SourceClass: "synthetic", RecordID: "", Version: "v1", Event: "run", Attempt: "success"}
	if _, err := KILDAPDA03Capture(md); err == nil {
		t.Fatalf("expected missing field error, got nil")
	}
}

func TestKILDAPDA03CaptureMaliciousContent(t *testing.T) {
	md := KILDAPDA03Metadata{WorkflowKind: "experiment", SourceClass: "synthetic", RecordID: "mal1", Version: "v1", Event: "<script>alert(1)</script>", Attempt: "success"}
	if _, err := KILDAPDA03Capture(md); err == nil {
		t.Fatalf("expected malicious content error, got nil")
	}
}

func TestKILDAPDA03CaptureSourceClassPreservation(t *testing.T) {
	md := KILDAPDA03Metadata{WorkflowKind: "experiment", SourceClass: "real", RecordID: "real1", Version: "v1", Event: "run", Attempt: "success"}
	rec, err := KILDAPDA03Capture(md)
	if err != nil {
		t.Fatalf("capture err: %v", err)
	}
	if rec.SourceClass != "real" {
		t.Fatalf("source class mismatched: %s", rec.SourceClass)
	}
}
