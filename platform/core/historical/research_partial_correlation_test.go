package historical

import (
	"math"
	"testing"
)

// helper to compare floats with tolerance
func T900x181close(a, b, tol float64) bool {
	if a == b {
		return true
	}
	diff := math.Abs(a - b)
	if diff <= tol {
		return true
	}
	return false
}

func T900x181copySlice(s []float64) []float64 {
	cp := make([]float64, len(s))
	copy(cp, s)
	return cp
}

func TestT900x181ComputePartialCorrelation(t *testing.T) {
	tests := []struct {
		name        string
		x, y, z     []float64
		wantStatus  string
		wantPartial float64
		wantSubset  bool // whether to expect a specific partial value
	}{
		{
			name:        "orthogonal control",
			x:           []float64{1, 2, 3, 4, 5},
			y:           []float64{1, 2, 3, 4, 5},
			z:           []float64{0, 1, 0, 1, 0},
			wantStatus:  "ok",
			wantPartial: 1.0,
			wantSubset:  true,
		},
		{
			name: "shared control reference",
			x:    []float64{1, 2, 3, 4, 5},
			y:    []float64{2, 4, 6, 8, 10},
			// z that is nearly perfectly collinear with x and y
			z:          []float64{1.000000000001, 2.000000000002, 3.000000000003, 4.000000000004, 5.000000000005},
			wantStatus: "collinear",
			wantSubset: false,
		},
		{
			name:       "constant series",
			x:          []float64{1, 1, 1, 1, 1},
			y:          []float64{2, 3, 4, 5, 6},
			z:          []float64{7, 8, 9, 10, 11},
			wantStatus: "constant",
		},
		{
			name:       "near collinear control",
			x:          []float64{1, 2, 3, 4, 5},
			y:          []float64{2, 4, 6, 8, 10},
			z:          []float64{1.000000000001, 2.000000000002, 3.000000000003, 4.000000000004, 5.000000000005},
			wantStatus: "collinear",
		},
		{
			name:       "mismatch lengths",
			x:          []float64{1, 2, 3},
			y:          []float64{1, 2},
			z:          []float64{1, 2, 3},
			wantStatus: "mismatch",
		},
		{
			name:       "nonfinite values",
			x:          []float64{1, 2, math.NaN()},
			y:          []float64{1, 2, 3},
			z:          []float64{1, 2, 3},
			wantStatus: "nonfinite",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			// keep copies to check immutability
			xCopy := T900x181copySlice(tt.x)
			yCopy := T900x181copySlice(tt.y)
			zCopy := T900x181copySlice(tt.z)

			res := T900x181ComputePartialCorrelation(tt.x, tt.y, tt.z)

			if res.Status != tt.wantStatus {
				t.Fatalf("expected status %s, got %s", tt.wantStatus, res.Status)
			}
			if tt.wantSubset {
				if res.Status == "ok" {
					target := tt.wantPartial
					if !T900x181close(res.Partial, target, 1e-12) {
						t.Fatalf("partial %v not close to target %v", res.Partial, target)
					}
				}
			}
			// verify no slice mutation
			if !T900x181partialCorrelationEqualSlices(xCopy, tt.x) || !T900x181partialCorrelationEqualSlices(yCopy, tt.y) || !T900x181partialCorrelationEqualSlices(zCopy, tt.z) {
				t.Fatalf("input slices were mutated")
			}
		})
	}
}

func T900x181partialCorrelationEqualSlices(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if math.Float64bits(a[i]) != math.Float64bits(b[i]) {
			return false
		}
	}
	return true
}
