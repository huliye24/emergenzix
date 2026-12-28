package strategy

import "testing"

func TestKILFE16Audit(t *testing.T) {
	audit := KILFE16NewAudit()
	trials := []KILFE16Trial{
		{ID: "t1", Hypothesis: "h1", SealedSetID: "s1", EvidenceHash: "e1"},
		{ID: "t2", Hypothesis: "h2", SealedSetID: "s2", EvidenceHash: "e2"},
		{ID: "t3", Hypothesis: "h3", SealedSetID: "s3", EvidenceHash: "e3"},
	}
	for _, tr := range trials {
		if err := audit.RegisterTrial(tr); err != nil {
			t.Fatalf("failed to register %s: %v", tr.ID, err)
		}
	}

	// duplicate
	if err := audit.RegisterTrial(trials[0]); err != KILFE16ErrDuplicate {
		t.Fatalf("expected duplicate error")
	}

	// over budget attempts
	extra := []KILFE16Trial{{ID: "t4", Hypothesis: "h1", SealedSetID: "s4", EvidenceHash: "e4"}, {ID: "t5", Hypothesis: "h2", SealedSetID: "s5", EvidenceHash: "e5"}, {ID: "t6", Hypothesis: "h3", SealedSetID: "s6", EvidenceHash: "e6"}}
	for _, tr := range extra {
		err := audit.RegisterTrial(tr)
		if tr.ID == "t6" { // last one should exceed attempts
			if err != KILFE16ErrOverBudget {
				t.Fatalf("expected over budget on %s", tr.ID)
			}
			break
		} else if err != nil {
			t.Fatalf("unexpected error on %s", tr.ID)
		}
	}

	res := audit.Compute()
	if res.Attempts != 4 {
		t.Fatalf("expected 4 attempts got %d", res.Attempts)
	}
	if res.Hypotheses != 3 {
		t.Fatalf("expected 3 hypotheses got %d", res.Hypotheses)
	}
	if res.AuditHash == "" {
		t.Fatalf("empty audit hash")
	}
}
