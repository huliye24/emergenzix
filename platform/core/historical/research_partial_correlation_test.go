package historical

import (
	"math"
	"math/rand"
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

func TestT900x181OriginalExtremeCorrelation(t *testing.T) {
	for _, scale := range []float64{1e100, 1e-200} {
		x := []float64{-scale, 0, scale, 0}
		y := append([]float64(nil), x...)
		z := []float64{0, 1, 0, -1}
		r := T900x181ComputePartialCorrelation(x, y, z)
		if r.Status != "ok" || r.Partial != 1 || r.CorrelationXY != 1 || r.CorrelationXZ != 0 || r.CorrelationYZ != 0 {
			t.Fatalf("scale %g: %+v", scale, r)
		}
	}
}

func TestT900x181ExactCollinearityAndBudget(t *testing.T) {
	if r := T900x181ComputePartialCorrelation([]float64{1, 2, 3}, []float64{3, 2, 1}, []float64{1, 2, 3}); r.Status != "collinear" {
		t.Fatal(r)
	}
	x := make([]float64, T900x181MaxPairs+1)
	if r := T900x181ComputePartialCorrelation(x, x, x); r.Status != "budget" {
		t.Fatal(r)
	}
}
func TestT900x181IndependentResidualReference(t *testing.T) {
	// Residualization reference computes least-squares residuals after
	// centering and regressing each variable on z; bounded integer fixtures.
	rng := rand.New(rand.NewSource(181))
	for trial := 0; trial < 100; trial++ {
		x, y, z := make([]float64, 8), make([]float64, 8), make([]float64, 8)
		for i := range x {
			x[i] = float64(rng.Intn(20) - 10)
			y[i] = float64(rng.Intn(20) - 10)
			z[i] = float64(i)
		}
		residual := func(a []float64) ([]float64, bool) {
			ma, mz := 0., 0.
			for i := range a {
				ma += a[i]
				mz += z[i]
			}
			ma /= float64(len(a))
			mz /= float64(len(a))
			c, v := 0., 0.
			for i := range a {
				c += (a[i] - ma) * (z[i] - mz)
				v += (z[i] - mz) * (z[i] - mz)
			}
			if v == 0 {
				return nil, false
			}
			b := c / v
			out := make([]float64, len(a))
			for i := range a {
				out[i] = a[i] - ma - b*(z[i]-mz)
			}
			return out, true
		}
		rx, _ := residual(x)
		ry, _ := residual(y)
		xx, yy, xy := 0., 0., 0.
		for i := range rx {
			xx += rx[i] * rx[i]
			yy += ry[i] * ry[i]
			xy += rx[i] * ry[i]
		}
		if xx < 1e-12 || yy < 1e-12 {
			continue
		}
		want := xy / math.Sqrt(xx*yy)
		r := T900x181ComputePartialCorrelation(x, y, z)
		if r.Status != "ok" || math.Abs(r.Partial-want) > 1e-13 {
			t.Fatal(r, want)
		}
		a, b, c := append([]float64(nil), x...), append([]float64(nil), y...), append([]float64(nil), z...)
		rng.Shuffle(len(a), func(i, j int) { a[i], a[j] = a[j], a[i]; b[i], b[j] = b[j], b[i]; c[i], c[j] = c[j], c[i] })
		r2 := T900x181ComputePartialCorrelation(a, b, c)
		if r != r2 {
			t.Fatal("paired reorder", r, r2)
		}
	}
}
