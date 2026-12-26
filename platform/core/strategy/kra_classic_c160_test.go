package strategy

import (
	"math"
	"testing"
)

func TestCommonShockFrozen(t *testing.T) {
	x := CommonShockCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Member: -.25, Index: -.25, Threshold: .125, ResidualLimit: .1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Common && !r.Reject) {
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
			bad.Member = math.NaN()
		case 3:
			bad.ResidualLimit = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Index = 0
	if z, _ := x.Evaluate(); !z.Reject {
		t.Fatal(z)
	}
}
