package strategy

import "testing"

func TestStopPolicyPriorityAndConflicts(t *testing.T) {
	// Every pair of flags must preserve a deterministic priority and never
	// produce a deployment action.
	flags := []StopPolicyFlags{
		{IntegrityFailure: true},
		{Leakage: true},
		{ExceededBudget: true},
		{ExhaustedNovelty: true},
		{UncertainEvidence: true},
		{ExplicitValidationSuccess: true},
	}
	for i := 0; i < len(flags); i++ {
		for j := i + 1; j < len(flags); j++ {
			combined := StopPolicyFlags{}
			merge := func(dst *StopPolicyFlags, src StopPolicyFlags) {
				dst.IntegrityFailure = dst.IntegrityFailure || src.IntegrityFailure
				dst.Leakage = dst.Leakage || src.Leakage
				dst.ExceededBudget = dst.ExceededBudget || src.ExceededBudget
				dst.ExhaustedNovelty = dst.ExhaustedNovelty || src.ExhaustedNovelty
				dst.UncertainEvidence = dst.UncertainEvidence || src.UncertainEvidence
				dst.ExplicitValidationSuccess = dst.ExplicitValidationSuccess || src.ExplicitValidationSuccess
			}
			merge(&combined, flags[i])
			merge(&combined, flags[j])
			got := StopPolicyApply(combined)
			if got.Action == "" || got.Action == "deploy" || got.Action == "live" {
				t.Fatalf("conflicting flags %+v produced invalid action %q", combined, got.Action)
			}
			if combined.IntegrityFailure && got.Action != stopPolicyActionQuarantine {
				t.Fatalf("integrity must dominate: %+v -> %+v", combined, got)
			}
			if len(got.Reasons) < 2 {
				t.Fatalf("expected both reasons in priority order, got %+v", got)
			}
		}
	}
}

func TestStopPolicyActionTable(t *testing.T) {
	cases := []struct {
		name string
		in   StopPolicyFlags
		want string
	}{
		{"integrity", StopPolicyFlags{IntegrityFailure: true}, stopPolicyActionQuarantine},
		{"leakage", StopPolicyFlags{Leakage: true}, stopPolicyActionStop},
		{"budget", StopPolicyFlags{ExceededBudget: true}, stopPolicyActionStop},
		{"novelty", StopPolicyFlags{ExhaustedNovelty: true}, stopPolicyActionCollect},
		{"uncertain", StopPolicyFlags{UncertainEvidence: true}, stopPolicyActionOfflineReview},
		{"validation", StopPolicyFlags{ExplicitValidationSuccess: true}, stopPolicyActionNextTrainingTrial},
		{"none", StopPolicyFlags{}, ""},
		{"integrity+validation", StopPolicyFlags{IntegrityFailure: true, ExplicitValidationSuccess: true}, stopPolicyActionQuarantine},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := StopPolicyApply(tc.in)
			if got.Action != tc.want {
				t.Fatalf("action=%q want %q", got.Action, tc.want)
			}
		})
	}
}
