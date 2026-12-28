package ktb

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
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
	if (len(s) != 40 && len(s) != 64) || s != strings.ToLower(s) || strings.Trim(s, "0") == "" {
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
		if part == "" || part == "." || part == ".." || strings.EqualFold(part, "live") || strings.EqualFold(part, "secret") || strings.ContainsAny(part, " \t\r\n\x00") {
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

// EvaluateRepairGate retains the legacy signature only. It can report known
// failures and invalid scope, but cannot establish evidence or eligibility.
// Use EvaluateRepairEvidence with a separately verified receipt index.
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
	return Evaluation{Outcome: NeedsEvidence, Message: "compact receipt cannot establish independent evidence"}
}

// RepairReceiptKind distinguishes checked stages; a test cannot stand in for vet.
type RepairReceiptKind string

const (
	RepairBaselineCheck  RepairReceiptKind = "BASELINE_CHECK"
	RepairCandidateCheck RepairReceiptKind = "CANDIDATE_CHECK"
	RepairFullSuite      RepairReceiptKind = "FULL_SUITE"
	RepairVet            RepairReceiptKind = "VET"
	RepairInvariant      RepairReceiptKind = "UNCHANGED_CONTRACT"
)

const (
	RepairFullSuiteCheckID = "go_test_all"
	RepairVetCheckID       = "go_vet_all"
	RepairInvariantCheckID = "unchanged_contract"
)

// RepairTerminalOutcome distinguishes an actual completed check from skipped,
// cancelled or errored work; zero/unknown never qualifies.
type RepairTerminalOutcome string

const (
	RepairPassed    RepairTerminalOutcome = "PASSED"
	RepairFailed    RepairTerminalOutcome = "FAILED"
	RepairSkipped   RepairTerminalOutcome = "SKIPPED"
	RepairError     RepairTerminalOutcome = "ERROR"
	RepairCancelled RepairTerminalOutcome = "CANCELLED"
)

// RepairReceipt binds a caller-verified reference to a task/attempt/tree/check.
type RepairReceipt struct {
	Executed        bool
	TerminalOutcome RepairTerminalOutcome
	ID              string
	Kind            RepairReceiptKind
	Issuer          string
	EvidenceSHA256  string
	ContractSHA256  string
	TaskID          string
	Attempt         int
	Tree            string
	CheckID         string
	Passed          bool
	At              time.Time
}

// RepairGateEvidence is the full structured input for an independent repair
// review gate. It never executes tests, reads files or grants live authority.
type RepairGateEvidence struct {
	ExpectedAttempt int
	// The caller independently authenticates external receipts before adding them
	// to the index. This gate validates exact binding, not signatures or issuers.
	VerifiedIssuer        string
	VerifiedReceipts      map[string]RepairReceipt
	InvariantReceipt      RepairReceipt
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

// RepairContractSHA256 binds the exact original scope and check identity to
// the expected attempt, baseline/candidate trees and explicit evidence cutoff.
// Callers must verify the scope independently; the digest is not an approval.
func RepairContractSHA256(e RepairGateEvidence) string {
	allowed := append([]string(nil), e.AllowedPaths...)
	changed := append([]string(nil), e.ChangedPaths...)
	sort.Strings(allowed)
	sort.Strings(changed)
	value := struct {
		Schema, Task, Baseline, Candidate, Check string
		Attempt                                  int
		Cutoff                                   time.Time
		Allowed, Changed                         []string
	}{"repair-contract-v1", e.TaskID, e.BaselineSHA, e.CandidateSHA,
		e.BaselineCheckID, e.ExpectedAttempt, e.Cutoff.UTC(), allowed, changed}
	raw, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(raw)
	return hex.EncodeToString(h[:])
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
	if eval := checkRepairPaths(e.ChangedPaths, e.AllowedPaths); eval.Outcome != Eligible {
		return eval
	}
	if e.ExpectedAttempt != e.Attempt || e.Cutoff.IsZero() || !canonicalRepairTaskID(e.VerifiedIssuer) || !e.InvariantVerified {
		return Evaluation{Outcome: NeedsEvidence, Message: "missing expected attempt, cutoff, verified issuer or invariant"}
	}
	contract := RepairContractSHA256(e)
	if contract == "" {
		return Evaluation{Outcome: NeedsEvidence, Message: "invalid evidence contract"}
	}
	// Each stage has a distinct, externally verified receipt and exact command
	// or check identity. This is a structural eligibility gate only.
	expected := []struct {
		receipt     RepairReceipt
		kind        RepairReceiptKind
		tree, check string
		passed      bool
	}{
		{e.BaselineCheckReceipt, RepairBaselineCheck, e.BaselineSHA, e.BaselineCheckID, false},
		{e.CandidateCheckReceipt, RepairCandidateCheck, e.CandidateSHA, e.CandidateCheckID, true},
		{e.TestSuiteReceipt, RepairFullSuite, e.CandidateSHA, RepairFullSuiteCheckID, true},
		{e.VetReceipt, RepairVet, e.CandidateSHA, RepairVetCheckID, true},
		{e.InvariantReceipt, RepairInvariant, e.CandidateSHA, RepairInvariantCheckID, true},
	}
	seenID, seenDigest := make(map[string]bool), make(map[string]bool)
	for _, x := range expected {
		r := x.receipt
		if !canonicalRepairTaskID(r.ID) || r.Kind != x.kind || r.Issuer != e.VerifiedIssuer ||
			len(r.EvidenceSHA256) != 64 || !validRepairSHA(r.EvidenceSHA256) ||
			r.TaskID != e.TaskID || r.Attempt != e.Attempt || r.Tree != x.tree ||
			r.ContractSHA256 != contract || r.CheckID != x.check || r.At.IsZero() ||
			r.At.After(e.Cutoff) || seenID[r.ID] || seenDigest[r.EvidenceSHA256] ||
			!r.Executed || (r.TerminalOutcome != RepairPassed && r.TerminalOutcome != RepairFailed) ||
			r.Passed != (r.TerminalOutcome == RepairPassed) {
			return Evaluation{Outcome: NeedsEvidence, Message: "invalid, duplicate or misbound receipt"}
		}
		verified, ok := e.VerifiedReceipts[r.ID]
		if !ok || verified != r {
			return Evaluation{Outcome: NeedsEvidence, Message: "receipt not in exact caller-verified external evidence index"}
		}
		if r.Passed != x.passed {
			if x.kind == RepairFullSuite || x.kind == RepairVet || x.kind == RepairInvariant {
				return Evaluation{Outcome: RegressionFailure, Message: "verified full-suite/vet/invariant failure"}
			}
			return Evaluation{Outcome: NeedsEvidence, Message: "receipt outcome contradicts supplied check outcome"}
		}
		seenID[r.ID], seenDigest[r.EvidenceSHA256] = true, true
	}
	if e.BaselineCheckReceipt.At.After(e.CandidateCheckReceipt.At) ||
		e.TestSuiteReceipt.At.Before(e.BaselineCheckReceipt.At) ||
		e.VetReceipt.At.Before(e.BaselineCheckReceipt.At) ||
		e.InvariantReceipt.At.Before(e.BaselineCheckReceipt.At) {
		return Evaluation{Outcome: NeedsEvidence, Message: "candidate evidence predates baseline reproduction"}
	}

	return Evaluation{Outcome: Eligible, Message: "eligible for independent review"}
}
