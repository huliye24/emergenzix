package strategy

import "testing"

func TestKRAC137Decide(t *testing.T) {
	tests := []struct {
		name        string
		currSize    float64
		currProfit  float64
		maxNotional float64
		wantRoll    bool
		wantNewSize float64
	}{
		{"profitable and space", 5, 10, 10, true, 6},
		{"negative profit", 5, -5, 10, false, 5},
		{"max reached", 10, 10, 10, false, 10},
	}

	for _, tc := range tests {
		roll, newSize := KRAC137Decide(tc.currSize, tc.currProfit, tc.maxNotional)
		if roll != tc.wantRoll || newSize != tc.wantNewSize {
			t.Errorf("%s: got (%v,%v), want (%v,%v)", tc.name, roll, newSize, tc.wantRoll, tc.wantNewSize)
		}
	}
}
