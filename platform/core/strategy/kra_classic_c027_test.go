package strategy

import (
	"math"
	"testing"
)

func TestVWAPDistanceFrozen(t *testing.T) {
	x := VWAPDistanceCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Value: 300, Volume: 3, Close: 104, Exit: 101, Cost: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.VWAP == 100 && r.Deviation == 4 && r.ReversionNet == 2) {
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
			bad.Value = math.NaN()
		case 3:
			bad.Cost = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Volume = 0
	if _, ok := x.Evaluate(); ok {
		t.Fatal("no volume")
	}
}
