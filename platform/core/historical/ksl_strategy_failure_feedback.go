package historical

import (
	"math"
)

// EvidenceSource represents the origin of the evidence used in the failure analysis.
// Valid values are "synthetic", "historical", or "paper".
// The type is a string alias for clarity and future extensibility.
type EvidenceSource string

// FailureFeedback holds the metadata and diagnostics for a frozen strategy comparison.
// It is explicitly read‑only; no mutation after construction is intended.
// All numeric fields should be finite; any NaN or Inf values are treated as
// invalid evidence leading to a FailureFailed verdict.
//
// The struct includes a minimal subset of fields required by the test harness and
// the specification. Add only those necessary for the logic.
//
// Fields are exported for test and debugging purposes; the struct is deliberately
// lightweight to avoid accidental side‑effects.
//
// reference: https://github.com/huliye24/emergenzix/issues/120
//
// Step 1: Define the struct.
// Step 2: Evaluate produces a FailureVerdict according to rules.
// Step 3: Provide helper constants (e.g., MinimumSampleCount).
//
// The implementation focuses solely on pure determinism and no external I/O.
//
// Because the tests will validate each branch, keep logic exhaustive.
//
// ====================

type FailureFeedback struct {
	StrategyID        string
	StrategyVersion   string
	BaselineID        string
	DatasetID         string
	SplitID           string
	EvidenceSource    EvidenceSource
	OutOfSampleWindow string
	SampleCount       int
	NetAdvLower       float64
	NetAdvUpper       float64
	PreRegisteredFloor float64
	RiskLimitBreached bool
	DataIntegrityOK   bool
	CostCoverageOK    bool
	ComparisonValid   bool
}

// MinimumSampleCount defines the proof‑of‑concept threshold used in tests.
// The value can be adjusted if the system evolves; tests will rely on this.
const MinimumSampleCount = 10

// Evaluate converts the failure feedback into a FailureVerdict.
// The logic is derived from the spec: it checks for invalid data, insufficient
// sampling, missing coverage, risk breach, and net advantage relative to the
// preregistered floor.
//
// The evaluation is deterministic and pure.
func (f *FailureFeedback) Evaluate() FailureVerdict {
	// 1. Validate required fields.
	if f.StrategyID == "" || f.StrategyVersion == "" || f.BaselineID == "" || f.DatasetID == "" || f.SplitID == "" {
		return FailureFailed
	}

	// 2. Data integrity.
	if !f.DataIntegrityOK {
		return FailureFailed
	}

	// 3. Sample size.
	if f.SampleCount < MinimumSampleCount {
		return FailureFailed
	}

	// 4. Missing cost/benchmark.
	if !f.CostCoverageOK || !f.ComparisonValid {
		return FailureFailed
	}

	// 5. Risk breach.
	if f.RiskLimitBreached {
		return FailureFailed
	}

	// 6. Numerical sanity.
	if math.IsNaN(f.NetAdvLower) || math.IsNaN(f.NetAdvUpper) || math.IsInf(f.NetAdvLower, 0) || math.IsInf(f.NetAdvUpper, 0) {
		return FailureFailed
	}

	// 7. Failure evaluation.
	lAdj, uAdj := f.NetAdvLower, f.NetAdvUpper
	// Ensure lower <= upper for evaluation.
	if lAdj > uAdj {
		lAdj, uAdj = uAdj, lAdj
	}

	if lAdj > f.PreRegisteredFloor {
		return FailureSupported
	}

	if uAdj <= f.PreRegisteredFloor {
		return FailureFailed
	}

	// Otherwise, interval crosses floor.
	return FailureUncertain
}

// String returns a concise description of the feedback.
func (f *FailureFeedback) String() string {
	return "FailureFeedback for strategy " + f.StrategyID
}

