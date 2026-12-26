package strategy

import (
	"math"
	"testing"
)

func TestActivePullbackFrozen(t *testing.T) {
	x := ActivePullbackCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, PriorVolume: 10, Volume: 20, Minimum: 2, Support: 90, PriorHigh: 100, Retest: 95, Close: 102, Momentum: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Active && r.Continued && !r.Failed) {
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
			bad.PriorVolume = math.NaN()
		case 3:
			bad.Momentum = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Retest = 80
	if z, _ := x.Evaluate(); !z.Failed || z.Continued {
		t.Fatal(z)
	}
}
