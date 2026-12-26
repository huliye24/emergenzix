package historical

import (
	"math"
	"testing"
)

func approxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestFitCalibration(t *testing.T) {
	tests := []struct {
		name          string
		preds         []float64
		obs           []float64
		wantSlope     float64
		wantIntercept float64
		wantCount     int
		wantErr       bool
	}{
		{
			name:          "perfect match",
			preds:         []float64{1, 2, 3, 4, 5},
			obs:           []float64{1, 2, 3, 4, 5},
			wantSlope:     1,
			wantIntercept: 0,
			wantCount:     5,
			wantErr:       false,
		},
		{
			name:          "scale factor 3",
			preds:         []float64{1, 2, 3},
			obs:           []float64{3, 6, 9},
			wantSlope:     3,
			wantIntercept: 0,
			wantCount:     3,
			wantErr:       false,
		},
		{
			name:          "scale & offset",
			preds:         []float64{1, 2, 3},
			obs:           []float64{5, 8, 11}, // slope 3 intercept 2
			wantSlope:     3,
			wantIntercept: 2,
			wantCount:     3,
			wantErr:       false,
		},
		{
			name:    "zero variance in predictions",
			preds:   []float64{2, 2, 2},
			obs:     []float64{1, 2, 3},
			wantErr: true,
		},
		{
			name:    "empty slices",
			preds:   []float64{},
			obs:     []float64{},
			wantErr: true,
		},
		{
			name:    "mismatched lengths",
			preds:   []float64{1, 2, 3},
			obs:     []float64{1, 2},
			wantErr: true,
		},
		{
			name:    "nan input",
			preds:   []float64{1, math.NaN(), 3},
			obs:     []float64{1, 2, 3},
			wantErr: true,
		},
	}

	const tol = 1e-9
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res, err := FitCalibration(tt.preds, tt.obs)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Count != tt.wantCount {
				t.Fatalf("count: got %d want %d", res.Count, tt.wantCount)
			}
			if !approxEqual(res.Slope, tt.wantSlope, tol) {
				t.Fatalf("slope: got %v want %v", res.Slope, tt.wantSlope)
			}
			if !approxEqual(res.Intercept, tt.wantIntercept, tol) {
				t.Fatalf("intercept: got %v want %v", res.Intercept, tt.wantIntercept)
			}
		})
	}
}
