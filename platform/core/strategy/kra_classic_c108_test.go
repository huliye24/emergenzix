package strategy

import (
	"math"
	"testing"
)

func TestReentryPathFrozen(t *testing.T) {
	x := ReentryPathCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, First: -4, Second: -3, Third: 2}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Immediate == -5 && r.Cooldown == -1 && r.Stopped == 0 && r.Losses == 2) {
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
			bad.First = math.NaN()
		case 3:
			bad.Third = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}

}
