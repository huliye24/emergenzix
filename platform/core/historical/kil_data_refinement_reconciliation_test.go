package historical

import "testing"

func TestKILDA05ReconcileVariousCases(t *testing.T) {
	raw := []KILDA05Raw{{ID: "row1", Data: "A", Source: "raw"},
		{ID: "row2", Data: "B", Source: "raw"},
		{ID: "row3", Data: "C", Source: "raw"}}
	receipts := []KILDA05Receipt{{ID: "row1", Data: "A", Reason: "", Source: "transformed"},
		{ID: "row2", Data: "X", Reason: "converted", Source: "transformed"},
		{ID: "row3", Data: "C", Reason: "quarantine", Source: "transformed"},
		{ID: "row4", Data: "D", Reason: "", Source: "transformed"},
		{ID: "row2", Data: "Y", Reason: "dup", Source: "transformed"}}
	res := KILDA05Reconcile(raw, receipts)
	// Verify retention
	if d, ok := res["row1"]; !ok || d.Status != KILDA05DispositionRetained {
		t.Fatalf("row1 expected Retained got %#v", d)
	}
	// Verify duplicate receipt leads to Duplicate status
	if d, ok := res["row2"]; !ok || d.Status != KILDA05DispositionDuplicate {
		t.Fatalf("row2 expected Duplicate due to second receipt got %#v", d)
	}
	// Verify quarantine
	if d, ok := res["row3"]; !ok || d.Status != KILDA05DispositionQuarantined || d.Reason != "quarantine" {
		t.Fatalf("row3 expected Quarantined got %#v", d)
	}
	// Verify unknown for receipt with no raw
	if d, ok := res["row4"]; !ok || d.Status != KILDA05DispositionUnknown {
		t.Fatalf("row4 expected Unknown got %#v", d)
	}
	if len(res) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(res))
	}
}
