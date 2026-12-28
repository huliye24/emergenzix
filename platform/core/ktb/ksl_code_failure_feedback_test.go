package ktb

import "testing"

func TestKSLCodeFailureFeedbackGrouping(t *testing.T) {
	KSLCodeFailureresetStateForTest()

	// Base record – same task, two attempts.
	r1 := KSLCodeFailureRecord{TaskID: "T1", Attempt: 1, Tree: "tree1", Module: "modA", Class: KSLCodeFailureCompile, CheckID: "chk1", ReceiptValid: true, Outcome: "fail"}
	r2 := KSLCodeFailureRecord{TaskID: "T1", Attempt: 2, Tree: "tree1", Module: "modA", Class: KSLCodeFailureCompile, CheckID: "chk1", ReceiptValid: true, Outcome: "fail"}
	// Another task, same group.
	r3 := KSLCodeFailureRecord{TaskID: "T2", Attempt: 1, Tree: "tree1", Module: "modA", Class: KSLCodeFailureCompile, CheckID: "chk1", ReceiptValid: true, Outcome: "fail"}
	// Different group.
	r4 := KSLCodeFailureRecord{TaskID: "T3", Attempt: 1, Tree: "tree1", Module: "modB", Class: TestKSLCodeFailure, CheckID: "chk2", ReceiptValid: true, Outcome: "fail"}
	// Contradictory duplicate – same identity but different Module.
	r5 := KSLCodeFailureRecord{TaskID: "T1", Attempt: 1, Tree: "tree1", Module: "modB", Class: KSLCodeFailureCompile, CheckID: "chk1", ReceiptValid: true, Outcome: "fail"}
	// Exact duplicate of r1.
	r6 := KSLCodeFailureRecord{TaskID: "T1", Attempt: 1, Tree: "tree1", Module: "modA", Class: KSLCodeFailureCompile, CheckID: "chk1", ReceiptValid: true, Outcome: "fail"}

	for _, r := range []KSLCodeFailureRecord{r1, r2, r3, r4, r5, r6} {
		KSLCodeFailureProcessRecord(r)
	}

	reports := KSLCodeFailureGenerateReports()

	if len(reports) != 2 {
		t.Fatalf("expected 2 reports, got %d", len(reports))
	}

	var modAGraph KSLCodeFailureReport
	var modBGraph KSLCodeFailureReport
	for _, rep := range reports {
		if rep.Module == "modA" && rep.Class == KSLCodeFailureCompile && rep.CheckID == "chk1" {
			modAGraph = rep
		} else if rep.Module == "modB" && rep.Class == TestKSLCodeFailure && rep.CheckID == "chk2" {
			modBGraph = rep
		}
	}

	if modAGraph.DistinctTaskCount != 2 {
		t.Fatalf("modA expected 2 distinct tasks; got %d", modAGraph.DistinctTaskCount)
	}
	if modAGraph.DistinctAttemptCount != 3 {
		t.Fatalf("modA expected 3 distinct attempts; got %d", modAGraph.DistinctAttemptCount)
	}
	if modAGraph.RepeatedFailureCount != 1 {
		t.Fatalf("modA expected 1 repeated failure; got %d", modAGraph.RepeatedFailureCount)
	}

	if modBGraph.DistinctTaskCount != 1 || modBGraph.DistinctAttemptCount != 1 || modBGraph.RepeatedFailureCount != 0 {
		t.Fatalf("modB group metrics incorrect: %+v", modBGraph)
	}
}
