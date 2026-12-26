package strategy

import (
	"math"
	"testing"
)

func TestPriorRangeBreakFrozen(t *testing.T) {
	x := PriorRangeBreakCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, PriorHigh: 110, PriorLow: 90, Open: 100, Fraction: .25, High: 106, Low: 94, BenchmarkWidth: 10}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Conflict && r.Upper == 105 && r.Lower == 95 && !r.ControlUp && !r.ControlDown) {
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
			bad.PriorHigh = math.NaN()
		case 3:
			bad.BenchmarkWidth = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}

}
