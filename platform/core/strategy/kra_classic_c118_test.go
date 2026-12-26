package strategy

import (
	"math"
	"testing"
)

func TestExtensionFadeFrozen(t *testing.T) {
	x := ExtensionFadeCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Equilibrium: 100, Scale: 2, Threshold: 3, First: 106, Later: 105}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Extended && r.Returned) {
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
			bad.Equilibrium = math.NaN()
		case 3:
			bad.Later = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Later = 110
	if z, _ := x.Evaluate(); !z.Extended || z.Returned {
		t.Fatal(z)
	}
}
