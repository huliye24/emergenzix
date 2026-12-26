package strategy

import (
	"math"
	"testing"
)

func TestLiquidityStressFrozen(t *testing.T) {
	x := LiquidityStressCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Gross: 4, Exposure: 1, Fee: 1, Slippage: 1, Multiplier: 4, Depth: 2, EqualNet: 1, MomentumNet: 3}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.Normal == 2 && r.Stress == -1 && r.VsEqual == 1 && r.VsMomentum == -1) {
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
			bad.Gross = math.NaN()
		case 3:
			bad.MomentumNet = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Depth = 0
	if z, _ := x.Evaluate(); !z.NoFill {
		t.Fatal(z)
	}
}
