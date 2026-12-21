package state64

import (
	"math"
	"testing"
)

func floatApproxEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestPhaseCalibration_Evaluate(t *testing.T) {
	tests := []struct {
		name      string
		candidate map[string]int
		fixed     map[string]int
		labels    map[string]int
		wantErr   bool
		want      *PhaseCalibrationResult
	}{
		{
			name:      "perfect match",
			candidate: map[string]int{"a": 7000, "b": 8000},
			fixed:     map[string]int{"a": 7000, "b": 8000},
			labels:    map[string]int{"a": 7000, "b": 8000},
			wantErr:   false,
			want: &PhaseCalibrationResult{
				Count:   2,
				CandSE:  0,
				FixedSE: 0,
				Diff:    0,
			},
		},
		{
			name:      "constant baseline",
			candidate: map[string]int{"a": 5000, "b": 5000},
			fixed:     map[string]int{"a": 5000, "b": 5000},
			labels:    map[string]int{"a": 7000, "b": 8000},
			wantErr:   false,
			want: &PhaseCalibrationResult{
				Count:   2,
				CandSE:  13000000,
				FixedSE: 13000000,
				Diff:    0,
			},
		},
		{
			name:      "inverted forecast",
			candidate: map[string]int{"a": 3000, "b": 2500},
			fixed:     map[string]int{"a": 3000, "b": 2500},
			labels:    map[string]int{"a": 7000, "b": 7500},
			wantErr:   false,
			want: &PhaseCalibrationResult{
				Count:   2,
				CandSE:  41000000,
				FixedSE: 41000000,
				Diff:    0,
			},
		},
		{
			name:      "missing label",
			candidate: map[string]int{"a": 7000, "b": 8000},
			fixed:     map[string]int{"a": 7000, "b": 8000},
			labels:    map[string]int{"a": 7000},
			wantErr:   true,
		},
		{
			name:      "forecast out of range",
			candidate: map[string]int{"a": 12000, "b": 8000},
			fixed:     map[string]int{"a": 12000, "b": 8000},
			labels:    map[string]int{"a": 7000, "b": 7500},
			wantErr:   true,
		},
		{
			name:      "permutation",
			candidate: map[string]int{"b": 8000, "a": 7000},
			fixed:     map[string]int{"b": 8000, "a": 7000},
			labels:    map[string]int{"b": 8000, "a": 7000},
			wantErr:   false,
			want: &PhaseCalibrationResult{
				Count:   2,
				CandSE:  0,
				FixedSE: 0,
				Diff:    0,
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := PhaseCalibration{}.Evaluate(tc.candidate, tc.fixed, tc.labels)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error but got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Count != tc.want.Count {
				t.Fatalf("count mismatch: got %d want %d", res.Count, tc.want.Count)
			}
			if !floatApproxEqual(res.CandSE, tc.want.CandSE, 1e-6) {
				t.Fatalf("CandSE mismatch: got %f want %f", res.CandSE, tc.want.CandSE)
			}
			if !floatApproxEqual(res.FixedSE, tc.want.FixedSE, 1e-6) {
				t.Fatalf("FixedSE mismatch: got %f want %f", res.FixedSE, tc.want.FixedSE)
			}
			if !floatApproxEqual(res.Diff, tc.want.Diff, 1e-6) {
				t.Fatalf("Diff mismatch: got %f want %f", res.Diff, tc.want.Diff)
			}
		})
	}
}
