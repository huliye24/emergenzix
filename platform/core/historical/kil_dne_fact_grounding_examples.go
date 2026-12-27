package historical

import (
	"fmt"
	"time"
)

// KILDNEDN14FactGroundingExample represents a minimal bounded question/answer/evidence fixture.
// The fields capture exactly the data required by the acceptance criteria:
//
//	– AssertionID: deterministic, unique identifier.
//	– Source, Value, Units, Event: full source by statement.
//	– Availability: whether the fact is currently known.
//	– QueryCutoff: the time at which the query was evaluated.
//	– AnswerSupport: a single token indicating supported status.
//
// All fields are immutable once the struct is constructed.
type KILDNEDN14FactGroundingExample struct {
	AssertionID   string
	Source        string
	Value         string
	Units         string
	Event         string
	Availability  bool
	QueryCutoff   time.Time
	AnswerSupport string // "ANSWERABLE", "UNKNOWN", "CONTRADICTED", "REVISED"
}

// KILDNEDN14Examples returns a deterministic set of two examples used throughout
// the test suite. The first example is fully answerable, the second represents an
// unknown fact.
func KILDNEDN14Examples() []KILDNEDN14FactGroundingExample {
	// deterministic cutoff used by all examples
	cutoff := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	return []KILDNEDN14FactGroundingExample{
		{
			AssertionID:   "KILDNEDN14-EX-001",
			Source:        "FactSourceA",
			Value:         "42",
			Units:         "units",
			Event:         "EventA",
			Availability:  true,
			QueryCutoff:   cutoff,
			AnswerSupport: "ANSWERABLE",
		},
		{
			AssertionID:   "KILDNEDN14-EX-002",
			Source:        "FactSourceB",
			Value:         "?",
			Units:         "unknown",
			Event:         "EventB",
			Availability:  false,
			QueryCutoff:   cutoff,
			AnswerSupport: "UNKNOWN",
		},
	}
}

// Validate returns nil if the example meets all minimal contract rules.
// The function is used by tests to assert correctness.
// It verifies that.
func (f KILDNEDN14FactGroundingExample) Validate() error {
	if f.AssertionID == "" {
		return fmt.Errorf("empty AssertionID")
	}
	if f.Source == "" {
		return fmt.Errorf("empty Source")
	}
	if f.Value == "" {
		return fmt.Errorf("empty Value")
	}
	if f.Units == "" {
		return fmt.Errorf("empty Units")
	}
	if f.Event == "" {
		return fmt.Errorf("empty Event")
	}
	// Allow Availability true or false; nothing else.
	// QueryCutoff must be non-zero.
	if f.QueryCutoff.IsZero() {
		return fmt.Errorf("QueryCutoff is zero")
	}
	// AnswerSupport must be one of expected constants.
	switch f.AnswerSupport {
	case "ANSWERABLE", "UNKNOWN", "CONTRADICTED", "REVISED":
	default:
		return fmt.Errorf("invalid AnswerSupport %s", f.AnswerSupport)
	}
	return nil
}

// The package imports only the standard library; no external dependencies.
