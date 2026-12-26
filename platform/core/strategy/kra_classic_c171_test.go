package strategy

import (
	"math"
	"testing"
)

func TestEventMomentumFrozen(t *testing.T) {
	x := EventMomentumCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Publish: 2, PreEnd: 1, PostStart: 2, PreGross: .1, PostGross: .05, Fee: .02, Funding: .02, Slippage: .02}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Before > 0 && r.After < 0 && r.Change < 0) {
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
			bad.Publish = math.NaN()
		case 3:
			bad.Slippage = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.PostStart = 1
	if _, ok := x.Evaluate(); ok {
		t.Fatal("pre-release")
	}
}
