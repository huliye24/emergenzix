package historical

import (
	"math"
	"testing"
)

func bipowerAlmostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestH191_RealizedVarianceAndBipower(t *testing.T) {
	tests := []struct {
		name         string
		returns      []float64
		expectRV     float64
		expectBV     float64
		expectDiff   float64
		expectExcess float64
		expectErr    bool
	}{
		{
			name:         "zeros",
			returns:      []float64{0, 0, 0, 0},
			expectRV:     0,
			expectBV:     0,
			expectDiff:   0,
			expectExcess: 0,
		},
		{
			name:       "constant",
			returns:    []float64{5, 5, 5, 5},
			expectRV:   100,                // 4*25
			expectBV:   (math.Pi / 2) * 75, // 3 pairs, each 25
			expectDiff: 100 - (math.Pi/2)*75,
			expectExcess: func() float64 {
				d := 100 - (math.Pi/2)*75
				if d > 0 {
					return d
				}
				return 0
			}(),
		},
		{
			name:       "isolated spike",
			returns:    []float64{1, 1, 10, 1, 1},
			expectRV:   104,
			expectBV:   (math.Pi / 2) * 22,
			expectDiff: 104 - (math.Pi/2)*22,
			expectExcess: func() float64 {
				d := 104 - (math.Pi/2)*22
				if d > 0 {
					return d
				}
				return 0
			}(),
		},
		{
			name:       "adjacency same RV different BV",
			returns:    []float64{1, 2, 3},
			expectRV:   14,
			expectBV:   (math.Pi / 2) * 8,
			expectDiff: 14 - (math.Pi/2)*8,
			expectExcess: func() float64 {
				d := 14 - (math.Pi/2)*8
				if d > 0 {
					return d
				}
				return 0
			}(),
		},
		{
			name:       "adjacency permuted BV change",
			returns:    []float64{1, 3, 2},
			expectRV:   14,
			expectBV:   (math.Pi / 2) * 9,
			expectDiff: 14 - (math.Pi/2)*9,
			expectExcess: func() float64 {
				d := 14 - (math.Pi/2)*9
				if d > 0 {
					return d
				}
				return 0
			}(),
		},
		{
			name:      "overflow rv",
			returns:   []float64{math.Sqrt(math.MaxFloat64), math.Sqrt(math.MaxFloat64)},
			expectErr: true,
		},
		{
			name:      "invalid length",
			returns:   []float64{1},
			expectErr: true,
		},
		{
			name:      "NaN value",
			returns:   []float64{0, math.NaN()},
			expectErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := RealizedVarianceAndBipower(tc.returns)
			if tc.expectErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			const tol = 1e-9
			if !bipowerAlmostEqual(res.RV, tc.expectRV, tol) {
				t.Errorf("RV: expected %v got %v", tc.expectRV, res.RV)
			}
			if !bipowerAlmostEqual(res.BV, tc.expectBV, tol) {
				t.Errorf("BV: expected %v got %v", tc.expectBV, res.BV)
			}
			if !bipowerAlmostEqual(res.SignedDifference, tc.expectDiff, tol) {
				t.Errorf("Diff: expected %v got %v", tc.expectDiff, res.SignedDifference)
			}
			if !bipowerAlmostEqual(res.ExcessPositive, tc.expectExcess, tol) {
				t.Errorf("Excess: expected %v got %v", tc.expectExcess, res.ExcessPositive)
			}
		})
	}
}

func TestH191_InputNonMutation(t *testing.T) {
	original := []float64{1.1, -2.2, 3.3, -4.4}
	origCopy := make([]float64, len(original))
	copy(origCopy, original)
	_, err := RealizedVarianceAndBipower(original)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, v := range original {
		if v != origCopy[i] {
			t.Fatalf("input mutated at index %d: %v != %v", i, v, origCopy[i])
		}
	}
}

func TestEqualStepBipower(t *testing.T) {
	for _, ts := range [][]int64{{1, 3}, {2, 1}, {1}, {1, 1}} {
		if _, e := EqualStepBipower(ts, 1, []float64{1, 2}); e == nil {
			t.Fatal(ts)
		}
	}
	r, e := EqualStepBipower([]int64{1, 2, 3}, 1, []float64{2, 0, 2})
	if e != nil || r.RV != 8 || r.BV != 0 {
		t.Fatal(r, e)
	}
	if _, e := RealizedVarianceAndBipower([]float64{7.65e153, 7.65e153, 7.65e153}); e == nil {
		t.Fatal("BV overflow")
	}
}
