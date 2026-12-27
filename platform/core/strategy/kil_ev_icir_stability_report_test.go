package strategy

import (
	"math"
	"testing"
)

func kilev03ApproxEqual(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestKILEV03ComputeICIR(t *testing.T) {
	tests := []struct {
		name     string
		values   []float64
		known    bool
		expected KILEV03ICReport
	}{
		{
			name:     "alternating signs",
			values:   []float64{-1, 1, -2, 2},
			known:    true,
			expected: KILEV03ICReport{Count: 4}, // mean and std computed below
		},
		{
			name:   "all equal",
			values: []float64{1, 1, 1},
			known:  false,
		},
		{
			name:   "single sample",
			values: []float64{0.5},
			known:  false,
		},
		{
			name:   "contains NaN",
			values: []float64{0.5, math.NaN(), 1.5},
			known:  false,
		},
		{
			name:   "contains Inf",
			values: []float64{0.5, math.Inf(1)},
			known:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := KILEV03ComputeICIR(tc.values)
			if report.Known != tc.known {
				t.Fatalf("expected Known=%v, got %v", tc.known, report.Known)
			}
			if !tc.known {
				return
			}
			// Verify count
			if report.Count != tc.expected.Count {
				t.Fatalf("expected Count=%d, got %d", tc.expected.Count, report.Count)
			}
			// For alternating signs case compute expected mean and std
			if tc.name == "alternating signs" {
				expectedMean := 0.0
				expectedStd := math.Sqrt(10.0 / 3.0) // approx 1.825741858
				expectedICIR := expectedMean / expectedStd
				if !kilev03ApproxEqual(report.Mean, expectedMean, 1e-9) {
					t.Fatalf("mean expected %v, got %v", expectedMean, report.Mean)
				}
				if !kilev03ApproxEqual(report.Std, expectedStd, 1e-6) {
					t.Fatalf("std expected %v, got %v", expectedStd, report.Std)
				}
				if !kilev03ApproxEqual(report.ICIR, expectedICIR, 1e-9) {
					t.Fatalf("ICIR expected %v, got %v", expectedICIR, report.ICIR)
				}
				// Fractions
				if !kilev03ApproxEqual(report.PosFrac, 0.5, 1e-9) {
					t.Fatalf("posfrac expected 0.5, got %v", report.PosFrac)
				}
				if !kilev03ApproxEqual(report.NegFrac, 0.5, 1e-9) {
					t.Fatalf("negfrac expected 0.5, got %v", report.NegFrac)
				}
			}
		})
	}
}
