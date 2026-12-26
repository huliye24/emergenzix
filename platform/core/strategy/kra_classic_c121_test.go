package strategy

import (
	"math"
	"testing"
)

func TestRelativeStrengthFrozen(t *testing.T) {
	x := RelativeStrengthCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Start: 100, End: 125, IndexStart: 100, IndexEnd: 100, A: .1, B: .1, C: .1, Volume: 9, Minimum: 10, MemberAt: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Excess == .25 && !r.Liquid && r.Volatility < 1e-12) {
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
			bad.Start = math.NaN()
		case 3:
			bad.MemberAt = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}

}
