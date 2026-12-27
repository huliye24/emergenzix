package historical

import (
	"testing"
)

func TestKILDNEDN19Kildnedn19EvidenceCreation(t *testing.T) {
	// valid creation
	e, err := NewKILDNEDN19Evidence("KIL-ID-1057-DEC1", "Decision One", "Tested with X")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, want := e.ID, "KIL-ID-1057-DEC1"; got != want {
		t.Fatalf("expected ID %q, got %q", want, got)
	}
	if got, want := e.Label, "Decision One"; got != want {
		t.Fatalf("expected Label %q, got %q", want, got)
	}

	// invalid id pattern
	_, err = NewKILDNEDN19Evidence("INVALID-123", "Label", "Narrative")
	if err == nil {
		t.Fatalf("expected error for invalid ID, got nil")
	}
}

func TestKILDNEDN19ExampleAlternative(t *testing.T) {
	evidence, _ := NewKILDNEDN19Evidence("KIL-ID-1057-ALT", "Alternative", "Reason")
	op, err := NewKILDNEDN19ExampleAlternative("opt1", evidence)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Copy should produce a distinct but equal object
	copy := op.Copy()
	if !op.Equals(copy) {
		t.Fatalf("copy not equal to original")
	}

	// altering copy fields should not affect original
	copy.Description = "changed"
	copy.Evidence.Label = "changed"
	if op.Description == copy.Description {
		t.Fatalf("description should not be shared")
	}
	if op.Evidence.Label == copy.Evidence.Label {
		t.Fatalf("evidence label should not be shared")
	}
}
