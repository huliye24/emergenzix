package historical

import (
	"math"
	"testing"
)

func TestFailureFeedbackEvidenceValidation(t *testing.T) {
	base := FailureFeedback{
		StrategyID: "S1", StrategyVersion: "v1", BaselineID: "B1", DatasetID: "D1", SplitID: "SPLIT1",
		EvidenceSource: "historical", OutOfSampleWindow: "2023-01-01/2023-06-30",
		SampleCount: 20, NetAdvLower: 5, NetAdvUpper: 10, PreRegisteredFloor: 4,
		DataIntegrityOK: true, CostCoverageOK: true, ComparisonValid: true,
	}
	cases := []struct {
		name   string
		mutate func(*FailureFeedback)
	}{
		{"unknown source", func(f *FailureFeedback) { f.EvidenceSource = "live" }},
		{"reversed bounds", func(f *FailureFeedback) { f.NetAdvLower, f.NetAdvUpper = 10, 5 }},
		{"malformed window", func(f *FailureFeedback) { f.OutOfSampleWindow = "not-a-window" }},
		{"reversed window", func(f *FailureFeedback) { f.OutOfSampleWindow = "2023-06-30/2023-01-01" }},
		{"nonfinite floor", func(f *FailureFeedback) { f.PreRegisteredFloor = math.NaN() }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := base
			tc.mutate(&f)
			if got := f.Evaluate(); got != FailureFailed {
				t.Fatalf("expected FailureFailed, got %s", got)
			}
		})
	}
}

