package strategy

import "fmt"

// KRAClassicC167 represents a core‑capital versus research‑capital
// isolation check.  The rule is that research capital must never exceed the
// core capital, and both must be non‑negative.  The logic is intentionally
// agnostic to position sizing or execution details – it is a pure
// deterministic helper that can be used in offline tests or as a building
// block for more complex logic.
//
// Naming follows the convention used by other strategy modules: the
// identifier ends with the version number (C167) and the prefix
// "KRAClassic" indicates it is a classic KRA strategy.

// KRAClassicC167 holds the capital amounts for the decision.
type KRAClassicC167 struct {
	CoreCapital     float64
	ResearchCapital float64
}

// NewKRAClassicC167 constructs a new instance.  The caller supplies the
// core‑capital and research‑capital amounts.  No validation is performed at
// construction time – the Evaluate method applies the rules.
func NewKRAClassicC167(core, research float64) *KRAClassicC167 {
	return &KRAClassicC167{CoreCapital: core, ResearchCapital: research}
}

// Evaluate returns true if the period satisfies the isolation rule.
// It guards against negative values and that research capital does not
// exceed core capital.
func (k *KRAClassicC167) Evaluate() bool {
	if k.CoreCapital < 0 || k.ResearchCapital < 0 {
		return false
	}
	if k.ResearchCapital > k.CoreCapital {
		return false
	}
	return true
}

// NextPlan generates a deterministic plan string when Evaluate
// succeeds.  The plan here is a minimal representation – in a real
// system the string would be replaced by an execution graph.  When
// evaluation fails, it returns the literal "rejection".
func (k *KRAClassicC167) NextPlan() string {
	if !k.Evaluate() {
		return "rejection"
	}
	return fmt.Sprintf("plan for research capital %.2f", k.ResearchCapital)
}

// ReasonForRejection provides a human readable explanation for failed
// evaluations.  It is useful for logging and for integration tests.
func (k *KRAClassicC167) ReasonForRejection() string {
	if k.CoreCapital < 0 {
		return "core capital negative"
	}
	if k.ResearchCapital < 0 {
		return "research capital negative"
	}
	if k.ResearchCapital > k.CoreCapital {
		return "research exceeds core capital"
	}
	return "unknown rejection"
}

// End of file
