package strategy

import (
	"math"
	"testing"
)

func TestLeverageDriftFrozen(t *testing.T) {
	x := LeverageDriftCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Initial: 100, Exposure: 150, EquityBefore: 50, EquityAfter: 30, Limit: 3, Fraction: .5}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Before == 2 && r.Unconstrained == 5 && r.Fixed == 3 && r.Contracted == 1.5) {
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
			bad.Initial = math.NaN()
		case 3:
			bad.Fraction = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.EquityAfter = 0
	if _, ok := x.Evaluate(); ok {
		t.Fatal("insolvent")
	}
}
