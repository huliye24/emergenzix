package strategy

import (
	"math"
	"testing"
)

func TestSettlementStudyFrozen(t *testing.T) {
	x := SettlementStudyCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, AnnouncedAt: 1, SettleAt: 2, Forecast: .01, Actual: -.02, Notional: 100, PrePnL: 1, PostPnL: -2, Cost: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Net == -4 && r.Surprise == -3) {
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
			bad.AnnouncedAt = math.NaN()
		case 3:
			bad.Cost = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.SettleAt = 4
	if _, ok := x.Evaluate(); ok {
		t.Fatal("future")
	}
}
