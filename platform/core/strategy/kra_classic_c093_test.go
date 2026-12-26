package strategy

import (
	"math"
	"testing"
)

func TestStopOrderingFrozen(t *testing.T) {
	x := StopOrderingCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Side: 1, Entry: 100, Mark: 80, Quantity: 1, Equity: 25, Maintenance: 6, Fill: 89, Stop: 90, MarkAt: 1, FillAt: 2}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.First == "margin-breach" && r.NetAtFill == -11) {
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
			bad.FillAt = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.FillAt = 1
	if _, ok := x.Evaluate(); ok {
		t.Fatal("tie")
	}
	x.MarkAt = 2
	if z, _ := x.Evaluate(); z.First != "stop-fill" {
		t.Fatal(z)
	}
}
