package strategy

import "testing"

func TestKILMDP09KernelRevisionAudit_Audit(t *testing.T) {
	k := &KILMDP09KernelRevisionAudit{}

	// Unknown due to empty evidence
	if res := k.Audit("v1", "v2", []KILMDP09Evidence{}); res != KILMDP09AuditUnknown {
		t.Fatalf("expected UNKNOWN with no evidence, got %s", res)
	}

	// Compatible when all evidence matches currRev
	evidences := []KILMDP09Evidence{{Round: 1, Kernel: "v2", Action: "act", Count: 3}}
	if res := k.Audit("v1", "v2", evidences); res != KILMDP09AuditCompatible {
		t.Fatalf("expected COMPATIBLE, got %s", res)
	}

	// Incompatible when any evidence mismatch
	evidences = []KILMDP09Evidence{{Round: 1, Kernel: "v1", Action: "act", Count: 3}}
	if res := k.Audit("v1", "v2", evidences); res != KILMDP09AuditIncompatible {
		t.Fatalf("expected INCOMPATIBLE, got %s", res)
	}
}

func TestKILMDP09VerifyKernelRevisions(t *testing.T) {
	// Group multiple rounds
	evidences := []KILMDP09Evidence{
		{Round: 1, Kernel: "v2", Action: "a", Count: 1},
		{Round: 1, Kernel: "v2", Action: "b", Count: 2},
		{Round: 2, Kernel: "v1", Action: "c", Count: 3},
	}

	results := KILMDP09VerifyKernelRevisions("v1", "v2", evidences)

	if res, ok := results[1]; !ok || res != KILMDP09AuditCompatible {
		t.Fatalf("round 1 expected COMPATIBLE, got %v", res)
	}
	if res, ok := results[2]; !ok || res != KILMDP09AuditIncompatible {
		t.Fatalf("round 2 expected INCOMPATIBLE, got %v", res)
	}
}
