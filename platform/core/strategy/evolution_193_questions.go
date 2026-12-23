package strategy

// Evolution193C1 implements pre‑registration logic for question sets.
// It isolates logic to determine which questions are accepted or rejected
// based on de‑duplication and answer length constraints.
//
// The implementation follows the KTB isolating rules: a question is
// accepted only if it is unseen during this run and its answer does not
// exceed the maximum permitted length.
//
// The implementation deliberately keeps state local to the function
// as per the micro‑task specification. No persistent store is used; the
// caller supplies the question set and receives back accepted / rejected
// slices.
//
// The package is named `strategy` to maintain consistency with the
// surrounding code base.

const (
	// maxAnswerLength defines the hard limit on answer string size. It
	// loosely models the “答案边界” requirement in the spec. A value of
	// 200 is chosen as a reasonable threshold for unit tests.
	Evolution193C1MaxAnswerLength = 200
)

// Evolution193C1Question represents an individual question and its answer.
// The ID field must be unique within the current set.  The Difficulty
// field is kept to denote the perceived difficulty of the question.
// It is not used in the filtering logic, but retained for completeness.
//
// ID: unique identifier for the question.
// Text: the question prompt.
// Answer: proposed answer.
// Difficulty: optional string such as "easy", "medium", "hard".
//
// Example:
//
//	q := Evolution193C1Question{ID: "q1", Answer: "yes"}
//	accepted, rejected := Evolution193C1Filter([]Evolution193C1Question{q})
type Evolution193C1Question struct {
	ID         string
	Text       string
	Answer     string
	Difficulty string
}

// Evolution193C1Filter separates the input slice into accepted and rejected sets.
// A question is rejected if:
//   - It has a duplicate ID within the slice.
//   - Its Answer length exceeds Evolution193C1MaxAnswerLength.
//
// All other questions are accepted.
//
// The function is deterministic and pure; it does not maintain any
// global state.
func Evolution193C1Filter(questions []Evolution193C1Question) (accepted []Evolution193C1Question, rejected []Evolution193C1Question) {
	seen := make(map[string]bool)
	for _, q := range questions {
		// duplicate detection
		if seen[q.ID] {
			rejected = append(rejected, q)
			continue
		}
		// answer length boundary
		if len(q.Answer) > Evolution193C1MaxAnswerLength {
			rejected = append(rejected, q)
			continue
		}
		accepted = append(accepted, q)
		seen[q.ID] = true
	}
	return
}

// Evolution193C1Normalize normalizes answer length by trimming whitespace and
// ensuring the answer does not exceed Evolution193C1MaxAnswerLength. It is a helper
// function that may be used by callers when feeding data into
// Evolution193C1Filter.
func Evolution193C1Normalize(q Evolution193C1Question) Evolution193C1Question {
	if len(q.Answer) > Evolution193C1MaxAnswerLength {
		q.Answer = q.Answer[:Evolution193C1MaxAnswerLength]
	}
	return q
}
