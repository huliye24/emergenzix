package historical

import (
	"math"
	"testing"
)

func TestTailCoExceedance(t *testing.T) {
	tests := []struct {
		name    string
		xs, ys  []float64
		thX, thY Threshold
		want    *CoExStats
		wantErr bool
	}{
		{
			name: "simple zero joint",
			xs:   []float64{1, 2, 3, 4, 5},
			ys:   []float64{5, 4, 3, 2, 1},
			thX:  Threshold{Lower: 2, Upper: 4},
			thY:  Threshold{Lower: 2, Upper: 4},
			want: &CoExStats{
				MarginalUpperX:       2,
				MarginalUpperY:       2,
				MarginalLowerX:       2,
				MarginalLowerY:       2,
				JointUpper:           0,
				JointLower:           0,
				ConditionalUpperXGivenY: 0,
				ConditionalUpperYGivenX: 0,
				ConditionalLowerXGivenY: 0,
				ConditionalLowerYGivenX: 0,
			},
		},
		{
			name: "perfect coexceedancy",
			xs:   []float64{5, 6},
			ys:   []float64{5, 6},
			thX:  Threshold{Lower: 1, Upper: 5},
			thY:  Threshold{Lower: 1, Upper: 5},
			want: &CoExStats{
				MarginalUpperX:       2,
				MarginalUpperY:       2,
				MarginalLowerX:       0,
				MarginalLowerY:       0,
				JointUpper:           2,
				JointLower:           0,
				ConditionalUpperXGivenY: 1,
				ConditionalUpperYGivenX: 1,
				ConditionalLowerXGivenY: math.NaN(),
				ConditionalLowerYGivenX: math.NaN(),
			},
		},
		{
			name: "disjoint upper",
			xs:   []float64{5, 6},
			ys:   []float64{1, 2},
			thX:  Threshold{Lower: 1, Upper: 5},
			thY:  Threshold{Lower: 1, Upper: 5},
			want: &CoExStats{
				MarginalUpperX:       2,
				MarginalUpperY:       0,
				MarginalLowerX:       0,
				MarginalLowerY:       1,
				JointUpper:           0,
				JointLower:           0,
				ConditionalUpperXGivenY: math.NaN(),
				ConditionalUpperYGivenX: 0,
				ConditionalLowerXGivenY: 0,
				ConditionalLowerYGivenX: math.NaN(),
			},
		},
		{
			name: "opposite tails",
			xs:   []float64{6, 1},
			ys:   []float64{1, 6},
			thX:  Threshold{Lower: 2, Upper: 5},
			thY:  Threshold{Lower: 2, Upper: 5},
			want: &CoExStats{
				MarginalUpperX:       1,
				MarginalUpperY:       1,
				MarginalLowerX:       1,
				MarginalLowerY:       1,
				JointUpper:           0,
				JointLower:           0,
				ConditionalUpperXGivenY: 0,
				ConditionalUpperYGivenX: 0,
				ConditionalLowerXGivenY: 0,
				ConditionalLowerYGivenX: 0,
			},
		},
		{
			name: "mismatch length",
			xs:   []float64{1, 2},
			ys:   []float64{1, 2, 3},
			thX:  Threshold{Lower: 0, Upper: 10},
			thY:  Threshold{Lower: 0, Upper: 10},
			wantErr: true,
		},
		{
			name: "invalid thresholds",
			xs:   []float64{1, 2},
			ys:   []float64{1, 2},
			thX:  Threshold{Lower: 5, Upper: 3},
			thY:  Threshold{Lower: 0, Upper: 0},
			wantErr: true,
		},
		{
			name: "inf sample",
			xs:   []float64{1, math.Inf(1)},
			ys:   []float64{1, 2},
			thX:  Threshold{Lower: 0, Upper: 10},
			thY:  Threshold{Lower: 0, Upper: 10},
			wantErr: true,
		},
		{
			name: "nan threshold",
			xs:   []float64{1, 2},
			ys:   []float64{1, 2},
			thX:  Threshold{Lower: math.NaN(), Upper: 10},
			thY:  Threshold{Lower: 0, Upper: 10},
			wantErr: true,
		},
		{
			name: "inf threshold",
			xs:   []float64{1, 2},
			ys:   []float64{1, 2},
			thX:  Threshold{Lower: 0, Upper: math.Inf(1)},
			thY:  Threshold{Lower: 0, Upper: 10},
			wantErr: true,
		},
		{
			name: "nan value",
			xs:   []float64{1, math.NaN()},
			ys:   []float64{1, 2},
			thX:  Threshold{Lower: 0, Upper: 10},
			thY:  Threshold{Lower: 0, Upper: 10},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res, err := TailCoExceedance(tc.xs, tc.ys, tc.thX, tc.thY)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error but got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !statsEqual(res, tc.want) {
				t.Fatalf("got %+v, want %+v", res, tc.want)
			}
		})
	}
}

func TestTailCoExceedanceLengthLimit(t *testing.T) {
	xs := make([]float64, MaxTailCoExceedanceN+1)
	ys := make([]float64, MaxTailCoExceedanceN+1)
	if _, err := TailCoExceedance(xs, ys, Threshold{Lower: 0, Upper: 1}, Threshold{Lower: 0, Upper: 1}); err == nil {
		t.Fatal("input above MaxTailCoExceedanceN was accepted")
	}
}

func statsEqual(a, b *CoExStats) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.MarginalUpperX != b.MarginalUpperX {
		return false
	}
	if a.MarginalUpperY != b.MarginalUpperY {
		return false
	}
	if a.MarginalLowerX != b.MarginalLowerX {
		return false
	}
	if a.MarginalLowerY != b.MarginalLowerY {
		return false
	}
	if a.JointUpper != b.JointUpper {
		return false
	}
	if a.JointLower != b.JointLower {
		return false
	}
	if !floatEquals(a.ConditionalUpperXGivenY, b.ConditionalUpperXGivenY) {
		return false
	}
	if !floatEquals(a.ConditionalUpperYGivenX, b.ConditionalUpperYGivenX) {
		return false
	}
	if !floatEquals(a.ConditionalLowerXGivenY, b.ConditionalLowerXGivenY) {
		return false
	}
	if !floatEquals(a.ConditionalLowerYGivenX, b.ConditionalLowerYGivenX) {
		return false
	}
	return true
}

func floatEquals(a, b float64) bool {
	if math.IsNaN(a) && math.IsNaN(b) {
		return true
	}
	return a == b
}
