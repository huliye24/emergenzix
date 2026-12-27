package strategy

import "testing"

func TestKRAC148IsVCP(t *testing.T) {
	tests := []struct {
		name    string
		highs   []float64
		lows    []float64
		volumes []float64
		want    bool
	}{
		{"valid VCP", []float64{100, 95, 90, 85}, []float64{80, 82, 83, 84}, []float64{50, 55, 60, 80}, true},
		{"non contraction", []float64{100, 95, 97, 85}, []float64{80, 82, 83, 84}, []float64{50, 55, 60, 80}, false},
		{"insufficient volume", []float64{100, 95, 90, 85}, []float64{80, 82, 83, 84}, []float64{50, 55, 60, 50}, false},
		{"too few bars", []float64{100, 95, 90}, []float64{80, 82, 83}, []float64{50, 55, 60}, false},
		{"unequal lengths", []float64{100, 95, 90, 85}, []float64{80, 82, 83}, []float64{50, 55, 60, 80}, false},
	}

	for _, tc := range tests {
		got := KRAC148IsVCP(tc.highs, tc.lows, tc.volumes)
		if got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
