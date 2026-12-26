package strategy

import "testing"

func TestOutcomeSupport(t *testing.T) {
	tests := []struct {
		cand Candidate
		want string
	}{
		{Candidate{"c1", 10, 5, false, true}, OutcomeSkipMinNotional},
		{Candidate{"c2", 0, 2, true, true}, OutcomeDuplicateID},
		{Candidate{"c3", 0, 0, false, true}, OutcomeInvalidData},
		{Candidate{"c4", 0, 0.5, false, true}, OutcomePartialFill},
		{Candidate{"c5", 0, 2, false, true}, OutcomeFullFill},
		{Candidate{"c6", 0, 2, false, false}, OutcomeInvalidData},
	}
	for _, tt := range tests {
		got := OutcomeSupport(tt.cand)
		if got != tt.want {
			t.Errorf("OutcomeSupport(%+v) = %s, want %s", tt.cand, got, tt.want)
		}
	}
}
