package strategy

import (
	"math"
	"testing"
)

func TestStructureCloseFrozen(t *testing.T) {
	x := StructureCloseCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, High: 100, Low: 90, First: 101, Second: 102}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.State == "up") {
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
			bad.High = math.NaN()
		case 3:
			bad.Second = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.First = 99
	if _, ok := x.Evaluate(); ok {
		t.Fatal("unconfirmed")
	}
}
