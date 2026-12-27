package strategy

// KILMDP09: Kernel Revision Audit
// This file implements simple audit logic to detect kernel revision
// mismatches across rounds based on evidence.

import "fmt"

// Evidence represents a training evidence item generated
// within a specific round and associated with a kernel revision.
// Only the fields required for the audit are exported.
//
//   - Round: training round number.
//   - Kernel: Kernel revision hash or identifier.
//   - Action: Context/Action identifier (opaque to audit logic).
//   - Count: Count of observed transitions (can be used for
//     weighted checks but is optional for the current audit).
//
// The struct is intentionally minimal to keep the audit deterministic
// and free of external dependencies.
//
// Users may construct evidence by inspecting training data files or
// by aggregating metrics from the training pipeline.
//
// Example:
//   e := Evidence{Round: 1, Kernel: "v1", Action: "buy", Count: 5}
//
// The audit will later compare e.Kernel to expected kernels.
//
// This struct supports no automatic validation; callers should
// provide correct data.

type KILMDP09Evidence struct {
	Round  int
	Kernel string
	Action string
	Count  int
}

// AuditResult represents audit outcome.
// UNKNOWN: insufficient evidence to determine.
// LINE: kernel mismatches detected.
// NO_DIVERGENCE: evidence consistent with kernel.
type KILMDP09AuditResult string

const (
	KILMDP09AuditUnknown      KILMDP09AuditResult = "UNKNOWN"
	KILMDP09AuditIncompatible                     = "INCOMPATIBLE"
	KILMDP09AuditCompatible                       = "COMPATIBLE"
)

// KernelRevisionAudit holds state for auditing kernel revisions.
// The struct is intentionally stateless; it exists to group
// related methods and allow future extensions.
//
// The zero value is usable; no initialization required.
//
// Use it as:
//
//	audit := &KernelRevisionAudit{}
//	result := audit.Audit(prev, curr, evidence)
//
// Where prev and curr are the kernel revision strings for the
// previous and current training rounds, respectively.
type KILMDP09KernelRevisionAudit struct{}

// Audit compares the set of evidence from a training round against
// the expected kernel revision. It returns a deterministic audit
// result. The logic is:
//  1. If no evidence is supplied, return UNKNOWN.
//  2. If every evidence item has a Kernel matching currRev, return
//     COMPATIBLE.
//  3. If any evidence item has a Kernel not matching currRev, return
//     INCOMPATIBLE.
//  4. The prevRev is ignored except when currRev is empty, in which
//     case the function falls back to UNKNOWN.
//
// The function is pure and safe for concurrent use.
func (kai *KILMDP09KernelRevisionAudit) Audit(prevRev, currRev string, evidences []KILMDP09Evidence) KILMDP09AuditResult {
	if currRev == "" {
		return KILMDP09AuditUnknown
	}
	if len(evidences) == 0 {
		return KILMDP09AuditUnknown
	}
	for _, ev := range evidences {
		if ev.Kernel != currRev {
			return KILMDP09AuditIncompatible
		}
	}
	return KILMDP09AuditCompatible
}

// VerifyKernelRevisions aggregates the audit over multiple rounds.
// It accepts two slices of evidence, one for each round, and a map
// of expected kernel revisions per round. The function returns a
// map from round number to audit result.
//
// This helper is convenient for tests and higher-level pipelines.
func KILMDP09VerifyKernelRevisions(prevRev, currRev string, evidences []KILMDP09Evidence) (results map[int]KILMDP09AuditResult) {
	results = make(map[int]KILMDP09AuditResult)
	audit := &KILMDP09KernelRevisionAudit{}

	// Group evidences by round
	byRound := make(map[int][]KILMDP09Evidence)
	for _, e := range evidences {
		byRound[e.Round] = append(byRound[e.Round], e)
	}

	for r, evs := range byRound {
		res := audit.Audit(prevRev, currRev, evs)
		results[r] = res
	}
	return
}

// Example helper: prints audit results to stdout.
// In production code, callers would handle the results
// instead of printing directly.
func (kai *KILMDP09KernelRevisionAudit) PrintResults(prevRev, currRev string, evidences []KILMDP09Evidence) {
	results := KILMDP09VerifyKernelRevisions(prevRev, currRev, evidences)
	for r, res := range results {
		fmt.Printf("Round %d: %s\n", r, res)
	}
}

// End of KILMDP09 implementation
