package strategy

import "testing"

func TestKRAC162KraC162Check(t *testing.T) {
	brain := &KRAC162KraC162{}
	tests := []struct {
		name   string
		prices []float64
		want   bool
	}{
		{"crash and recover", []float64{120, 100, 115}, true},
		{"crash but not recovered", []float64{120, 100, 110}, false},
		{"no crash", []float64{100, 105, 110}, false},
		{"single element", []float64{100}, false},
	}

	for _, tc := range tests {
		got := brain.Check(tc.prices)
		if got != tc.want {
			t.Errorf("%s: got %v want %v", tc.name, got, tc.want)
		}
	}
}
