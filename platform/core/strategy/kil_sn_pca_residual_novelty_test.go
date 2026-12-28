package strategy

import (
	"math"
	"testing"
)

func KILSN02approxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestKILSN02Project(t *testing.T) {
	sqrt2 := math.Sqrt(2)
	basisStd := [][]float64{
		{1, 0, 0},
		{0, 1, 0},
	}
	rotatedBasis := [][]float64{
		{1 / sqrt2, 1 / sqrt2, 0},
		{-1 / sqrt2, 1 / sqrt2, 0},
	}
	invertedRotated := [][]float64{
		{-1 / sqrt2, -1 / sqrt2, 0},
		{1 / sqrt2, -1 / sqrt2, 0},
	}
	tests := []struct {
		name    string
		cfg     KILSN02Config
		cand    []float64
		want    KILSN02Result
		wantErr bool
	}{
		{
			name: "within subspace",
			cfg:  KILSN02Config{Basis: basisStd, Mean: []float64{0, 0, 0}, Stddev: []float64{1, 1, 1}},
			cand: []float64{1, 2, 0},
			want: KILSN02Result{ExplainedEnergy: 5, ResidualEnergy: 0, Knownness: 1},
		},
		{
			name: "orthogonal vector",
			cfg:  KILSN02Config{Basis: basisStd, Mean: []float64{0, 0, 0}, Stddev: []float64{1, 1, 1}},
			cand: []float64{0, 0, 3},
			want: KILSN02Result{ExplainedEnergy: 0, ResidualEnergy: 9, Knownness: 0},
		},
		{
			name: "zero vector",
			cfg:  KILSN02Config{Basis: basisStd, Mean: []float64{0, 0, 0}, Stddev: []float64{1, 1, 1}},
			cand: []float64{0, 0, 0},
			want: KILSN02Result{ExplainedEnergy: 0, ResidualEnergy: 0, Knownness: 0},
		},
		{
			name: "rotated basis",
			cfg:  KILSN02Config{Basis: rotatedBasis, Mean: []float64{0, 0, 0}, Stddev: []float64{1, 1, 1}},
			cand: []float64{3 / sqrt2, 3 / sqrt2, 0},
			want: KILSN02Result{ExplainedEnergy: 9, ResidualEnergy: 0, Knownness: 1},
		},
		{
			name: "inverted rotated basis",
			cfg:  KILSN02Config{Basis: invertedRotated, Mean: []float64{0, 0, 0}, Stddev: []float64{1, 1, 1}},
			cand: []float64{-3 / sqrt2, -3 / sqrt2, 0},
			want: KILSN02Result{ExplainedEnergy: 9, ResidualEnergy: 0, Knownness: 1},
		},
		{
			name:    "mismatched dims",
			cfg:     KILSN02Config{Basis: basisStd, Mean: []float64{0, 0}, Stddev: []float64{1, 1}},
			cand:    []float64{1, 0, 0},
			wantErr: true,
		},
		{
			name:    "zero stddev component",
			cfg:     KILSN02Config{Basis: basisStd, Mean: []float64{0, 0, 0}, Stddev: []float64{1, 0, 1}},
			cand:    []float64{1, 0, 0},
			wantErr: true,
		},
		{
			name: "near cancellation",
			cfg:  KILSN02Config{Basis: basisStd, Mean: []float64{0, 0, 0}, Stddev: []float64{1, 1, 1}},
			cand: []float64{1, 1, -2},
			want: KILSN02Result{ExplainedEnergy: 2, ResidualEnergy: 4, Knownness: 2.0 / 6.0},
		},
		{
			name: "non-zero mean and std",
			cfg:  KILSN02Config{Basis: basisStd, Mean: []float64{1, 2, 3}, Stddev: []float64{2, 2, 2}},
			cand: []float64{3, 2, 3}, // mean + std * [1,0,0]
			want: KILSN02Result{ExplainedEnergy: 1, ResidualEnergy: 0, Knownness: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := KILSN02Project(tt.cfg, tt.cand)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error but got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !KILSN02approxEqual(res.ExplainedEnergy, tt.want.ExplainedEnergy, 1e-12) {
				t.Fatalf("ExplainedEnergy %v, want %v", res.ExplainedEnergy, tt.want.ExplainedEnergy)
			}
			if !KILSN02approxEqual(res.ResidualEnergy, tt.want.ResidualEnergy, 1e-12) {
				t.Fatalf("ResidualEnergy %v, want %v", res.ResidualEnergy, tt.want.ResidualEnergy)
			}
			if !KILSN02approxEqual(res.Knownness, tt.want.Knownness, 1e-12) {
				t.Fatalf("Knownness %v, want %v", res.Knownness, tt.want.Knownness)
			}
		})
	}
}
