package strategy

import "testing"

func TestKraClassicC270Confirm(t *testing.T) {
	k := &KraClassicC270{}
	cases := []struct {
		name    string
		bottom  float64
		current float64
		want    bool
	}{
		{"breakout", 100, 105, true},
		{"equal", 100, 100, false},
		{"below", 100, 95, false},
		{"far above", 50, 1000, true},
	}

	for _, tc := range cases {
		if got := k.Confirm(tc.bottom, tc.current); got != tc.want {
			t.Errorf("%s: confirm(%f, %f)= %v, want %v", tc.name, tc.bottom, tc.current, got, tc.want)
		}
	}
}
