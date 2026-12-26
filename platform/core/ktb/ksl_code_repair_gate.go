package ktb

import (
	"encoding/hex"
	"strings"
	"time"
)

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

func validRepairSHA(s string) bool {
	if len(s) != 40 && len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func canonicalRepairTaskID(id string) bool {
	return id != "" && strings.TrimSpace(id) == id && !strings.ContainsAny(id, " \t\r\n\x00")
}

// safeRepairPath accepts only exact, clean members under platform/core/.
func safeRepairPath(p string) bool {
	if p == "" || strings.Contains(p, "\\") || strings.HasPrefix(p, "/") {
		return false
	}
	if !strings.HasPrefix(p, "platform/core/") || p == "platform/core/" {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

func checkRepairPaths(changedPaths, allowedPaths []string) Evaluation {
	if len(allowedPaths) == 0 {
		return Evaluation{Outcome: ScopeViolation, Message: "original allowed paths missing"}
	}
	allowedSet := make(map[string]struct{}, len(allowedPaths))
	for _, p := range allowedPaths {
		if !safeRepairPath(p) {
			return Evaluation{Outcome: ScopeViolation, Message: "allowed path is outside platform/core or malformed"}
		}
		if _, exists := allowedSet[p]; exists {
			return Evaluation{Outcome: ScopeViolation, Message: "duplicate allowed path"}
		}
		allowedSet[p] = struct{}{}
	}
	if len(changedPaths) == 0 {
		return Evaluation{Outcome: ScopeViolation, Message: "no paths modified"}
	}
	seenChanged := make(map[string]struct{}, len(changedPaths))
	for _, p := range changedPaths {
		if !safeRepairPath(p) {
			return Evaluation{Outcome: ScopeViolation, Message: "changed path is outside platform/core or malformed"}
		}
		if _, exists := seenChanged[p]; exists {
			return Evaluation{Outcome: ScopeViolation, Message: "duplicate changed path"}
		}
		seenChanged[p] = struct{}{}
		if _, ok := allowedSet[p]; !ok {
			return Evaluation{Outcome: ScopeViolation, Message: "changed path out of scope"}
		}
	}
	return Evaluation{Outcome: Eligible, Message: "paths valid"}
}

func checkRepairIdentity(taskID string, attempt int, baselineSHA, candidateSHA string) Evaluation {
	if !canonicalRepairTaskID(taskID) {
		return Evaluation{Outcome: NeedsEvidence, Message: "invalid task identity"}
	}
	if attempt < 1 {
		return Evaluation{Outcome: NeedsEvidence, Message: "attempt must be positive"}
	}
	if attempt > 2 {
		return Evaluation{Outcome: AttemptBudgetExhausted, Message: "attempt budget exhausted"}
	}
	if !validRepairSHA(baselineSHA) || !validRepairSHA(candidateSHA) {
		return Evaluation{Outcome: NeedsEvidence, Message: "baseline or candidate tree SHA is invalid"}
	}
	if baselineSHA == candidateSHA {
		return Evaluation{Outcome: ScopeViolation, Message: "candidate tree identical to baseline"}
	}
	return Evaluation{Outcome: Eligible, Message: "identity valid"}
}

// EvaluateRepairGate retains the original compact API while enforcing task
// identity, attempt budget, exact tree SHAs, test evidence and safe whitelist
// membership. Structured check/vet/invariant evidence should use
// EvaluateRepairEvidence.
func EvaluateRepairGate(taskID string, attempt int, baselineSHA, candidateSHA string,
	baselinePass, candidatePass bool, fullSuiteReceipt string,
	changedPaths, allowedPaths []string) Evaluation {
	if eval := checkRepairIdentity(taskID, attempt, baselineSHA, candidateSHA); eval.Outcome != Eligible {
		return eval
	}
	if baselinePass {
		return Evaluation{Outcome: NeedsReproduction, Message: "baseline did not fail"}
	}
	if !candidatePass {
		return Evaluation{Outcome: RegressionFailure, Message: "candidate does not fix the check"}
	}
	if strings.TrimSpace(fullSuiteReceipt) == "" {
		return Evaluation{Outcome: NeedsEvidence, Message: "full suite receipt missing"}
	}
	if eval := checkRepairPaths(changedPaths, allowedPaths); eval.Outcome != Eligible {
		return eval
	}
	return Evaluation{Outcome: Eligible, Message: "eligible for review"}
}

// RepairReceipt binds an evidence receipt to the candidate task/attempt/tree.
type RepairReceipt struct {
	TaskID  string
	Attempt int
	Tree    string
	CheckID string
	Passed  bool
	At      time.Time
}

// RepairGateEvidence is the full structured input for an independent repair
// review gate. It never executes tests, reads files or grants live authority.
type RepairGateEvidence struct {
	TaskID                string
	Attempt               int
	BaselineSHA           string
	CandidateSHA          string
	BaselineFailed        bool
	BaselineCheckID       string
	BaselineCheckReceipt  RepairReceipt
	CandidatePassed       bool
	CandidateCheckID      string
	CandidateCheckReceipt RepairReceipt
	TestSuiteReceipt      RepairReceipt
	VetReceipt            RepairReceipt
	ChangedPaths          []string
	AllowedPaths          []string
	InvariantVerified     bool
	Cutoff                time.Time
}

// EvaluateRepairEvidence enforces the full bounded repair evidence contract.
func EvaluateRepairEvidence(e RepairGateEvidence) Evaluation {
	if eval := checkRepairIdentity(e.TaskID, e.Attempt, e.BaselineSHA, e.CandidateSHA); eval.Outcome != Eligible {
		return eval
	}
	if !canonicalRepairTaskID(e.BaselineCheckID) {
		return Evaluation{Outcome: NeedsEvidence, Message: "baseline failing check ID missing"}
	}
	if !e.BaselineFailed {
		return Evaluation{Outcome: NeedsReproduction, Message: "baseline failing check not reproduced"}
	}
	if e.CandidateCheckID != e.BaselineCheckID {
		return Evaluation{Outcome: NeedsEvidence, Message: "candidate check differs from baseline check"}
	}
	if !e.CandidatePassed {
		return Evaluation{Outcome: RegressionFailure, Message: "candidate did not pass the same check"}
	}
	if !repairCheckReceiptMatches(e.BaselineCheckReceipt, e.TaskID, e.Attempt, e.BaselineSHA, e.BaselineCheckID, false) {
		return Evaluation{Outcome: NeedsEvidence, Message: "baseline check receipt is not bound to baseline task/attempt/tree/check ID"}
	}
	if !repairCheckReceiptMatches(e.CandidateCheckReceipt, e.TaskID, e.Attempt, e.CandidateSHA, e.CandidateCheckID, true) {
		return Evaluation{Outcome: NeedsEvidence, Message: "candidate check receipt is not bound to candidate task/attempt/tree/check ID"}
	}
	if e.BaselineCheckReceipt.At.After(e.CandidateCheckReceipt.At) {
		return Evaluation{Outcome: NeedsEvidence, Message: "baseline check evidence occurs after candidate evidence"}
	}
	if !repairReceiptMatches(e.TestSuiteReceipt, e.TaskID, e.Attempt, e.CandidateSHA) {
		return Evaluation{Outcome: NeedsEvidence, Message: "full-suite receipt is not bound to candidate task/attempt/tree"}
	}
	if !repairReceiptMatches(e.VetReceipt, e.TaskID, e.Attempt, e.CandidateSHA) {
		return Evaluation{Outcome: NeedsEvidence, Message: "vet receipt is not bound to candidate task/attempt/tree"}
	}
	if !e.Cutoff.IsZero() {
		if e.BaselineCheckReceipt.At.After(e.Cutoff) || e.CandidateCheckReceipt.At.After(e.Cutoff) ||
			e.TestSuiteReceipt.At.After(e.Cutoff) || e.VetReceipt.At.After(e.Cutoff) {
			return Evaluation{Outcome: NeedsEvidence, Message: "evidence timestamp is after cutoff"}
		}
	}
	if !e.InvariantVerified {
		return Evaluation{Outcome: NeedsEvidence, Message: "independent invariant/unchanged-contract check missing"}
	}
	if eval := checkRepairPaths(e.ChangedPaths, e.AllowedPaths); eval.Outcome != Eligible {
		return eval
	}
	return Evaluation{Outcome: Eligible, Message: "eligible for independent review"}
}

func repairReceiptMatches(r RepairReceipt, taskID string, attempt int, candidateSHA string) bool {
	return r.Passed && r.TaskID == taskID && r.Attempt == attempt && r.Tree == candidateSHA && !r.At.IsZero()
}

func repairCheckReceiptMatches(r RepairReceipt, taskID string, attempt int, treeSHA, checkID string, wantPassed bool) bool {
	return r.TaskID == taskID && r.Attempt == attempt && r.Tree == treeSHA &&
		r.CheckID == checkID && r.Passed == wantPassed && !r.At.IsZero()
}
