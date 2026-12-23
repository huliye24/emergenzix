package strategy

// Night167C1IndependentBudget encapsulates logic for a
// “独立预算” check referenced by ticket T167.1.  It models a very
// lightweight, stateless decision engine that evaluates a single
// budget figure and returns whether that budget is allowed for the
// next execution step.
//
// The prefix Night167C1 follows the project convention for new
// identifiers.  The implementation is intentionally minimal – the
// repository does not provide a concrete trading rule graph, so we
// simply expose two methods that map directly to the acceptance
// criteria.
//
// 1.  Evaluate checks that the supplied budget is non‑negative and
//     falls within a predefined maximum (arbitrary 1 000 000 for this
//     example).
// 2.  NextPlan returns a deterministic plan string when the budget
//     is acceptable.  The plan string is only a placeholder for the
//     real trading logic.
//
// These helpers mirror the pattern used in other strategy files such as
// Brain178C1 and provide a foundation for future, more sophisticated
// checks.

import "fmt"

// Night167C1Budget holds the parameters for a single budget check.
type Night167C1Budget struct {
	// Raw amount for this execution step.
	Amount float64
	// MaxAllowed sets an upper bound for the budget.  It can be
	// configured by callers; the zero value defaults to 1e6.
	MaxAllowed float64
}

// NewNight167C1Budget initializes a budget with an optional max ceiling.
func NewNight167C1Budget(amount float64, max ...float64) *Night167C1Budget {
	b := &Night167C1Budget{Amount: amount}
	if len(max) > 0 {
		b.MaxAllowed = max[0]
	} else {
		b.MaxAllowed = 1_000_000
	}
	return b
}

// Evaluate reports whether the budget is within acceptable bounds.
// It guards against negative values and values exceeding MaxAllowed.
func (b *Night167C1Budget) Evaluate() bool {
	if b.Amount < 0 {
		return false
	}
	if b.Amount > b.MaxAllowed {
		return false
	}
	return true
}

// NextPlan returns a deterministic plan description that represents the
// next execution step.  The content is a simple string form of the
// amount that will be used when Evaluate succeeds.
func (b *Night167C1Budget) NextPlan() string {
	if !b.Evaluate() {
		return "budget invalid"
	}
	return fmt.Sprintf("plan for %.2f", b.Amount)
}

// ReasonForRejection provides a human readable explanation for failed
// evaluations.  It is useful in logs and for external tooling
// that may need to surface the reason to operators.
func (b *Night167C1Budget) ReasonForRejection() string {
	if b.Amount < 0 {
		return "negative budget"
	}
	if b.Amount > b.MaxAllowed {
		return "budget exceeds max allowed"
	}
	return "unknown rejection"
}

// End of file
