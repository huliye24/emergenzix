package strategy

import (
	"math"
	"testing"
)

func TestReflexiveStateFrozen(t *testing.T) {
	x := ReflexiveStateCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Price: 1, Expectation: 1, Supply: 1, Fundamental: -1, PriorPrice: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Phase == "imbalance") {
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
			bad.Price = math.NaN()
		case 3:
			bad.PriorPrice = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Fundamental = 1
	if z, _ := x.Evaluate(); z.Phase != "reinforcement" {
		t.Fatal(z)
	}
	x.Price = -1
	if z, _ := x.Evaluate(); z.Phase != "reversal" {
		t.Fatal(z)
	}
}
