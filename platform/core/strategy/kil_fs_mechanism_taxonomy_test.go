package strategy

import "testing"

func TestKILFS06ValidMechanism(t *testing.T) {
	h, err := KILFS06NewMechanism([]string{"trend", "momentum"}, "FE14", "v1", []string{"sourceA"}, []string{"evidence1"}, KILFS06ConfidenceKnown)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedID := "momentum-trend@fe14:v1"
	if h.ID != expectedID {
		t.Fatalf("expected ID %s, got %s", expectedID, h.ID)
	}
}

func TestKILFS06RepeatedLabels(t *testing.T) {
	if _, err := KILFS06NewMechanism([]string{"trend", "trend"}, "FE14", "v1", nil, []string{"evidence"}, KILFS06ConfidenceKnown); err == nil {
		t.Fatalf("expected error for duplicate labels, got nil")
	}
}

func TestKILFS06InvalidLabel(t *testing.T) {
	if _, err := KILFS06NewMechanism([]string{"foo"}, "FE14", "v1", nil, []string{"evidence"}, KILFS06ConfidenceKnown); err == nil {
		t.Fatalf("expected error for invalid label, got nil")
	}
}

func TestKILFS06MissingEvidence(t *testing.T) {
	if _, err := KILFS06NewMechanism([]string{"trend"}, "FE14", "v1", nil, nil, KILFS06ConfidenceKnown); err == nil {
		t.Fatalf("expected error for missing evidence, got nil")
	}
}

func TestKILFS06UnknownConfidence(t *testing.T) {
	h, err := KILFS06NewMechanism([]string{"trend"}, "FE14", "v1", nil, []string{"evidence"}, KILFS06ConfidenceUnknown)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h.Confidence != KILFS06ConfidenceUnknown {
		t.Fatalf("expected confidence unknown, got %s", h.Confidence)
	}
}

func TestKILFS06DeterministicID(t *testing.T) {
	h1, err := KILFS06NewMechanism([]string{"momentum", "trend"}, "FE14", "v1", nil, []string{"evidence"}, KILFS06ConfidenceKnown)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	h2, err := KILFS06NewMechanism([]string{"trend", "momentum"}, "FE14", "v1", nil, []string{"evidence"}, KILFS06ConfidenceKnown)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if h1.ID != h2.ID {
		t.Fatalf("expected deterministic ID, got %s vs %s", h1.ID, h2.ID)
	}
}

func TestKILFS06ConflictingSource(t *testing.T) {
	h1, err := KILFS06NewMechanism([]string{"trend"}, "SOURCEA", "v1", nil, []string{"evidence"}, KILFS06ConfidenceKnown)
	if err != nil {
		t.Fatalf("err1 %v", err)
	}
	h2, err := KILFS06NewMechanism([]string{"trend"}, "SOURCEB", "v1", nil, []string{"evidence"}, KILFS06ConfidenceKnown)
	if err != nil {
		t.Fatalf("err2 %v", err)
	}
	if h1.ID == h2.ID {
		t.Fatalf("IDs should differ for different sources")
	}
}

func TestKILFS06VersionDrift(t *testing.T) {
	h1, err := KILFS06NewMechanism([]string{"trend"}, "FE14", "v1", nil, []string{"evidence"}, KILFS06ConfidenceKnown)
	if err != nil {
		t.Fatalf("err1 %v", err)
	}
	h2, err := KILFS06NewMechanism([]string{"trend"}, "FE14", "v2", nil, []string{"evidence"}, KILFS06ConfidenceKnown)
	if err != nil {
		t.Fatalf("err2 %v", err)
	}
	if h1.ID == h2.ID {
		t.Fatalf("IDs should differ for different versions")
	}
}
