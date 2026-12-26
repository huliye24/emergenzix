package historical

import (
	"math"
	"testing"
)

func TestEvaluateCrossSection(t *testing.T) {
	label10 := 10.0
	label20 := 20.0
	tests := []struct {
		name         string
		assets       []Asset
		minCount     int
		minVar       float64
		allowTies    bool
		wantFit      bool
		wantEmp      int
		wantDistinct int
		wantVar      float64
	}{
		{
			name:         "single asset insufficient count",
			assets:       []Asset{{Factor: 1.0, Label: &label10}},
			minCount:     2,
			minVar:       0,
			allowTies:    true,
			wantFit:      false,
			wantEmp:      1,
			wantDistinct: 1,
			wantVar:      0,
		},
		{
			name:         "tie allowed passes",
			assets:       []Asset{{Factor: 1.0, Label: &label10}, {Factor: 1.0, Label: &label20}},
			minCount:     2,
			minVar:       0,
			allowTies:    true,
			wantFit:      true,
			wantEmp:      2,
			wantDistinct: 1,
			wantVar:      0,
		},
		{
			name:         "tie disallowed fails",
			assets:       []Asset{{Factor: 1.0, Label: &label10}, {Factor: 1.0, Label: &label20}},
			minCount:     2,
			minVar:       0,
			allowTies:    false,
			wantFit:      false,
			wantEmp:      2,
			wantDistinct: 1,
			wantVar:      0,
		},
		{
			name:         "distinct values passes",
			assets:       []Asset{{Factor: 1.0, Label: &label10}, {Factor: 2.0, Label: &label20}},
			minCount:     2,
			minVar:       0,
			allowTies:    false,
			wantFit:      true,
			wantEmp:      2,
			wantDistinct: 2,
			wantVar:      0.25,
		},
		{
			name:         "insufficient variance fails",
			assets:       []Asset{{Factor: 1.0, Label: &label10}, {Factor: 1.0, Label: &label20}},
			minCount:     2,
			minVar:       0.1,
			allowTies:    true,
			wantFit:      false,
			wantEmp:      2,
			wantDistinct: 1,
			wantVar:      0,
		},
		{
			name:         "missing label excluded",
			assets:       []Asset{{Factor: 1.0, Label: &label10}, {Factor: 2.0, Label: nil}},
			minCount:     2,
			minVar:       0,
			allowTies:    true,
			wantFit:      false, // only 1 eligible
			wantEmp:      1,
			wantDistinct: 1,
			wantVar:      0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EvaluateCrossSection(tt.assets, tt.minCount, tt.minVar, tt.allowTies)
			if got.Fit != tt.wantFit {
				t.Fatalf("expected Fit %v, got %v", tt.wantFit, got.Fit)
			}
			if got.Eligible != tt.wantEmp {
				t.Fatalf("expected Eligible %d, got %d", tt.wantEmp, got.Eligible)
			}
			if got.Distinct != tt.wantDistinct {
				t.Fatalf("expected Distinct %d, got %d", tt.wantDistinct, got.Distinct)
			}
			// allow small floating error
			if math.Abs(got.Variance-tt.wantVar) > 1e-9 {
				t.Fatalf("expected Variance %.6f, got %.6f", tt.wantVar, got.Variance)
			}
		})
	}
}
