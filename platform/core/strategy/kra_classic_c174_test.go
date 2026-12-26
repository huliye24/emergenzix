package strategy

import (
	"math"
	"testing"
)

func TestDepthWithdrawalFrozen(t *testing.T) {
	x := DepthWithdrawalCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, PriorDepth: 100, Depth: 25, PriorSpread: .01, Spread: .03, Continuous: 1, Quantity: 40}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Wider && r.Unfilled == 15 && r.LostFraction == .75) {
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
			bad.PriorDepth = math.NaN()
		case 3:
			bad.Quantity = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Continuous = 0
	if z, _ := x.Evaluate(); z.Unfilled != 40 || !z.Interrupted {
		t.Fatal(z)
	}
}
