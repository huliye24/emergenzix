package strategy

import (
	"math"
	"testing"
)

func TestMirrorPyramidFrozen(t *testing.T) {
	x := MirrorPyramidCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Side: 1, Entry: 100, Close: 104, N: 2, Step: 2, Units: 1, Limit: 3}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.FavorableN == 2 && r.Eligible) {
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
			bad.Limit = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Side = -1
	if z, _ := x.Evaluate(); z.Eligible {
		t.Fatal(z)
	}
	x.Close = 96
	if z, _ := x.Evaluate(); !z.Eligible {
		t.Fatal(z)
	}
}
