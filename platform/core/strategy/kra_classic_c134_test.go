package strategy

import (
	"math"
	"testing"
)

func TestSegregateProfitFrozen(t *testing.T) {
	x := SegregateProfitCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Equity: 110, Locked: 20, NetProfit: 10, Fraction: .5, Required: 90}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Locked == 25 && r.Free == 85 && !r.Covered) {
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
			bad.Equity = math.NaN()
		case 3:
			bad.Required = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.NetProfit = -5
	if z, _ := x.Evaluate(); !z.Covered || z.Locked != 20 {
		t.Fatal(z)
	}
}
