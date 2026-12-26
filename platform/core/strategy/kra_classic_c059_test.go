package strategy

import (
	"math"
	"testing"
)

func TestCollarPayoffFrozen(t *testing.T) {
	x := CollarPayoffCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Spot: 100, Terminal: 125, Put: 90, Call: 110, CollarCost: 3, PutCost: 3}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Collar == 7 && r.Protected == 22) {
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
			bad.Spot = math.NaN()
		case 3:
			bad.PutCost = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Terminal = 40
	if z, _ := x.Evaluate(); z.Collar != -13 {
		t.Fatal(z)
	}
	x.PutCost++
	if _, ok := x.Evaluate(); ok {
		t.Fatal("budget")
	}
}
