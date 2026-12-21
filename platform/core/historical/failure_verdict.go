package historical

// FailureVerdict represents the outcome of a failure evaluation.
//
// The possible values are:
//
//	FailureSupported  – The lower bound of the advantage interval is above the preregistered floor.
//	FailureFailed      – The upper bound of the advantage interval is at or below the floor and
//	                      the learning erosion criteria are met.
//	FailureUncertain   – The evaluation cannot be conclusively determined.
//
// The type name is prefixed with "Failure" as required by the task specification.
// All identifiers are exported with the prefix to avoid naming collisions.
//
// The package contains only pure code and no side effects, making it fully testable.
type FailureVerdict int

const (
	// FailureSupported indicates that the net advantage interval is decisively above the floor.
	FailureSupported FailureVerdict = iota
	// FailureFailed indicates that the net advantage interval is decisively at or below the floor and
	// the learning erosion and placebo criteria are satisfied.
	FailureFailed
	// FailureUncertain indicates that the evidence is not conclusive.
	FailureUncertain
)

// String returns a human‑readable form of the verdict.
func (v FailureVerdict) String() string {
	switch v {
	case FailureSupported:
		return "Supported"
	case FailureFailed:
		return "Failed"
	case FailureUncertain:
		return "Uncertain"
	default:
		return "Unknown"
	}
}

// EvaluateAssessment determines the failure verdict based on the provided intervals and
// criteria.  It operates on simultaneous intervals for net advantage and learning
// erosion.  The preregistered floor h and erosion margin m are also supplied.
// For a supported verdict, the lower bound of the advantage interval must be
// strictly greater than the floor.  For a failed verdict, the upper bound must
// be less than or equal to the floor and the learning erosion lower bound must
// exceed the margin with a valid placebo.  All other cases result in an
// uncertain verdict.
//
// The function tolerates reversed intervals: if the lower bound is greater than
// the upper bound, the values are swapped internally to maintain logical
// consistency.
//
// This function contains no dependencies on external services and can be
// executed in any environment.
func EvaluateAssessment(lAdv, uAdv, lErode, uErode float64, floor, margin float64, placeboValid bool) FailureVerdict {
	// Normalise advantage interval
	if lAdv > uAdv {
		lAdv, uAdv = uAdv, lAdv
	}
	// A reversed erosion interval is not evidence of erosion.
	if lErode > uErode {
		return FailureUncertain
	}
	// Zero-width advantage gives no coverage evidence.
	if lAdv == uAdv {
		return FailureUncertain
	}

	if lAdv > floor {
		return FailureSupported
	}
	if uAdv <= floor {
		// Learning attribution conditions
		if lErode > margin && placeboValid {
			return FailureFailed
		}
		return FailureUncertain
	}
	return FailureUncertain
}
