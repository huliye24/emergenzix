package strategy

import (
	"math"
	"testing"
)

func TestRetestPathFrozen(t *testing.T) {
	x := RetestPathCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Level: 100, Tolerance: 2, BreakClose: 104, RetestLow: 99, Last: 105, Filled: 0}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.State == "continued" && r.NoFill) {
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
			bad.Level = math.NaN()
		case 3:
			bad.Filled = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Last = 98
	if z, _ := x.Evaluate(); z.State != "failed" {
		t.Fatal(z)
	}
}
