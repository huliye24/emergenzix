package historical

// KILDNEDN05Grade represents the quality grade classification.
//
// The allowed values are: S (Gold real evidence), A (Reliable quality‑reviewed),
// B (Research unverified), C (Raw pending refinement), D (Contaminated/Faulty),
// UNKNOWN (cannot be decided), and HOLD (explicitly unknown state).
//
// The type is intentionally small and immutable.
//
//go:generate stringer -type=KILDNEDN05Grade

type KILDNEDN05Grade string

const (
	KILDNEDN05GradeS       KILDNEDN05Grade = "S"
	KILDNEDN05GradeA       KILDNEDN05Grade = "A"
	KILDNEDN05GradeB       KILDNEDN05Grade = "B"
	KILDNEDN05GradeC       KILDNEDN05Grade = "C"
	KILDNEDN05GradeD       KILDNEDN05Grade = "D"
	KILDNEDN05GradeUNKNOWN KILDNEDN05Grade = "UNKNOWN"
	KILDNEDN05GradeHOLD    KILDNEDN05Grade = "HOLD"
)

// KILDNEDN05Evidence encapsulates the structured evidence supplied by the caller.
// Only frozen metadata is allowed; no external data access.
// The fields are deliberately minimal to satisfy the grading logic.
//
//   GradeOverride   – an explicit owner‑supplied grade, possibly empty.
//   Validated       – whether the evidence was independently validated.
//   Provenance      – source description for the evidence.
//   Duplicate       – marks if the data is a duplicate used for training.
//   Contaminated    – marks if the data is contaminating / false.
//   Negative        – marks reliable negative empirical evidence.
//   EvidenceQuality – the internal quality vector grade.
//   Leakage         – indicates if leakage or control failure is observed.
//
// When added or modified, update related tests accordingly.
//
//go:generate stringer -type=KILDNEDN05Evidence

type KILDNEDN05Evidence struct {
	GradeOverride   string
	Validated       bool
	Provenance      string
	Duplicate       bool
	Contaminated    bool
	Negative        bool
	EvidenceQuality string
	Leakage         bool
}

// KILDNEDN05GradeForEvidence implements the grading decision logic described
// in the task description. It takes structured evidence and returns the
// determined grade.
func KILDNEDN05GradeForEvidence(ev KILDNEDN05Evidence) KILDNEDN05Grade {
	// Quarantine rule: proven false, corrupt, duplicate for training.
	if ev.Contaminated || (ev.Duplicate && ev.GradeOverride == "D") {
		return KILDNEDN05GradeD
	}

	// Explicit grade overrides take precedence subject to validation rules.
	switch ev.GradeOverride {
	case "S":
		if ev.Validated && !ev.Leakage {
			return KILDNEDN05GradeS
		}
		return KILDNEDN05GradeD
	case "A":
		if ev.EvidenceQuality == "A" && ev.Provenance != "" {
			return KILDNEDN05GradeA
		}
		return KILDNEDN05GradeB
	case "B":
		if ev.EvidenceQuality == "B" {
			return KILDNEDN05GradeB
		}
		return KILDNEDN05GradeC
	case "C":
		return KILDNEDN05GradeC
	case "D":
		return KILDNEDN05GradeD
	case "UNKNOWN", "HOLD":
		return KILDNEDN05GradeUNKNOWN
	}

	// No explicit override.
	// If evidence quality matches known grades, return them.
	if ev.EvidenceQuality == "A" && ev.Provenance != "" {
		return KILDNEDN05GradeA
	}
	if ev.EvidenceQuality == "B" {
		return KILDNEDN05GradeB
	}

	// If no provenance and no grade determined yet, quarantine.
	if ev.Provenance == "" {
		return KILDNEDN05GradeD
	}

	// Default to raw when no other information is available.
	return KILDNEDN05GradeC
}

// The following helper function is occasionally useful for tests or callers
// that need to express a Grade directly as string.
func KILDNEDN05GradeString(g KILDNEDN05Grade) string {
	return string(g)
}
