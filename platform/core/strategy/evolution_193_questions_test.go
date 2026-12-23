package strategy

import (
	"reflect"
	"strings"
	"testing"
)

func TestFilterQuestions(t *testing.T) {
	longAnswer := strings.Repeat("x", Evolution193C1MaxAnswerLength+10)
	questions := []Evolution193C1Question{
		{ID: "q1", Text: "What is 1+1?", Answer: "2", Difficulty: "easy"},
		{ID: "q1", Text: "What is 2+2?", Answer: "4", Difficulty: "easy"},
		{ID: "q2", Text: "What is 3+3?", Answer: longAnswer, Difficulty: "medium"},
	}

	accepted, rejected := Evolution193C1Filter(questions)

	// Expected: first q1 accepted, second q1 duplicate rejected, q2 rejected due to long answer
	expectedAccepted := []Evolution193C1Question{{ID: "q1", Text: "What is 1+1?", Answer: "2", Difficulty: "easy"}}
	expectedRejected := []Evolution193C1Question{
		{ID: "q1", Text: "What is 2+2?", Answer: "4", Difficulty: "easy"},
		{ID: "q2", Text: "What is 3+3?", Answer: longAnswer, Difficulty: "medium"},
	}

	if !reflect.DeepEqual(accepted, expectedAccepted) {
		t.Fatalf("expected accepted %v, got %v", expectedAccepted, accepted)
	}
	if !reflect.DeepEqual(rejected, expectedRejected) {
		t.Fatalf("expected rejected %v, got %v", expectedRejected, rejected)
	}
}
