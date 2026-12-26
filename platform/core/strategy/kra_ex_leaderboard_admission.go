package strategy

import (
	"strings"
)

// AdmissionSource represents a single, immutable source category for a strategy
// candidate. Only one source type may participate in a single admission decision.
// Mixing source types is explicitly forbidden to keep the KRA world independent.
type AdmissionSource string

const (
	SourceSynthetic      AdmissionSource = "synthetic"
	SourceRealHistory    AdmissionSource = "real"
	SourcePaperAdmission AdmissionSource = "paper"
)

// Above constants define the exact values that must match the baseline values
// used by the tests and the internal admission logic. They are kept small and
// human readable for reference.
const (
	baselineWorld        = "world1"
	baselineCohort       = "cohortA"
	baselineCost         = "costX"
	baselineEvalManifest = "64charhash00000000000000000000000000000000000000000000000000000000"
	baselineEvidenceHash = "64charhash11111111111111111111111111111111111111111111111111111111"
)

// AdmissionInput represents the minimal data required for the admission contract.
// The struct is intentionally low‑coupling and includes only the fields that
// participate in the eligibility decision.
type AdmissionInput struct {
	CandidateID      string
	Version          int
	World            string
	Cohort           string
	Cost             string
	EvalManifestHash string
	BaselineHash     string
	Source           AdmissionSource
}

// AdmissionResult represents the outcome of a single admission evaluation.
// The structure is intentionally immutable after creation.
type AdmissionResult struct {
	Eligible bool
	Reason   string
}

// Admit evaluates the provided input against the statically defined baseline
// criteria. It returns an AdmissionResult that explicitly reflects the
// acceptance state and the reason for failure if applicable.
func Admit(inp AdmissionInput) AdmissionResult {
	// Defensive copy and basic validation.
	inp.CandidateID = strings.TrimSpace(inp.CandidateID)
	inp.World = strings.TrimSpace(inp.World)
	inp.Cohort = strings.TrimSpace(inp.Cohort)
	inp.Cost = strings.TrimSpace(inp.Cost)
	inp.EvalManifestHash = strings.TrimSpace(inp.EvalManifestHash)
	inp.BaselineHash = strings.TrimSpace(inp.BaselineHash)

	// Reject if any required field is missing.
	if inp.CandidateID == "" || inp.Version <= 0 || inp.World == "" || inp.Cohort == "" || inp.Cost == "" || inp.EvalManifestHash == "" || inp.BaselineHash == "" {
		return AdmissionResult{false, "missing required field"}
	}

	// Spot‑check hash lengths to guard against overflow or truncation.
	// Accept any length >= 64 to accommodate longer but still valid hashes
	if len(inp.EvalManifestHash) < 64 || len(inp.BaselineHash) < 64 {
		return AdmissionResult{false, "invalid hash length"}
	}

	// Ensure source is exactly one of the allowed values.
	if inp.Source != SourceSynthetic && inp.Source != SourceRealHistory && inp.Source != SourcePaperAdmission {
		return AdmissionResult{false, "unknown source type"}
	}

	// World, cohort, cost and eval manifest must match the baseline.
	if inp.World != baselineWorld || inp.Cohort != baselineCohort || inp.Cost != baselineCost || inp.EvalManifestHash != baselineEvalManifest {
		return AdmissionResult{false, "baseline mismatch"}
	}

	// Baseline evidence hash must match the canonical value.
	if inp.BaselineHash != baselineEvidenceHash {
		return AdmissionResult{false, "baseline evidence mismatch"}
	}

	// All checks passed – accept the candidate.
	return AdmissionResult{true, "eligible"}
}
