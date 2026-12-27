package strategy

import (
	"math"
	"testing"
)

const kilsr11Eps = 1e-9

func kilsr11Close(a, b float64) bool {
	return math.Abs(a-b) < kilsr11Eps
}

func TestKILSR11RiskSeekingTailReward(t *testing.T) {
	tests := []struct {
		name          string
		rewards       []float64
		topFrac       float64
		wantSelected  float64
		wantBaseline  float64
		wantTailCount int
		wantDenom     int
		wantErr       bool
	}{
		{"unique values", []float64{1, 2, 3, 4, 5}, 0.2, 5, 3, 1, 5, false},
		{"ties same", []float64{5, 5, 5, 2, 1}, 0.2, 5, 3.6, 3, 5, false},
		{"negative values", []float64{-5, -4, -3}, 0.33, -3, -4, 1, 3, false},
		{"top fraction 1", []float64{1, 2, 3}, 1.0, 1, 2, 3, 3, false},
		{"outlier high", []float64{3, 1, 4, 2, 100}, 0.25, 100, 22, 1, 5, false},
		{"nonfinite", []float64{1, math.NaN(), 3}, 0.5, 0, 0, 0, 0, true},
	}

	for _, tc := range tests {
		res, err := KILSR11ComputeTailReward(tc.rewards, tc.topFrac)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("%s: expected error, got nil", tc.name)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%s: unexpected error %v", tc.name, err)
		}
		if !kilsr11Close(res.Selected, tc.wantSelected) {
			t.Fatalf("%s: selected %v want %v", tc.name, res.Selected, tc.wantSelected)
		}
		if !kilsr11Close(res.Baseline, tc.wantBaseline) {
			t.Fatalf("%s: baseline %v want %v", tc.name, res.Baseline, tc.wantBaseline)
		}
		if res.TailCount != tc.wantTailCount {
			t.Fatalf("%s: tail count %d want %d", tc.name, res.TailCount, tc.wantTailCount)
		}
		if res.Denominator != tc.wantDenom {
			t.Fatalf("%s: denom %d want %d", tc.name, res.Denominator, tc.wantDenom)
		}
	}
}
