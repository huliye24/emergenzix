package ktb

import "testing"

func TestEvaluateRepairGate(t *testing.T) {
    allowed := []string{"platform/core/ktb/foo.go", "platform/core/ktb/bar.go"}
    baselineS := "abc123"
    candidateS := "def456"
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
