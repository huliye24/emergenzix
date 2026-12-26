package strategy

import (
	"math"
	"testing"
)

func TestContractionBreakFrozen(t *testing.T) {
	x := ContractionBreakCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, PriorWidth: 8, RecentWidth: 4, Ratio: .5, High: 100, Close: 101, Later: 95, Filled: 0}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Ordinary && r.Tight && r.FalseBreak && r.NoFill) {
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
			bad.PriorWidth = math.NaN()
		case 3:
			bad.Filled = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.RecentWidth = 5
	if z, _ := x.Evaluate(); z.Tight || !z.Ordinary {
		t.Fatal(z)
	}
}
