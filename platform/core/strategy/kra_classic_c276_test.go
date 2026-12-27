package strategy

import (
	"testing"
)

func TestComputeC276Metrics(t *testing.T) {
	expected := 6.0
	got := ComputeC276Metrics(1, 2, 3)
	if got != expected {
		t.Fatalf("expected %v got %v", expected, got)
	}
}

func TestStrategyRecordRegistration(t *testing.T) {
	lib := NewStrategyLibrary()
	rec := &StrategyLibraryRecord{ID: C276ID, Version: 1, State: StateResearch}
	if err := lib.Register(rec); err != nil {
		t.Fatalf("registration failed: %v", err)
	}
	if _, ok := lib.Get(C276ID, 1); !ok {
		t.Fatalf("record missing after registration")
	}
}

func TestDigestDeterministic(t *testing.T) {
	rec := &StrategyLibraryRecord{ID: C276ID, Version: 1, Family: "f1"}
	d1, err := rec.ComputeDigest()
	if err != nil {
		t.Fatalf("hash err: %v", err)
	}
	recCopy := *rec
	d2, err := recCopy.ComputeDigest()
	if err != nil {
		t.Fatalf("hash err: %v", err)
	}
	if d1 != d2 {
		t.Fatalf("hashes differ: %s vs %s", d1, d2)
	}
	recCopy.Family = "f2"
	d3, _ := recCopy.ComputeDigest()
	if d3 == d1 {
		t.Fatalf("hash should change when family changes")
	}
}
