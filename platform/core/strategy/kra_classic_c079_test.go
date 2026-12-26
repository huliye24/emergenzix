package strategy

import (
	"math"
	"testing"
)

func TestChainVintageFrozen(t *testing.T) {
	x := ChainVintageCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Prior: 8, Current: 10, ConfirmedAt: 1, ReturnStart: 2, Forward: -.25, Revised: 0}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.ActivityChange == .25 && r.CrossProduct == -.0625) {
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
			bad.Prior = math.NaN()
		case 3:
			bad.Revised = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.ConfirmedAt = 2
	if _, ok := x.Evaluate(); ok {
		t.Fatal("unconfirmed")
	}
}
