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
	good := RepairGateEvidence{
		TaskID: task, Attempt: 1, ExpectedAttempt: 1, BaselineSHA: base, CandidateSHA: cand,
		BaselineFailed: true, BaselineCheckID: "check-1", CandidatePassed: true, CandidateCheckID: "check-1",
		ChangedPaths: []string{"platform/core/ktb/foo.go"},
		AllowedPaths: []string{"platform/core/ktb/foo.go"}, InvariantVerified: true, Cutoff: now,
		VerifiedIssuer:   "synthetic-independent-ktb",
		VerifiedReceipts: make(map[string]RepairReceipt),
	}
	// Synthetic fixture mimics independently authenticated index only;
	// no actual receipt or issuer authentication is asserted.
	receipt := func(id string, kind RepairReceiptKind, tree, check string, pass bool, at time.Time) RepairReceipt {
		outcome := RepairFailed
		if pass {
			outcome = RepairPassed
		}
		r := RepairReceipt{Executed: true, TerminalOutcome: outcome, ID: id, Kind: kind, Issuer: good.VerifiedIssuer, EvidenceSHA256: repairTree(id),
			ContractSHA256: RepairContractSHA256(good), TaskID: task, Attempt: 1, Tree: tree,
			CheckID: check, Passed: pass, At: at}
		good.VerifiedReceipts[id] = r
		return r
	}
	good.BaselineCheckReceipt = receipt("base", RepairBaselineCheck, base, "check-1", false, now.Add(-2*time.Hour))
	good.CandidateCheckReceipt = receipt("candidate", RepairCandidateCheck, cand, "check-1", true, now.Add(-time.Hour))
	good.TestSuiteReceipt = receipt("suite", RepairFullSuite, cand, RepairFullSuiteCheckID, true, now)
	good.VetReceipt = receipt("vet", RepairVet, cand, RepairVetCheckID, true, now)
	good.InvariantReceipt = receipt("invariant", RepairInvariant, cand, RepairInvariantCheckID, true, now)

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
	cases := []struct {
		name string
		edit func(*RepairGateEvidence)
		want EvaluationOutcome
	}{
		{"baseline skipped", func(e *RepairGateEvidence) {
			e.BaselineCheckReceipt.TerminalOutcome = RepairSkipped
			e.VerifiedReceipts[e.BaselineCheckReceipt.ID] = e.BaselineCheckReceipt
		}, NeedsEvidence},
		{"baseline cancelled", func(e *RepairGateEvidence) {
			e.BaselineCheckReceipt.TerminalOutcome = RepairCancelled
			e.VerifiedReceipts[e.BaselineCheckReceipt.ID] = e.BaselineCheckReceipt
		}, NeedsEvidence},
		{"baseline error", func(e *RepairGateEvidence) {
			e.BaselineCheckReceipt.TerminalOutcome = RepairError
			e.VerifiedReceipts[e.BaselineCheckReceipt.ID] = e.BaselineCheckReceipt
		}, NeedsEvidence},
		{"baseline not executed", func(e *RepairGateEvidence) {
			e.BaselineCheckReceipt.Executed = false
			e.VerifiedReceipts[e.BaselineCheckReceipt.ID] = e.BaselineCheckReceipt
		}, NeedsEvidence},
		{"candidate missing terminal outcome", func(e *RepairGateEvidence) {
			e.CandidateCheckReceipt.TerminalOutcome = ""
			e.VerifiedReceipts[e.CandidateCheckReceipt.ID] = e.CandidateCheckReceipt
		}, NeedsEvidence},
		{"candidate contradictory outcome", func(e *RepairGateEvidence) {
			e.CandidateCheckReceipt.TerminalOutcome = RepairFailed
			e.VerifiedReceipts[e.CandidateCheckReceipt.ID] = e.CandidateCheckReceipt
		}, NeedsEvidence},
		{"suite skipped", func(e *RepairGateEvidence) {
			e.TestSuiteReceipt.TerminalOutcome = RepairSkipped
			e.TestSuiteReceipt.Passed = false
			e.VerifiedReceipts[e.TestSuiteReceipt.ID] = e.TestSuiteReceipt
		}, NeedsEvidence},
		{"vet cancelled", func(e *RepairGateEvidence) {
			e.VetReceipt.TerminalOutcome = RepairCancelled
			e.VetReceipt.Passed = false
			e.VerifiedReceipts[e.VetReceipt.ID] = e.VetReceipt
		}, NeedsEvidence},
		{"invariant not executed", func(e *RepairGateEvidence) {
			e.InvariantReceipt.Executed = false
			e.VerifiedReceipts[e.InvariantReceipt.ID] = e.InvariantReceipt
		}, NeedsEvidence},
		{"zero evidence digest", func(e *RepairGateEvidence) {
			e.VetReceipt.EvidenceSHA256 = "0000000000000000000000000000000000000000000000000000000000000000"
			e.VerifiedReceipts[e.VetReceipt.ID] = e.VetReceipt
		}, NeedsEvidence},
		{"missing independent index", func(e *RepairGateEvidence) { e.VerifiedReceipts = nil }, NeedsEvidence},
		{"unknown issuer", func(e *RepairGateEvidence) { e.VerifiedIssuer = "" }, NeedsEvidence},
		{"duplicate full suite and vet", func(e *RepairGateEvidence) { e.VetReceipt = e.TestSuiteReceipt }, NeedsEvidence},
		{"no cutoff", func(e *RepairGateEvidence) { e.Cutoff = time.Time{} }, NeedsEvidence},
		{"wrong attempt sequence", func(e *RepairGateEvidence) { e.ExpectedAttempt = 2 }, NeedsEvidence},
		{"missing invariant receipt", func(e *RepairGateEvidence) { e.InvariantReceipt = RepairReceipt{} }, NeedsEvidence},
		{"changed original whitelist", func(e *RepairGateEvidence) { e.AllowedPaths = append(e.AllowedPaths, "platform/core/ktb/bar.go") }, NeedsEvidence},
		{"wrong suite command", func(e *RepairGateEvidence) { e.TestSuiteReceipt.CheckID = "unrelated" }, NeedsEvidence},
		{"wrong vet kind", func(e *RepairGateEvidence) { e.VetReceipt.Kind = RepairFullSuite }, NeedsEvidence},
		{"secret scope", func(e *RepairGateEvidence) {
			e.ChangedPaths = []string{"platform/core/secret/foo.go"}
			e.AllowedPaths = e.ChangedPaths
		}, ScopeViolation},
		{"duplicate receipt digest", func(e *RepairGateEvidence) {
			e.VetReceipt.EvidenceSHA256 = e.TestSuiteReceipt.EvidenceSHA256
			e.VerifiedReceipts[e.VetReceipt.ID] = e.VetReceipt
		}, NeedsEvidence},
		{"verified failing suite", func(e *RepairGateEvidence) {
			e.TestSuiteReceipt.Passed = false
			e.TestSuiteReceipt.TerminalOutcome = RepairFailed
			e.VerifiedReceipts[e.TestSuiteReceipt.ID] = e.TestSuiteReceipt
		}, RegressionFailure},
		{"verified failing vet", func(e *RepairGateEvidence) {
			e.VetReceipt.Passed = false
			e.VetReceipt.TerminalOutcome = RepairFailed
			e.VerifiedReceipts[e.VetReceipt.ID] = e.VetReceipt
		}, RegressionFailure},
		{"candidate evidence from before baseline", func(e *RepairGateEvidence) {
			e.VetReceipt.At = now.Add(-3 * time.Hour)
			e.VerifiedReceipts[e.VetReceipt.ID] = e.VetReceipt
		}, NeedsEvidence},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bad := good
			bad.VerifiedReceipts = make(map[string]RepairReceipt, len(good.VerifiedReceipts))
			for id, r := range good.VerifiedReceipts {
				bad.VerifiedReceipts[id] = r
			}
			bad.ChangedPaths = append([]string(nil), good.ChangedPaths...)
			bad.AllowedPaths = append([]string(nil), good.AllowedPaths...)
			tc.edit(&bad)
			if got := EvaluateRepairEvidence(bad); got.Outcome != tc.want {
				t.Fatalf("want %v got %+v", tc.want, got)
			}
		})
	}
	if got := EvaluateRepairEvidence(good); got.Outcome != Eligible {
		t.Fatalf("fixture mutated: %+v", got)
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

	call(1, baselineFail, candidatePass, baselineS, candidateS, NeedsEvidence)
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
	if eval.Outcome != NeedsEvidence {
		t.Errorf("expected NeedsEvidence with unbound receipt got %v", eval.Outcome)
	}
}
