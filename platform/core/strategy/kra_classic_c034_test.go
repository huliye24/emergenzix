package strategy

import (
	"math"
	"testing"
)

func TestSizeControlFrozen(t *testing.T) {
	x := SizeControlCase{Snapshot: "fixture-v1", FrozenAt: 1, Available: 2, AsOf: 3, Known: true, Small: 5, Large: 2, QualityGap: 2, Coefficient: 2, Depth: 10, Minimum: 10, Tradable: 1}
	before := x
	r, ok := x.Evaluate()
	if !ok || !(!r.Excluded && r.Raw == 3 && r.Adjusted == -1) {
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
			bad.Small = math.NaN()
		case 3:
			bad.Tradable = math.Inf(1)
		case 4:
			bad.FrozenAt = 3
		}
		if _, ok := bad.Evaluate(); ok {
			t.Fatal("invalid evidence accepted", i)
		}
	}
	x.Depth = 0
	if z, _ := x.Evaluate(); !z.Excluded {
		t.Fatal(z)
	}
}
