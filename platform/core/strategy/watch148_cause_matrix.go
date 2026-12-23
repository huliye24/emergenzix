package strategy

// Watch148CauseMatrix represents a candidate cause matrix for KIL incident triage.
// Each field corresponds to a specific cause scenario. The matrix tracks
// whether evidence, counter‑evidence, and minimal supplementary evidence are
// available for each cause.
//
// The matrix is intentionally simple because it is a synthetic offline
// fixture used in tests, not a live production component. It mirrors the
// cardinal categories described in the task definition:
//   * Retention
//   * Rounding
//   * PartialFill
//   * Rejection
//   * StaleStatus
//   * ReplacementTransit
//   * PositionOwnership
//   * ManualIntervention
//
// Each category has two independent boolean flags – Evidence and
// CounterEvidence – plus a flag indicating whether the minimal relevant
// supplementary evidence has been supplied.
// The struct is deliberately minimal to avoid unnecessary complexity.
//
// The design also makes it easy to extend in future if additional
// evidence types are required.

// Cause represents one of the cardinal triage causes.
// The underlying type is int for readability and switch‑case support.
type Cause int

// Enumerated causes.
const (
	CauseRetention          Cause = iota // Explicit retention.
	CauseRounding                        // Quantity rounding.
	CausePartialFill                     // Partial execution.
	CauseRejection                       // Order rejection.
	CauseStaleStatus                     // Status stale.
	CauseReplacementTransit              // Replacement order in transit.
	CausePositionOwnership               // Position ownership.
	CauseManualIntervention              // Manual intervention.
	CauseCount
)

// String returns a human readable representation of a cause.
func (c Cause) String() string {
	switch c {
	case CauseRetention:
		return "Retention"
	case CauseRounding:
		return "Rounding"
	case CausePartialFill:
		return "PartialFill"
	case CauseRejection:
		return "Rejection"
	case CauseStaleStatus:
		return "StaleStatus"
	case CauseReplacementTransit:
		return "ReplacementTransit"
	case CausePositionOwnership:
		return "PositionOwnership"
	case CauseManualIntervention:
		return "ManualIntervention"
	default:
		return "Unknown"
	}
}

// EvidenceFlags holds the evidence state for a single cause.
// Only boolean flags are used to keep the implementation light‑weight.
// More elaborate data structures (e.g., timestamps, sample logs) can be
// added later if needed.
type EvidenceFlags struct {
	Evidence        bool
	CounterEvidence bool
	Supplement      bool
}

// Watch148CauseMatrix is a mapping from Cause to EvidenceFlags.
// The matrix is initialised with all flags set to false.
// Users can mutate it via Update.
// It is intentionally a simple map rather than a struct to avoid
// templated code for every new cause.
type Watch148CauseMatrix map[Cause]*EvidenceFlags

// NewWatch148CauseMatrix creates a new matrix with fresh, empty
// EvidenceFlags for every defined cause.
func NewWatch148CauseMatrix() Watch148CauseMatrix {
	m := make(Watch148CauseMatrix, CauseCount)
	for i := Cause(0); i < CauseCount; i++ {
		m[i] = &EvidenceFlags{}
	}
	return m
}

// Update sets the evidence flags for a given cause.
func (m Watch148CauseMatrix) Update(cause Cause, evidence bool, counter bool, supplement bool) {
	if f, ok := m[cause]; ok {
		f.Evidence = evidence
		f.CounterEvidence = counter
		f.Supplement = supplement
	}
}

// HasEvidence reports whether any evidence exists for the given cause.
func (m Watch148CauseMatrix) HasEvidence(cause Cause) bool {
	if f, ok := m[cause]; ok {
		return f.Evidence
	}
	return false
}

// FirstCauseWithEvidence returns the first cause (in natural order) that has evidence.
// If none are present, the zero value CauseRetention is returned along with false.
func (m Watch148CauseMatrix) FirstCauseWithEvidence() (Cause, bool) {
	for i := Cause(0); i < CauseCount; i++ {
		if f, ok := m[i]; ok && f.Evidence {
			return i, true
		}
	}
	return CauseRetention, false
}

// String returns a concise string representation of the matrix.
func (m Watch148CauseMatrix) String() string {
	var b []byte
	for i := Cause(0); i < CauseCount; i++ {
		f := m[i]
		name := i.String()
		b = append(b, []byte(name+": E")...)
		if f.Evidence {
			b = append(b, '1')
		} else {
			b = append(b, '0')
		}
		b = append(b, []byte(", CE")...)
		if f.CounterEvidence {
			b = append(b, '1')
		} else {
			b = append(b, '0')
		}
		b = append(b, []byte(", S")...)
		if f.Supplement {
			b = append(b, '1')
		} else {
			b = append(b, '0')
		}
		b = append(b, '\n')
	}
	return string(b)
}
