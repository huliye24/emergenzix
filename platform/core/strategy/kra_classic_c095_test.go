package strategy

import (
	"math"
	"testing"
)

func TestStopStreakFrozen(t *testing.T) {
	x := StopStreakCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, PreviousUsed: 5, Loss: 2, Budget: 8, PreviousStreak: 2, MaxStreak: 3, Stopped: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Pause && r.Streak == 3 && r.Used == 7) {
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
			bad.PreviousUsed = math.NaN()
		case 3:
			bad.Stopped = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Stopped = 0
	x.Loss = 3
	if z, _ := x.Evaluate(); !z.Pause || z.Used != 8 || z.Streak != 0 {
		t.Fatal(z)
	}
}
