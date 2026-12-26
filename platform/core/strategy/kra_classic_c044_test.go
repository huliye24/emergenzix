package strategy

import (
	"math"
	"testing"
)

func TestMacroVintageFrozen(t *testing.T) {
	x := MacroVintageCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Consensus: 4, Published: 3, Scale: .5, ReleaseAt: 2, Revised: 0}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Surprise == -1 && r.Standardized == -2) {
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
			bad.Consensus = math.NaN()
		case 3:
			bad.Revised = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Revised = 1
	if _, ok := x.Evaluate(); ok {
		t.Fatal("revision")
	}
}
