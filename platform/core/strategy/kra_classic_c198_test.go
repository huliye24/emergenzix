package strategy

import "testing"

func TestC198SpreadProfit_Sign(t *testing.T) {
	cases := []struct {
		bid float64
		ask float64
		exp int
	}{
		{100.5, 99.8, 1},
		{99.8, 100.5, -1},
		{100.0, 100.0, 0},
	}

	for _, c := range cases {
		sp := &C198SpreadProfit{Bid: c.bid, Ask: c.ask, Margin: 1, Fee: 0}
		got := sp.Sign()
		if got != c.exp {
			t.Errorf("Sign() expected %d got %d for bid %f ask %f", c.exp, got, c.bid, c.ask)
		}
	}
}

func TestC198SpreadProfit_NetProfit(t *testing.T) {
	sp := &C198SpreadProfit{Bid: 101, Ask: 99, Margin: 5, Fee: 0.5}
	want := (101-99)*5 - 0.5 // 10 - 0.5 = 9.5
	got := sp.NetProfit()
	if got != want {
		t.Errorf("NetProfit expected %f got %f", want, got)
	}
}

func TestC198SpreadProfit_WithinThreshold(t *testing.T) {
	sp := &C198SpreadProfit{Bid: 110, Ask: 100, Margin: 1, Fee: 2}
	// profit: 10-2=8
	if !sp.WithinThreshold(5) {
		t.Errorf("WithinThreshold expected true for profit 8 threshold 5")
	}
	if !sp.WithinThreshold(8) {
		t.Errorf("WithinThreshold expected true for profit 8 threshold 8 (inclusive)")
	}
}
