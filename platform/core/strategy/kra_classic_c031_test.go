package strategy

import (
	"math"
	"testing"
)

func TestFrozenBetaFrozen(t *testing.T) {
	x := FrozenBetaCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, TrainEnd: 1, TestStart: 2, Hedge: .5, AssetReturn: .125, IndexReturn: .25, Finance: .01, Costs: .02}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.ResidualReturn == 0 && math.Abs(r.Net+.03) < 1e-12) {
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
			bad.TrainEnd = math.NaN()
		case 3:
			bad.Costs = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.TrainEnd = 2
	if _, ok := x.Evaluate(); ok {
		t.Fatal("leak")
	}
}
