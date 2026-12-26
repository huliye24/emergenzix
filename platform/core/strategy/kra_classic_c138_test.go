package strategy

import (
	"math"
	"testing"
)

func TestExposureBoundFrozen(t *testing.T) {
	x := ExposureBoundCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Before: 100, After: 200, Equity: 100, Cost: 1, Bound: 2}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Prior == 1 && r.Rejected) {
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
			bad.Before = math.NaN()
		case 3:
			bad.Bound = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Cost = 0
	if z, _ := x.Evaluate(); z.Rejected || z.Proposed != 2 {
		t.Fatal(z)
	}
}
