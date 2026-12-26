package strategy

import (
	"math"
	"testing"
)

func TestGapStopFrozen(t *testing.T) {
	x := GapStopCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Side: 1, Entry: 100, Trigger: 95, Fill: 89, Quantity: 2, Fees: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Planned == 11 && r.Realized == 23 && r.Overrun == 12) {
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
			bad.Side = math.NaN()
		case 3:
			bad.Fees = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Side = -1
	x.Trigger = 105
	x.Fill = 112
	if z, _ := x.Evaluate(); z.Overrun != 14 {
		t.Fatal(z)
	}
}
