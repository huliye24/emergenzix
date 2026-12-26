package strategy

import (
	"math"
	"testing"
)

func TestCausalSwitchFrozen(t *testing.T) {
	x := CausalSwitchCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Strength: 3, Threshold: 3, TrendNet: -4, ReversionNet: 5, LabelAt: 1, WindowStart: 2}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Trend && r.SwitchNet == -4) {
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
			bad.Strength = math.NaN()
		case 3:
			bad.WindowStart = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.LabelAt = 2
	if _, ok := x.Evaluate(); ok {
		t.Fatal("post hoc")
	}
}
