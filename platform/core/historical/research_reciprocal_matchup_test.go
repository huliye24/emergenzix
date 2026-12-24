package historical

import (
	"math"
	"testing"
)

// helper to create evidence key consistently
func newEvidence(id1, id2 string, vers1, vers2 string, metric float64) MatchupEvidence {
	return MatchupEvidence{
		MatchupID:    "mx1",
		LeftID:       id1,
		RightID:      id2,
		LeftVersion:  vers1,
		RightVersion: vers2,
		World:        "w1",
		Seed:         "s1",
		Cost:         "c1",
		Contract:     "ctr1",
		Calendar:     "cal1",
		Orientation:  "LR",
		Metric:       metric,
	}
}

func TestH194_AuditCorrectReciprocal(t *testing.T) {
	e1 := newEvidence("A", "B", "v1", "v1", 10.0)
	e2 := newEvidence("B", "A", "v1", "v1", -10.0)
	if err := auditReciprocalKeys([]MatchupEvidence{e1, e2}, 1e-9); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestH194_AuditDuplicateEntry(t *testing.T) {
	e1 := newEvidence("A", "B", "v1", "v1", 5.0)
	e2 := newEvidence("A", "B", "v1", "v1", 5.0)
	if err := auditReciprocalKeys([]MatchupEvidence{e1, e2}, 1e-9); err == nil {
		t.Fatalf("expected error for duplicate, got nil")
	}
}

func TestH194_AuditMissingReciprocal(t *testing.T) {
	e1 := newEvidence("A", "B", "v1", "v1", 5.0)
	if err := auditReciprocalKeys([]MatchupEvidence{e1}, 1e-9); err == nil {
		t.Fatalf("expected error for missing reciprocal, got nil")
	}
}

func TestH194_AuditSwappedVersions(t *testing.T) {
	e1 := newEvidence("A", "B", "v1", "v2", 5.0)
	e2 := newEvidence("B", "A", "v2", "v1", -5.0)
	if err := auditReciprocalKeys([]MatchupEvidence{e1, e2}, 1e-9); err != nil {
		t.Fatalf("expected nil error for swapped versions symmetric, got %v", err)
	}
	// Now mismatch: wrong version pairing
	e3 := newEvidence("A", "B", "v1", "v2", 5.0)
	if err := auditReciprocalKeys([]MatchupEvidence{e3}, 1e-9); err == nil {
		t.Fatalf("expected error for mismatched versions, got nil")
	}
}

func TestH194_AuditMetricNonFinite(t *testing.T) {
	e1 := newEvidence("A", "B", "v1", "v1", math.NaN())
	e2 := newEvidence("B", "A", "v1", "v1", -math.NaN())
	if err := auditReciprocalKeys([]MatchupEvidence{e1, e2}, 1e-9); err == nil {
		t.Fatalf("expected error for NaN metrics, got nil")
	}
	e3 := newEvidence("A", "B", "v1", "v1", math.Inf(1))
	e4 := newEvidence("B", "A", "v1", "v1", -math.Inf(1))
	if err := auditReciprocalKeys([]MatchupEvidence{e3, e4}, 1e-9); err == nil {
		t.Fatalf("expected error for Inf metrics, got nil")
	}
}

func TestH194_AuditMetricResidual(t *testing.T) {
	e1 := newEvidence("A", "B", "v1", "v1", 10.0)
	e2 := newEvidence("B", "A", "v1", "v1", -9.99999999)
	if err := auditReciprocalKeys([]MatchupEvidence{e1, e2}, 1e-7); err != nil {
		t.Fatalf("expected nil inside tolerance, got %v", err)
	}
	if err := auditReciprocalKeys([]MatchupEvidence{e1, e2}, 1e-8); err == nil {
		t.Fatalf("expected error outside tolerance, got nil")
	}
}

func TestH194_AuditNoMutation(t *testing.T) {
	e1 := newEvidence("A", "B", "v1", "v1", 10.0)
	e2 := newEvidence("B", "A", "v1", "v1", -10.0)
	original := []MatchupEvidence{e1, e2}
	_ = auditReciprocalKeys(original, 1e-9)
	if original[0].Metric != 10.0 {
		t.Fatalf("input mutated")
	}
}

func TestH194_AuditOrderInvariance(t *testing.T) {
	e1 := newEvidence("A", "B", "v1", "v1", 10.0)
	e2 := newEvidence("B", "A", "v1", "v1", -10.0)
	e3 := newEvidence("C", "D", "v1", "v1", 5.0)
	e4 := newEvidence("D", "C", "v1", "v1", -5.0)
	// Mixed order
	if err := auditReciprocalKeys([]MatchupEvidence{e3, e1, e4, e2}, 1e-9); err != nil {
		t.Fatalf("order invariance failed: %v", err)
	}
}

func TestH194_AuditDifferingMetadata(t *testing.T) {
	// same IDs but different seed -> should error
	e1 := newEvidence("A", "B", "v1", "v1", 10.0)
	e2 := newEvidence("B", "A", "v1", "v1", -10.0)
	e2.Seed = "other"
	if err := auditReciprocalKeys([]MatchupEvidence{e1, e2}, 1e-9); err == nil {
		t.Fatalf("expected error for differing seed, got nil")
	}
}

func TestReciprocalArms(t *testing.T) {
	a := ReciprocalArm{"a", newEvidence("a", "b", "v", "w", 1)}
	b := ReciprocalArm{"b", newEvidence("b", "a", "w", "v", -1)}
	b.Orientation = "RL"
	check := func(b ReciprocalArm) ReciprocalAudit {
		r, e := ReciprocalMatchups([]ReciprocalArm{b, a}, true, 0)
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	if len(check(b).Complete) != 1 || len(check(a).Duplicate) != 1 {
		t.Fatal("pair")
	}
	if _, e := ReciprocalMatchups([]ReciprocalArm{a, b}, false, 0); e == nil {
		t.Fatal("undeclared")
	}
	b.Metric = 2
	if len(check(b).Conflict) != 1 {
		t.Fatal("sum")
	}
	b.Seed = "other"
	if len(check(b).Mismatched) != 1 {
		t.Fatal("seed")
	}
}
