package strategy

import (
	"math"
	"testing"
)

func TestFundingPairFrozen(t *testing.T) {
	x := FundingPairCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, CreditA: 5, DebitB: 2, FX: 2, Fees: 1, DelayLoss: 1, FilledA: 1, FilledB: 1, SettlementA: 2, SettlementB: 2}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Matched && r.Net == -1) {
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
			bad.CreditA = math.NaN()
		case 3:
			bad.SettlementB = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.FilledB = 0
	if z, _ := x.Evaluate(); z.Matched {
		t.Fatal(z)
	}
	x.SettlementA = 1
	if _, ok := x.Evaluate(); ok {
		t.Fatal("time mismatch")
	}
}
