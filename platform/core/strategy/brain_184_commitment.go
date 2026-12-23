package strategy

// Brain184C1Commitment captures an expected outcome before results materialize.
// It isolates the expectation from the subsequent state, enabling deterministic
// comparison when the outcome becomes available.
//
// The Prefix Brain184C1 follows project naming conventions. The struct is
// intentionally minimal to avoid leaking state.

// Brain184C1Commitment holds an expected string that will be compared against
// an actual result.
// It is immutable after construction.

type Brain184C1Commitment struct {
	expected string
}

// NewBrain184C1Commitment creates a commitment with the given expectation.
func NewBrain184C1Commitment(expected string) *Brain184C1Commitment {
	// copy the string to avoid aliasing issues; strings are immutable in Go.
	return &Brain184C1Commitment{expected: expected}
}

// IsSatisfied returns true if the provided actual string matches the
// previously registered expectation.
func (c *Brain184C1Commitment) IsSatisfied(actual string) bool {
	if c == nil {
		return false
	}
	return actual == c.expected
}

// Expected returns the registered expectation. It is read‑only.
func (c *Brain184C1Commitment) Expected() string {
	if c == nil {
		return ""
	}
	return c.expected
}
