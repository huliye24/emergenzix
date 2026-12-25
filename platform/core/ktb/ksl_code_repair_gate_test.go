package ktb

import (
    "crypto/sha256"
    "encoding/hex"
    "testing"
    "time"
)

func repairTree(label string) string {
    sum := sha256.Sum256([]byte(label))
    return hex.EncodeToString(sum[:])
}

func TestEvaluateRepairGateStructuredEvidence(t *testing.T) {
    task := "T900.119"
    base, cand := repairTree("base"), repairTree("cand")
    now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
    receipt := RepairReceipt{TaskID: task, Attempt: 1, Tree: cand, Passed: true, At: now.Add(-time.Hour)}
    baseReceipt := RepairReceipt{TaskID: task, Attempt: 1, Tree: base, CheckID: "check-1", Passed: false, At: now.Add(-2 * time.Hour)}
    candReceipt := RepairReceipt{TaskID: task, Attempt: 1, Tree: cand, CheckID: "check-1", Passed: true, At: now.Add(-time.Hour)}
    good := RepairGateEvidence{
        TaskID: task, Attempt: 1, BaselineSHA: base, CandidateSHA: cand,
        BaselineFailed: true, BaselineCheckID: "check-1", CandidatePassed: true, CandidateCheckID: "check-1",
        BaselineCheckReceipt: baseReceipt, CandidateCheckReceipt: candReceipt,
        TestSuiteReceipt: receipt, VetReceipt: receipt,
        ChangedPaths: []string{"platform/core/ktb/foo.go"},
        AllowedPaths: []string{"platform/core/ktb/foo.go"}, InvariantVerified: true, Cutoff: now,
    }
    if got := EvaluateRepairEvidence(good); got.Outcome != Eligible {
        t.Fatalf("valid evidence rejected: %+v", got)
    }
    bad := good
    bad.TestSuiteReceipt.Tree = repairTree("other")
    if got := EvaluateRepairEvidence(bad); got.Outcome != NeedsEvidence {
        t.Fatalf("wrong-tree receipt accepted: %+v", got)
    }
    bad = good
    bad.VetReceipt.Passed = false
    if got := EvaluateRepairEvidence(bad); got.Outcome != NeedsEvidence {
        t.Fatalf("failed vet receipt accepted: %+v", got)
    }
    bad = good
    bad.InvariantVerified = false
    if got := EvaluateRepairEvidence(bad); got.Outcome != NeedsEvidence {
        t.Fatalf("missing invariant check accepted: %+v", got)
    }
    bad = good
    bad.BaselineCheckReceipt.Tree = repairTree("stale-baseline")
    if got := EvaluateRepairEvidence(bad); got.Outcome != NeedsEvidence {
        t.Fatalf("wrong-tree baseline check receipt accepted: %+v", got)
    }
    bad = good
    bad.CandidateCheckReceipt.CheckID = "check-other"
    if got := EvaluateRepairEvidence(bad); got.Outcome != NeedsEvidence {
        t.Fatalf("wrong-check candidate receipt accepted: %+v", got)
    }
    bad = good
    bad.CandidateCheckReceipt.At = now.Add(time.Hour)
    if got := EvaluateRepairEvidence(bad); got.Outcome != NeedsEvidence {
        t.Fatalf("future candidate check receipt accepted: %+v", got)
    }
    bad = good
    bad.ChangedPaths = []string{"platform/core/../live/foo.go"}
    if got := EvaluateRepairEvidence(bad); got.Outcome != ScopeViolation {
        t.Fatalf("path traversal accepted: %+v", got)
    }
}

func TestEvaluateRepairGate(t *testing.T) {
    allowed := []string{"platform/core/ktb/foo.go", "platform/core/ktb/bar.go"}
    baselineS := repairTree("base")
    candidateS := repairTree("cand")
    baselineFail := false
    candidatePass := true
    receipt := "full_pass"

    call := func(attempt int, basPass, candPass bool, baseSHA, candSHA string, retOutcome EvaluationOutcome) {
        eval := EvaluateRepairGate("T900.119", attempt, baseSHA, candSHA, basPass, candPass, receipt, []string{"platform/core/ktb/foo.go"}, allowed)
        if eval.Outcome != retOutcome {
            t.Errorf("expected outcome %v got %v", retOutcome, eval.Outcome)
        }
    }

    call(1, baselineFail, candidatePass, baselineS, candidateS, Eligible)
    call(3, baselineFail, candidatePass, baselineS, candidateS, AttemptBudgetExhausted)
    call(1, true, candidatePass, baselineS, candidateS, NeedsReproduction)
    call(1, baselineFail, false, baselineS, candidateS, RegressionFailure)
    call(1, baselineFail, candidatePass, baselineS, baselineS, ScopeViolation)

    eval := EvaluateRepairGate("T900.119", 1, baselineS, candidateS, baselineFail, candidatePass, "", []string{"platform/core/ktb/foo.go"}, allowed)
    if eval.Outcome != NeedsEvidence {
        t.Errorf("expected NeedsEvidence got %v", eval.Outcome)
    }

    eval = EvaluateRepairGate("T900.119", 1, baselineS, candidateS, baselineFail, candidatePass, receipt, []string{}, allowed)
    if eval.Outcome != ScopeViolation {
        t.Errorf("expected ScopeViolation for no changes got %v", eval.Outcome)
    }

    eval = EvaluateRepairGate("T900.119", 1, baselineS, candidateS, baselineFail, candidatePass, receipt, []string{"platform/core/other.go"}, allowed)
    if eval.Outcome != ScopeViolation {
        t.Errorf("expected ScopeViolation for out of scope got %v", eval.Outcome)
    }

    eval = EvaluateRepairGate("T900.119", 1, baselineS, candidateS, baselineFail, candidatePass, receipt, []string{"platform/core/ktb/bar.go"}, allowed)
    if eval.Outcome != Eligible {
        t.Errorf("expected Eligible with duplicate receipt got %v", eval.Outcome)
    }
}