func TestFailureFeedbackEvaluate(t *testing.T) {
	tests := []struct {
		name   string
		fb     FailureFeedback
		want   FailureVerdict
		reason string
	}{
		{
			name: "supported: lower > floor",
			fb: FailureFeedback{
				StrategyID:         "S1",
				StrategyVersion:    "v1",
				BaselineID:         "B1",
				DatasetID:          "D1",
				SplitID:            "SPLIT1",
				EvidenceSource:     "historical",
				OutOfSampleWindow:  "2023-01-01/2023-06-30",
				SampleCount:        20,
				NetAdvLower:        5.0,
				NetAdvUpper:        10.0,
				PreRegisteredFloor: 4.0,
				RiskLimitBreached:  false,
				DataIntegrityOK:    true,
				CostCoverageOK:     true,
				ComparisonValid:    true,
			},
			want: FailureSupported,
		},
		{
			name: "failure below floor",
			fb: FailureFeedback{
				StrategyID:         "S2",
				StrategyVersion:    "v1",
				BaselineID:         "B2",
				DatasetID:          "D2",
				SplitID:            "SPLIT2",
				EvidenceSource:     "historical",
				OutOfSampleWindow:  "2023-07-01/2023-12-31",
				SampleCount:        30,
				NetAdvLower:        1.0,
				NetAdvUpper:        3.0,
				PreRegisteredFloor: 3.0,
				RiskLimitBreached:  false,
				DataIntegrityOK:    true,
				CostCoverageOK:     true,
				ComparisonValid:    true,
			},
			want: FailureFailed,
		},
		{
			name: "inconclusive cross floor",
			fb: FailureFeedback{
				StrategyID:         "S3",
				StrategyVersion:    "v1",
				BaselineID:         "B3",
				DatasetID:          "D3",
				SplitID:            "SPLIT3",
				EvidenceSource:     "historical",
				OutOfSampleWindow:  "2024-01-01/2024-06-30",
				SampleCount:        50,
				NetAdvLower:        2.5,
				NetAdvUpper:        4.5,
				PreRegisteredFloor: 3.0,
				RiskLimitBreached:  false,
				DataIntegrityOK:    true,
				CostCoverageOK:     true,
				ComparisonValid:    true,
			},
			want: FailureUncertain,
		},
		{
			name: "invalid: missing data",
			fb: FailureFeedback{
				StrategyID:         "",
				StrategyVersion:    "",
				BaselineID:         "",
				DatasetID:          "",
				SplitID:            "",
				EvidenceSource:     "",
				SampleCount:        0,
				NetAdvLower:        0,
				NetAdvUpper:        0,
				PreRegisteredFloor: 0,
				RiskLimitBreached:  false,
				DataIntegrityOK:    false,
				CostCoverageOK:     false,
				ComparisonValid:    false,
			},
			want: FailureFailed,
		},
		{
			name: "insufficient sample",
			fb: FailureFeedback{
				StrategyID:         "S5",
				StrategyVersion:    "v1",
				BaselineID:         "B5",
				DatasetID:          "D5",
				SplitID:            "SPLIT5",
				EvidenceSource:     "historical",
				SampleCount:        5, // below minimum
				NetAdvLower:        1.0,
				NetAdvUpper:        4.0,
				PreRegisteredFloor: 3.0,
				RiskLimitBreached:  false,
				DataIntegrityOK:    true,
				CostCoverageOK:     true,
				ComparisonValid:    true,
			},
			want: FailureFailed,
		},
		{
			name: "missing cost coverage",
			fb: FailureFeedback{
				StrategyID:         "S6",
				StrategyVersion:    "v1",
				BaselineID:         "B6",
				DatasetID:          "D6",
				SplitID:            "SPLIT6",
				EvidenceSource:     "historical",
				SampleCount:        20,
				NetAdvLower:        5.0,
				NetAdvUpper:        10.0,
				PreRegisteredFloor: 4.0,
				RiskLimitBreached:  false,
				DataIntegrityOK:    true,
				CostCoverageOK:     false,
				ComparisonValid:    true,
			},
			want: FailureFailed,
		},
		{
			name: "risk breach (even though support positive)",
			fb: FailureFeedback{
				StrategyID:         "S7",
				StrategyVersion:    "v1",
				BaselineID:         "B7",
				DatasetID:          "D7",
				SplitID:            "SPLIT7",
				EvidenceSource:     "historical",
				SampleCount:        20,
				NetAdvLower:        5.0,
				NetAdvUpper:        10.0,
				PreRegisteredFloor: 4.0,
				RiskLimitBreached:  true,
				DataIntegrityOK:    true,
				CostCoverageOK:     true,
				ComparisonValid:    true,
			},
			want: FailureFailed,
		},
		{
			name: "NaN bound",
			fb: FailureFeedback{
				StrategyID:         "S8",
				StrategyVersion:    "v1",
				BaselineID:         "B8",
				DatasetID:          "D8",
				SplitID:            "SPLIT8",
				EvidenceSource:     "historical",
				SampleCount:        20,
				NetAdvLower:        math.NaN(),
				NetAdvUpper:        10.0,
				PreRegisteredFloor: 4.0,
				RiskLimitBreached:  false,
				DataIntegrityOK:    true,
				CostCoverageOK:     true,
				ComparisonValid:    true,
			},
			want: FailureFailed,
		},
		{
			name: "Inf bound",
			fb: FailureFeedback{
				StrategyID:         "S9",
				StrategyVersion:    "v1",
				BaselineID:         "B9",
				DatasetID:          "D9",
				SplitID:            "SPLIT9",
				EvidenceSource:     "historical",
				SampleCount:        20,
				NetAdvLower:        5.0,
				NetAdvUpper:        math.Inf(1),
				PreRegisteredFloor: 4.0,
				RiskLimitBreached:  false,
				DataIntegrityOK:    true,
				CostCoverageOK:     true,
				ComparisonValid:    true,
			},
			want: FailureFailed,
		},
		{
			name: "synthetic evidence source",
			fb: FailureFeedback{
				StrategyID:         "S10",
				StrategyVersion:    "v1",
				BaselineID:         "B10",
				DatasetID:          "D10",
				SplitID:            "SPLIT10",
				EvidenceSource:     "synthetic",
				OutOfSampleWindow:  "2024-01-01/2024-06-30",
				SampleCount:        25,
				NetAdvLower:        6.0,
				NetAdvUpper:        11.0,
				PreRegisteredFloor: 5.0,
				RiskLimitBreached:  false,
				DataIntegrityOK:    true,
				CostCoverageOK:     true,
				ComparisonValid:    true,
			},
			want: FailureSupported,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.fb.Evaluate()
			if got != tt.want {
				t.Fatalf("expected %s, got %s", tt.want, got)
			}
		})
	}
}
