package strategy

import (
	"math"
	"testing"
)

func TestShortChannelFrozen(t *testing.T) {
	x := ShortChannelCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, PriorHigh: 100, ExitLow: 93, N: 2, Open: 102, High: 104, Low: 92, Close: 99, PreviousWon: 0}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Breakout && r.Conflict && r.FalseBreak && r.Exit && r.Stop == 98 && r.Gap == 2) {
		t.Fatal(r, ok)
	}
	if other, ok := x.Evaluate(); !ok || other != r || before != x {
		t.Fatal("unstable")
	}
	for i := 0; i < 5; i++ {
		bad := x
		switch i {
		case 0:
			bad.Known = false
		case 1:
			bad.Available = 4
		case 2:
			bad.PriorHigh = math.NaN()
		case 3:
			bad.PreviousWon = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.PreviousWon = 1
	if z, _ := x.Evaluate(); !z.Filtered {
		t.Fatal(z)
	}
}
