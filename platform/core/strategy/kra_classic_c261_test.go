package strategy

import "testing"

func TestStrongAssetDecay(t *testing.T) {
	var tests = []struct {
		name      string
		prices    []float64
		lookback  int
		threshold float64
		want      bool
	}{
		{"steady rise, no decay", []float64{100, 110, 120, 130, 140}, 5, 0.10, false},
		{"decay over 5 periods, >10%", []float64{200, 210, 190, 180, 170}, 5, 0.10, true},
		{"decay <10%, false", []float64{150, 152, 151, 150, 149}, 5, 0.10, false},
		{"short data, false", []float64{100, 110, 120}, 5, 0.10, false},
		{"lookback zero, false", []float64{100, 110, 120, 130, 140}, 0, 0.10, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := StrongAssetDecay(tt.prices, tt.lookback, tt.threshold)
			if got != tt.want {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
