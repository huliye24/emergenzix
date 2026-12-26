package strategy

import (
	"math"
	"testing"
)

func TestTailPayoffFrozen(t *testing.T) {
	x := TailPayoffCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, A: -1, B: -1, C: -1, D: 8, Cost: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Wins == 1 && r.Losses == 3 && r.Worst == -2 && r.MaxDrawdown == 6 && r.Mean == .25) {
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
			bad.A = math.NaN()
		case 3:
			bad.Cost = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.D = 5
	if z, _ := x.Evaluate(); z.Mean >= 0 {
		t.Fatal(z)
	}
}
