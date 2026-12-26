package strategy

import (
	"math"
	"testing"
)

func TestKeltnerStepFrozen(t *testing.T) {
	x := KeltnerStepCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, PriorEMA: 100, PriorATR: 2, Alpha: .5, Smooth: .5, Multiple: 1, Previous: 100, High: 106, Low: 104, Close: 106, Donchian: 105, Bollinger: 110}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.EMA == 103 && r.ATR == 4 && r.Upper == 107 && !r.Above && r.VsDonchian && !r.VsBollinger) {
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
			bad.PriorEMA = math.NaN()
		case 3:
			bad.Bollinger = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}

}
