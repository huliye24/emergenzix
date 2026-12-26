package strategy

import (
	"math"
	"testing"
)

func TestProfileThreeLevelsFrozen(t *testing.T) {
	x := ProfileThreeLevelsCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Low: 3, Mid: 4, High: 3, SessionStart: 1, SessionEnd: 2}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.POC == 1 && r.Left == 0 && r.Right == 1 && r.Coverage == .7) {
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
			bad.Low = math.NaN()
		case 3:
			bad.SessionEnd = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Mid = 3
	if z, _ := x.Evaluate(); z.POC != 0 {
		t.Fatal(z)
	}
}
