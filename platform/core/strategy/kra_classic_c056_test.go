package strategy

import (
	"math"
	"testing"
)

func TestPointFigureStepFrozen(t *testing.T) {
	x := PointFigureStepCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Side: 1, End: 100, Box: 2, Reversal: 3, Close: 93, PriorExtreme: 105}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Reversed && r.Side == -1 && r.End == 94 && r.Boxes == 3) {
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
			bad.Side = math.NaN()
		case 3:
			bad.PriorExtreme = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Close = 95
	if z, _ := x.Evaluate(); z.End != 100 || z.Reversed {
		t.Fatal(z)
	}
}
