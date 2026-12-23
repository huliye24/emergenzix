package ktb

import "testing"

func TestKILFlipEvidence(t *testing.T) {
	e := NewKILFlipEvidence()
	// synthetic observations
	e.Record("keyA", "run1", true, nil)          // pass
	e.Record("keyA", "run2", false, nil)         // fail fingerprint "keyA"
	e.Record("keyB", "run1", false, someError()) // invalid
	e.Record("keyC", "run1", true, nil)          // pass
	e.Record("keyA", "run2", false, nil)         // duplicate runID, ignored
	if e.Pass != 2 {
		t.Fatalf("expected Pass==2 got %d", e.Pass)
	}
	if e.Fail != 1 {
		t.Fatalf("expected Fail==1 got %d", e.Fail)
	}
	if e.Invalid != 1 {
		t.Fatalf("expected Invalid==1 got %d", e.Invalid)
	}
	failures := e.Failures()
	if len(failures) != 1 || failures[0] != "keyA" {
		t.Fatalf("expected failures[%q], got %+v", "keyA", failures)
	}
}

func someError() error { return &someErr{} }

type someErr struct{}

func (e *someErr) Error() string { return "err" }
