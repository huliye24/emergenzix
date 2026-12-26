package strategy

import (
	"math"
	"testing"
)

func TestValueMomentumFrozen(t *testing.T) {
	x := ValueMomentumCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, YieldZ: -2, MomentumZ: 1, Weight: .5, Verified: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Blend == -.5 && r.MomentumOnly == 1) {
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
			bad.YieldZ = math.NaN()
		case 3:
			bad.Verified = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Verified = 0
	if _, ok := x.Evaluate(); ok {
		t.Fatal("unverified")
	}
}
