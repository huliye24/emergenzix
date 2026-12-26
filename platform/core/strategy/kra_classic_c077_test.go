package strategy

import (
	"math"
	"testing"
)

func TestWeekendLiquidityFrozen(t *testing.T) {
	x := WeekendLiquidityCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Volatility: .1, Depth: 100, Fees: .01, Gross: .02, Slippage: .02}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(!r.Weekend && r.Net < 0 && r.Depth == 100) {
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
			bad.Volatility = math.NaN()
		case 3:
			bad.Slippage = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Available = 172800
	x.AsOf = x.Available
	if z, _ := x.Evaluate(); !z.Weekend {
		t.Fatal(z)
	}
}
