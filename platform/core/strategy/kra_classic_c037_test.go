package strategy

import (
	"math"
	"testing"
)

func TestLagPairFrozen(t *testing.T) {
	x := LagPairCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Lead: 1, Lag: 1, TargetStart: 2, TargetEnd: 2, LeadReturn: .25, TargetReturn: -.5}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(!r.Agrees && r.Product == -.125) {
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
			bad.Lead = math.NaN()
		case 3:
			bad.TargetReturn = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Lead = 2
	if _, ok := x.Evaluate(); ok {
		t.Fatal("asynchronous")
	}
}
