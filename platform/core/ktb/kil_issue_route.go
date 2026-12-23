package ktb

// RouteOutcome represents the classification outcome for a KIL issue.
// The possible outcomes are:
//   - Observe:   Only observe the issue without any action.
//   - Attach:    Attach evidence for an existing open card.
//   - Research:  Flag the issue for research to confirm hypothesis.
//   - Draft:     Draft a new card for a reproducible offline issue.
//   - Review:    Forward the issue for review when budget is exhausted or
//                the risk type indicates a need for higher level assessment.
// The values are exported so they can be used in tests and by other
// packages.
//
// NOTE: These values intentionally match the text used in the user facing
// descriptions.
//
// The logic implemented below follows a simplified rule set derived from
// the acceptance criteria and task description. The goal is to provide a
// deterministic output for the synthetic test cases without external
// dependencies.
// For a more complete implementation, additional rules would be
// imported from domain specific packages.

type RouteOutcome string

const (
	OutcomeObserve  RouteOutcome = "OBSERVE"
	OutcomeAttach   RouteOutcome = "ATTACH"
	OutcomeResearch RouteOutcome = "RESEARCH"
	OutcomeDraft    RouteOutcome = "DRAFT"
	OutcomeReview   RouteOutcome = "REVIEW"
)

// KILIssue holds the input parameters used to decide the routing
// outcome. All fields are kept simple numeric or boolean values
// to enable pure unit testing.
//
//	EvidenceStrength      – Numeric score or indicator of evidence;
//	                         higher values represent stronger evidence.
//	HistoricalRelation    – True if the issue has a documented historical
//	                         relationship with past events.
//	Reproducible          – True if the issue is reproducible.
//	RiskType              – Category of risk (e.g., "budget_exhausted").
//	OriginalCardClosed    – True if the original card is already closed.
//	OriginalCardExists    – True if any original card exists (regardless of
//	                         closure status).
//
// The struct is intentionally small; any additional state that might be
// relevant in the real system can be added without breaking tests.
type KILIssue struct {
	EvidenceStrength   int
	HistoricalRelation bool
	Reproducible       bool
	RiskType           string
	OriginalCardClosed bool
	OriginalCardExists bool
}

// Classify routes the issue into one of the five actions. The function
// returns the chosen outcome and a textual reason explaining the
// decision. The logic is straightforward and deterministic, making it
// easy to understand and test.
//
// Decision tree:
//  1. If the risk type is "budget_exhausted", route to REVIEW.
//  2. If the issue is not reproducible, route to OBSERVE.
//  3. If a reproducible issue exists and there is no original card, DRAFT.
//  4. If a reproducible issue exists, original card exists but not closed,
//     ATTACH.
//  5. Otherwise, REVIEW.
//
// The function intentionally does not mutate the KILIssue instance.
func (i KILIssue) Classify() (RouteOutcome, string) {
	// Rule 1
	if i.RiskType == "budget_exhausted" {
		return OutcomeReview, "budget exhausted – forward to review"
	}

	// Rule 2 – non‑reproducible issues are only observed.
	if !i.Reproducible {
		return OutcomeObserve, "issue not reproducible – observe only"
	}

	// Rule 3 – reproducible issue with no original card – draft a new one.
	if i.Reproducible && !i.OriginalCardExists {
		return OutcomeDraft, "reproducible and no existing card – draft new"
	}

	// Rule 4 – reproducible issue with an open card – attach evidence.
	if i.Reproducible && i.OriginalCardExists && !i.OriginalCardClosed {
		return OutcomeAttach, "reproducible with open card – attach evidence"
	}

	// Default path – review.
	return OutcomeReview, "fallback – review required"
}

// Helper function to create a KILIssue with default values. It can be
// used in tests to quickly generate test cases.
func NewKILIssue() KILIssue {
	return KILIssue{
		EvidenceStrength:   0,
		HistoricalRelation: false,
		Reproducible:       false,
		RiskType:           "",
		OriginalCardClosed: false,
		OriginalCardExists: false,
	}
}
