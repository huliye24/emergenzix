package strategy

import (
	"math"
	"testing"
)

func TestT900x356CalculatePEAD(t *testing.T) {
	tests := []struct {
		name   string
		prices []float64
		want   float64
	}{
		{"normal increase", []float64{100, 110, 120}, 0.10},
		{"normal decrease", []float64{200, 180}, -0.10},
		{"identical prices", []float64{50, 50, 50}, 0},
		{"single element", []float64{100}, 0},
		{"zero first price", []float64{0, 10}, 0},
	}

	for _, tc := range tests {
		got := T900x356CalculatePEAD(tc.prices)
		if got != tc.want {
			if diff := math.Abs(got - tc.want); diff > 1e-12 {
				t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
			}
		}
	}
}
