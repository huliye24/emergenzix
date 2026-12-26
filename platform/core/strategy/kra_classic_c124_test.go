package strategy

import (
	"math"
	"testing"
)

func TestAnchorAgreementFrozen(t *testing.T) {
	x := AnchorAgreementCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Close: 100, EMA: 99, Value: 202, Volume: 2, ForwardChange: 5, Cost: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Joint == 0 && r.EMANet == 4 && r.AnchorNet == -6 && r.JointNet == 0) {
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
			bad.Close = math.NaN()
		case 3:
			bad.Cost = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Value = 190
	if z, _ := x.Evaluate(); z.JointNet != 4 {
		t.Fatal(z)
	}
}
