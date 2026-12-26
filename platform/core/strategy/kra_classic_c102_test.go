package strategy

import (
	"math"
	"testing"
)

func TestEquityAttributionFrozen(t *testing.T) {
	x := EquityAttributionCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Start: 100, End: 115, Deposits: 20, Withdrawals: 0, Funding: -1, Fees: 1, GrossRealized: -4, UnrealizedDelta: 1, Tolerance: 0}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Balanced && r.NetTrading == -5) {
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
			bad.Tolerance = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.End++
	if z, _ := x.Evaluate(); z.Balanced || z.Unexplained != 1 {
		t.Fatal(z)
	}
}
