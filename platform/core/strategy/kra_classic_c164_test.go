package strategy

import (
	"math"
	"testing"
)

func TestStagedBudgetFrozen(t *testing.T) {
	x := StagedBudgetCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Risk: 10, FirstMove: -.5, Confirmed: 1, Rest: -.25}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Deployed == 5 && r.Single == -7.5 && r.Staged == -3.75) {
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
			bad.Risk = math.NaN()
		case 3:
			bad.Rest = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.FirstMove = .5
	if z, _ := x.Evaluate(); z.Deployed != 10 {
		t.Fatal(z)
	}
}
