package strategy

import (
	"math"
	"testing"
)

func TestImpulseDelayFrozen(t *testing.T) {
	x := ImpulseDelayCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Return: .05, Minimum: .03, Volume: 20, BaseVolume: 10, Multiple: 2, Width: 1, MaxWidth: 2, Level: 100, BreakClose: 102, DelayedFill: 104, Exit: 99, Cost: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Confirmed && r.Failed && r.Net == -6 && r.DelayCost == 2) {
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
			bad.Return = math.NaN()
		case 3:
			bad.Cost = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Volume = 19
	if z, _ := x.Evaluate(); z.Confirmed {
		t.Fatal(z)
	}
}
