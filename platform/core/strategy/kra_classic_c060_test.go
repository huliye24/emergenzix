package strategy

import (
	"math"
	"testing"
)

func TestRebalanceDriftFrozen(t *testing.T) {
	x := RebalanceDriftCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Held: .75, Target: .5, Band: .25, Calendar: 0, ForwardReturn: .125, FeeRate: .01}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.ScheduledTurn == 0 && r.DriftTurn == .25 && r.DriftNet < r.ScheduledNet) {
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
			bad.Held = math.NaN()
		case 3:
			bad.FeeRate = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}

}
