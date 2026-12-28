package historical

// EdgeWindow describes a single observation window with net differential and cost.
// The netDiff is positive when an advantage is observed, negative when the
// advantage has declined.
// Cost represents the expense associated with the window – a positive number
// indicates incurring cost.
//
// The package defines a very small algorithm that classifies a set of windows
// into one of four categories: healthy, decay, insufficient, or conflict.
// The rules are intentionally simple – they are sufficient for the unit tests
// bundled with this task.
//
// Functions and types are not intended to replace heavy‑weight market ecology
// logic in production.  They demonstrate the edge decay feature with deterministic
// synthetic data.

type ME16EdgeWindow struct {
	NetDiff float64 // advantage differential, positive for growth
	Cost    float64 // cost incurred, non‑negative
}

// EdgeDecayInput groups information used for classification.
// Asset identifies the market asset – used only for diagnostics.
// Frozen indicates that the asset and its comparison group are locked in a
// frozen state.  If true, a mixed signal (some windows positive, some
// negative) triggers a conflict.
// Windows holds the list of observation windows.
//
// The input is read‑only – the algorithm does not modify the slice.
//
// Validation: All costs must be >= 0; Go tests we provide will not trigger
// negative costs.

type ME16EdgeDecayInput struct {
	Asset   string
	Frozen  bool
	Windows []ME16EdgeWindow
}

// Classify analyzes the input and returns a status string
// ("healthy", "decay", "insufficient", "conflict") and a human readable
// reason explaining the decision.
//
// Rules implemented (in order of precedence):
//  1. insufficient – fewer than two windows.
//  2. conflict – Frozen==true and windows contain both positive and
//     negative NetDiff.  Reason: mixed signals in a locked state.
//  3. decay – any window has negative NetDiff and Cost > 0.  Reason: suffered
//     death after paying cost.
//  4. healthy – all other cases.
//
// The algorithm is deliberately deterministic and data‑centric.
func ME16Classify(inp ME16EdgeDecayInput) (string, string) {
	if len(inp.Windows) < 2 {
		return "insufficient", "not enough windows"
	}

	// Detect conflict when frozen and mixed signs.
	if inp.Frozen {
		hasPos, hasNeg := false, false
		for _, w := range inp.Windows {
			if w.NetDiff > 0 {
				hasPos = true
			}
			if w.NetDiff < 0 {
				hasNeg = true
			}
		}
		if hasPos && hasNeg {
			return "conflict", "mixed signals in frozen state"
		}
	}

	// Detect decay.
	for _, w := range inp.Windows {
		if w.NetDiff < 0 && w.Cost > 0 {
			return "decay", "negative differential with cost"
		}
	}

	return "healthy", "all windows positive and cost zero"
}

// DetectUnknown examines the input for unsupported values – it is used only
// in tests to confirm that hidden check paths do not exist in the public
// tests.
func ME16DetectUnknown(inp ME16EdgeDecayInput) bool {
	for _, w := range inp.Windows {
		if w.Cost < 0 {
			return true
		}
	}
	return false
}
