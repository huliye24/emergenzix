package strategy

import "testing"

func TestWatch148CauseMatrixBasics(t *testing.T) {
	m := NewWatch148CauseMatrix()
	// Initially no evidence
	if m.HasEvidence(CauseRetention) {
		t.Fatalf("expected no evidence for Retention initially")
	}
	// Add evidence for each cause
	for i := Cause(0); i < CauseCount; i++ {
		m.Update(i, true, false, true)
	}
	// Verify flags
	for i := Cause(0); i < CauseCount; i++ {
		f := m[i]
		if !f.Evidence {
			t.Fatalf("expected evidence set for %s", i.String())
		}
		if f.CounterEvidence {
			t.Fatalf("expected counter evidence false for %s", i.String())
		}
		if !f.Supplement {
			t.Fatalf("expected supplement true for %s", i.String())
		}
	}
	// Test FirstCauseWithEvidence
	c, ok := m.FirstCauseWithEvidence()
	if !ok || c != CauseRetention {
		t.Fatalf("expected first cause with evidence to be %s, got %s", CauseRetention.String(), c.String())
	}
	// Test String output no panic
	_ = m.String()
}

func TestWatch148CauseMatrixEmpty(t *testing.T) {
	m := NewWatch148CauseMatrix()
	_, ok := m.FirstCauseWithEvidence()
	if ok {
		t.Fatalf("expected no cause with evidence in empty matrix")
	}
}
