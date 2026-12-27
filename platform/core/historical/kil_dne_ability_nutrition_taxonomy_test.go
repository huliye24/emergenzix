package historical

import (
	"strings"
	"testing"
)

// TestKILDNEDN13BasicConstruction verifies that a valid ability is created correctly.
func TestKILDNEDN13BasicConstruction(t *testing.T) {
	a, err := NewKILDNEDN13Ability("Fact", "primary:Fact", "synthetic:S", "TestTask", "TestSource", "TestRubric")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a.Skill != KILDNEDN13NutritionFact {
		t.Errorf("expected Skill Fact, got %v", a.Skill)
	}
	if !a.Primary {
		t.Errorf("expected Primary true, got false")
	}
	if a.KILDNEDN13EvidenceGrade != KILDNEDN13EvidenceS {
		t.Errorf("expected KILDNEDN13EvidenceS, got %v", a.KILDNEDN13EvidenceGrade)
	}
	if a.Synthetic != true {
		t.Errorf("expected Synthetic true for synthetic evidence")
	}
	if a.Quarantined {
		t.Errorf("expected not quarantined")
	}
	if a.ID == "" {
		t.Errorf("expected non‑empty ID")
	}
}

// TestKILDNEDN13EvidenceGradeDQuarantines verifies that evidence grade D marks the ability as quarantined.
func TestKILDNEDN13EvidenceGradeDQuarantines(t *testing.T) {
	a, err := NewKILDNEDN13Ability("Logic", "secondary:Logic", "synthetic:D", "Task2", "Source2", "Rubric2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !a.Quarantined {
		t.Errorf("expected Quarantined true for evidence grade D")
	}
}

// TestKILDNEDN13InvalidEvidenceGrade rejects unsupported grade.
func TestKILDNEDN13InvalidEvidenceGrade(t *testing.T) {
	_, err := NewKILDNEDN13Ability("Causal", "primary:Causal", "synthetic:X", "TaskX", "SourceX", "RubricX")
	if err == nil {
		t.Fatalf("expected error for unsupported evidence grade")
	}
}

// TestKILDNEDN13UnknownSkill ensures unknown skill is rejected.
func TestKILDNEDN13UnknownSkill(t *testing.T) {
	_, err := NewKILDNEDN13Ability("Unknown", "primary:Unknown", "synthetic:S", "TaskU", "SourceU", "RubricU")
	if err == nil {
		t.Fatalf("expected error for unknown skill")
	}
}

// TestKILDNEDN13MalformedTag rejects tags missing colon.
func TestKILDNEDN13MalformedTag(t *testing.T) {
	_, err := NewKILDNEDN13Ability("Fact", "primaryFact", "synthetic:S", "TaskM", "SourceM", "RubricM")
	if err == nil {
		t.Fatalf("expected error for malformed tag")
	}
}

// TestKILDNEDN13DeterministicID ensures identical data yields same ID.
func TestKILDNEDN13DeterministicID(t *testing.T) {
	a1, err := NewKILDNEDN13Ability("Experiential", "secondary:Experiential", "empirical:B", "T", "S", "R")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	a2, err := NewKILDNEDN13Ability("Experiential", "secondary:Experiential", "empirical:B", "T", "S", "R")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a1.ID != a2.ID {
		t.Fatalf("expected deterministic IDs to match, got %s vs %s", a1.ID, a2.ID)
	}
}

// TestKILDNEDN13DifferentID verifies distinct data yields different IDs.
func TestKILDNEDN13DifferentID(t *testing.T) {
	a1, err := NewKILDNEDN13Ability("Fact", "primary:Fact", "synthetic:S", "T1", "S1", "R1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	a2, err := NewKILDNEDN13Ability("Fact", "primary:Fact", "synthetic:S", "T2", "S2", "R2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if a1.ID == a2.ID {
		t.Fatalf("expected different IDs for different data")
	}
}

// TestKILDNEDN13MultipleAbilities verifies we can hold multiple abilities without partial success.
func TestKILDNEDN13MultipleAbilities(t *testing.T) {
	ops := []struct {
		skill    string
		tag      string
		evidence string
		task     string
		source   string
		rubric   string
	}{
		{"Engineering", "primary:Engineering", "synthetic:A", "T1", "S1", "R1"},
		{"Negative", "secondary:Negative", "synthetic:D", "T2", "S2", "R2"},
	}
	for _, op := range ops {
		a, err := NewKILDNEDN13Ability(op.skill, op.tag, op.evidence, op.task, op.source, op.rubric)
		if err != nil {
			t.Errorf("failed ability %v: %v", op, err)
			continue
		}
		if a == nil {
			t.Errorf("nil ability for %v", op)
		}
		if a.Quarantined != strings.Contains(strings.ToUpper(op.evidence), "D") {
			t.Errorf("quarantine flag mismatch for %v", op)
		}
	}
}
