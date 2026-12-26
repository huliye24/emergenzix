package strategy

import (
	"math"
	"testing"
)

func TestOpeningRangeFrozen(t *testing.T) {
	x := OpeningRangeCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, RangeEnd: 1, High: 100, Low: 80, Open: 103, Close: 101, Cost: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Gap && r.NetIfFilled == -3) {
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
			bad.RangeEnd = math.NaN()
		case 3:
			bad.Cost = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Available = 86400
	x.AsOf = 86400
	if _, ok := x.Evaluate(); ok {
		t.Fatal("cross-session")
	}
}
