package ktb

import "testing"

func TestKILIssue_Classify(t *testing.T) {
	tests := []struct {
		name        string
		issue       KILIssue
		wantOutcome RouteOutcome
		wantReason  string
	}{
		{
			name:        "budget exhausted review",
			issue:       KILIssue{RiskType: "budget_exhausted"},
			wantOutcome: OutcomeReview,
			wantReason:  "budget exhausted – forward to review",
		},
		{
			name:        "non reproducible observe",
			issue:       KILIssue{Reproducible: false},
			wantOutcome: OutcomeObserve,
			wantReason:  "issue not reproducible – observe only",
		},
		{
			name:        "reproducible no card draft",
			issue:       KILIssue{Reproducible: true, OriginalCardExists: false},
			wantOutcome: OutcomeDraft,
			wantReason:  "reproducible and no existing card – draft new",
		},
		{
			name:        "reproducible open card attach",
			issue:       KILIssue{Reproducible: true, OriginalCardExists: true, OriginalCardClosed: false},
			wantOutcome: OutcomeAttach,
			wantReason:  "reproducible with open card – attach evidence",
		},
		{
			name:        "reproducible closed card review fallback",
			issue:       KILIssue{Reproducible: true, OriginalCardExists: true, OriginalCardClosed: true},
			wantOutcome: OutcomeReview,
			wantReason:  "fallback – review required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotReason := tt.issue.Classify()
			if got != tt.wantOutcome {
				t.Fatalf("expected outcome %s, got %s", tt.wantOutcome, got)
			}
			if gotReason != tt.wantReason {
				t.Fatalf("expected reason %q, got %q", tt.wantReason, gotReason)
			}
		})
	}
}
