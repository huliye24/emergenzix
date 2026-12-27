package strategy

import (
	"math"
	"testing"
)

func kilmt09CloseEnough(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestKILMT09ExpandLegalPrior(t *testing.T) {
	cases := []struct {
		name        string
		prior       []float64
		legalMask   []bool
		want        []float64
		shouldError bool
	}{
		{
			name:      "normal case",
			prior:     []float64{0.1, 0.3, 0.6},
			legalMask: []bool{true, false, true},
			want:      []float64{1.0 / 7.0, 6.0 / 7.0},
		},
		{
			name:        "no legal support",
			prior:       []float64{0.0, 0.0},
			legalMask:   []bool{true, true},
			shouldError: true,
		},
		{
			name:        "mismatched lengths",
			prior:       []float64{0.2, 0.8},
			legalMask:   []bool{true},
			shouldError: true,
		},
		{
			name:        "all actions illegal",
			prior:       []float64{0.4, 0.6},
			legalMask:   []bool{false, false},
			shouldError: true,
		},
		{
			name:        "empty prior",
			prior:       []float64{},
			legalMask:   []bool{},
			shouldError: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := KILMT09ExpandLegalPrior(tc.prior, tc.legalMask)
			if tc.shouldError {
				if err == nil {
					t.Fatalf("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("got length %d want %d", len(got), len(tc.want))
			}
			for i, v := range got {
				if !kilmt09CloseEnough(v, tc.want[i], 1e-9) {
					t.Fatalf("index %d: got %v want %v", i, v, tc.want[i])
				}
			}
		})
	}
}
