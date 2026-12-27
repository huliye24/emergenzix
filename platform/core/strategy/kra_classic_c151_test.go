package strategy

import "testing"

func TestKRAC151ClassicC151Reject(t *testing.T) {
	brain := &KRAC151ClassicC151{}
	tests := []struct {
		name   string
		order  KRAC151Order
		reject bool
	}{
		{"within band", KRAC151Order{Symbol: "TESTSYM", Side: "buy", Price: 100.0, Qty: 10}, false},
		{"below band", KRAC151Order{Symbol: "TESTSYM", Side: "sell", Price: 90.0, Qty: 5}, true},
		{"above band", KRAC151Order{Symbol: "TESTSYM", Side: "buy", Price: 110.0, Qty: 7}, true},
		{"different symbol", KRAC151Order{Symbol: "OTHER", Side: "buy", Price: 50.0, Qty: 3}, false},
	}

	for _, tc := range tests {
		if got := brain.Reject(tc.order); got != tc.reject {
			t.Errorf("%s: Reject(%+v) = %v, want %v", tc.name, tc.order, got, tc.reject)
		}
	}
}
