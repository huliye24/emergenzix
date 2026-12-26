package strategy

import (
	"math"
	"testing"
)

func TestWilliamsRangeFrozen(t *testing.T) {
	x := WilliamsRangeCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, High: 110, Low: 100, Close: 102, RSI: 35, Lower: 103, Threshold: -80, NextNet: -2}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(r.PercentR == -80 && r.Oversold && !r.RSIOversold && r.BelowBand && r.Outcome < 0) {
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
			bad.High = math.NaN()
		case 3:
			bad.NextNet = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.High = 100
	x.Close = 100
	if _, ok := x.Evaluate(); ok {
		t.Fatal("zero range")
	}
}
