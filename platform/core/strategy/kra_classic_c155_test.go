package strategy

import (
	"math"
	"testing"
)

func TestConfirmedDivergenceFrozen(t *testing.T) {
	x := ConfirmedDivergenceCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Side: 1, First: 90, Second: 95, Third: 100, M1: 3, M2: 2, M3: 1, ConfirmedAt: 1, PriorClose: 100, Close: 105, Volume: 10}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Double && r.Triple && r.PVTChange == .5) {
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
			bad.Volume = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.ConfirmedAt = 2
	if _, ok := x.Evaluate(); ok {
		t.Fatal("repaint")
	}
}
