package strategy

// StopPolicyFlags represents the atomic conditions available to the decision engine.
// All fields are exported booleans.
type StopPolicyFlags struct {
	IntegrityFailure          bool
	Leakage                   bool
	ExceededBudget            bool
	ExhaustedNovelty          bool
	UncertainEvidence         bool
	ExplicitValidationSuccess bool
}

// StopPolicyDecision encapsulates the decision outcome. Reasons are returned
// in priority order and Action is one of quarantine, stop, collect,
// next_training_trial, offline_review, or empty when no flag is set.
type StopPolicyDecision struct {
	Reasons []string
	Action  string
}

const (
	stopPolicyActionQuarantine        = "quarantine"
	stopPolicyActionStop              = "stop"
	stopPolicyActionCollect           = "collect"
	stopPolicyActionNextTrainingTrial = "next_training_trial"
	stopPolicyActionOfflineReview     = "offline_review"
)

// StopPolicyApply evaluates the supplied flags. It is pure, reads no
// environment and performs no I/O. Integrity always dominates every score and
// no branch can return a deployment action.
func StopPolicyApply(flags StopPolicyFlags) StopPolicyDecision {
	reasons := make([]string, 0, 6)
	action := ""

	if flags.IntegrityFailure {
		reasons = append(reasons, "IntegrityFailure")
		if action == "" {
			action = stopPolicyActionQuarantine
		}
	}
	if flags.Leakage {
		reasons = append(reasons, "Leakage")
		if action == "" {
			action = stopPolicyActionStop
		}
	}
	if flags.ExceededBudget {
		reasons = append(reasons, "ExceededBudget")
		if action == "" {
			action = stopPolicyActionStop
		}
	}
	if flags.ExhaustedNovelty {
		reasons = append(reasons, "ExhaustedNovelty")
		if action == "" {
			action = stopPolicyActionCollect
		}
	}
	if flags.UncertainEvidence {
		reasons = append(reasons, "UncertainEvidence")
		if action == "" {
			action = stopPolicyActionOfflineReview
		}
	}
	if flags.ExplicitValidationSuccess {
		reasons = append(reasons, "ExplicitValidationSuccess")
		if action == "" {
			action = stopPolicyActionNextTrainingTrial
		}
	}
	return StopPolicyDecision{Reasons: reasons, Action: action}
}
