package strategy

import "testing"

func TestKraClassicC246_Score(t *testing.T) {
	brain := &KraClassicC246{}
	samples := []struct {
		name string
		p    C246Params
		want int
	}{
		{"all zero", C246Params{0, 0, 0, 0, 0}, 0},
		{"simple values", C246Params{1, 2, 3, 4, 5}, 15},
		{"negative", C246Params{-1, 1, 0, -1, 1}, 0},
		{"large numbers", C246Params{100, 200, 300, 400, 500}, 1500},
	}
	for _, tc := range samples {
		if got := brain.Score(tc.p); got != tc.want {
			t.Errorf("%s: score=%d, want=%d", tc.name, got, tc.want)
		}
	}
}
