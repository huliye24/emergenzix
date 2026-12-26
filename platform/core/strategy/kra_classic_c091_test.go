package strategy

import (
	"math"
	"testing"
)

func TestMarginRiskFrozen(t *testing.T) {
	x := MarginRiskCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Notional: 100, Leverage: 5, LossFraction: .1, Fee: 1, Equity: 30, Budget: 11, Cap: 100}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Margin == 20 && r.PlannedLoss == 11 && r.WithinLimits) {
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
			bad.Notional = math.NaN()
		case 3:
			bad.Cap = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Leverage = 2
	if z, _ := x.Evaluate(); z.WithinLimits || z.PlannedLoss != 11 {
		t.Fatal(z)
	}
	x.Leverage = 10
	x.Cap = 99
	if z, _ := x.Evaluate(); z.WithinLimits {
		t.Fatal(z)
	}
}
