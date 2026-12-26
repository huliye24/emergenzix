package strategy

import (
	"math"
	"testing"
)

func TestCarryBasisFrozen(t *testing.T) {
	x := CarryBasisCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, SpotIn: 100, FutureIn: 105, SpotOut: 98, FutureOut: 99, Funding: 1, Financing: 2, Fees: 1, Slippage: 1, SpotQty: 1, FutureQty: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Paired && r.BasisChange == 4 && r.Net == 1) {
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
			bad.SpotIn = math.NaN()
		case 3:
			bad.FutureQty = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.FutureQty = 0
	if z, _ := x.Evaluate(); z.Paired || z.Net >= 0 {
		t.Fatal(z)
	}
}
