package ktb

// EvaluationOutcome represents possible outcomes of a repair eligibility check.
type EvaluationOutcome int

const (
    // Eligible indicates the repair proposal meets all criteria and is ready for review.
    Eligible EvaluationOutcome = iota
    // NeedsReproduction indicates the baseline test failure could not be reproduced or corrupted data.
    NeedsReproduction
    // NeedsEvidence indicates the suite receipt or required evidence is missing.
    NeedsEvidence
    // ScopeViolation indicates the proposal touches files outside the allowed scope or has no changes.
    ScopeViolation
    // RegressionFailure indicates the candidate did not resolve the baseline failure.
    RegressionFailure
    // AttemptBudgetExhausted indicates the maximum number of attempts has been exceeded.
    AttemptBudgetExhausted
)

// Evaluation encapsulates the outcome of a repair gate check.
type Evaluation struct {
    Outcome EvaluationOutcome
    Message string
}

// EvaluateRepairGate performs a discreet, pure‑function eligibility check for a code repair proposal.
// Parameters:
//   taskID            - human readable identifier for the repair task
//   attempt           - current attempt number (starts at 1)
//   baselineSHA       - SHA of the tree where the original failure was observed
//   candidateSHA      - SHA of the candidate tree proposed for fixing the failure
//   baselinePass      - result of the same failing check in the baseline tree (should be false)
//   candidatePass     - result of the same check in the candidate tree (should be true)
//   fullSuiteReceipt  - a non‑empty string representing proof that the full test suite passed
//   changedPaths      - list of paths modified by the candidate
//   allowedPaths      - whitelist of paths that are permitted to be touched
// Returns an Evaluation indicating whether the proposal is eligible or why it was rejected.
func EvaluateRepairGate(taskID string, attempt int, baselineSHA, candidateSHA string,
    baselinePass, candidatePass bool, fullSuiteReceipt string,
    changedPaths, allowedPaths []string) Evaluation {
    // 1. Attempt budget check
    if attempt > 2 {
        return Evaluation{Outcome: AttemptBudgetExhausted, Message: "attempt budget exhausted"}
    }
    // 2. Require baseline failure
    if baselinePass {
        return Evaluation{Outcome: NeedsReproduction, Message: "baseline did not fail"}
    }
    // 3. Candidate must resolve the failure
    if !candidatePass {
        return Evaluation{Outcome: RegressionFailure, Message: "candidate does not fix the check"}
    }
    // 4. Candidate must be a different tree
    if baselineSHA == candidateSHA {
        return Evaluation{Outcome: ScopeViolation, Message: "candidate tree identical to baseline"}
    }
    // 5. Ensure receipt of full suite pass
    if fullSuiteReceipt == "" {
        return Evaluation{Outcome: NeedsEvidence, Message: "full suite receipt missing"}
    }
    // 6. Ensure changes touched at least one file
    if len(changedPaths) == 0 {
        return Evaluation{Outcome: ScopeViolation, Message: "no paths modified"}
    }
    // 7. Verify all changed paths are within allowed scope
    allowedSet := make(map[string]struct{}, len(allowedPaths))
    for _, p := range allowedPaths {
        allowedSet[p] = struct{}{}
    }
    for _, p := range changedPaths {
        if _, ok := allowedSet[p]; !ok {
            return Evaluation{Outcome: ScopeViolation, Message: "changed path out of scope"}
        }
    }
    // 8. All checks passed
    return Evaluation{Outcome: Eligible, Message: "eligible for review"}
}
