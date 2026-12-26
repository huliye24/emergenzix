package historical

import (
	"math"
	"testing"
)

func TestHolmAdjustedFamily(t *testing.T) {
	a := []HolmHypothesis{{"c", .2}, {"a", .01}, {"b", .04}}
	r, m, e := HolmAdjust(a, .08)
	if e != nil || m != 3 || a[0].ID != "c" || r["a"].Adjusted != .03 || r["b"] != (HolmDecision{.08, true}) || r["c"].Reject {
		t.Fatal(r, e)
	}
	for _, x := range []HolmHypothesis{{"", .5}, {"a", 0}, {"q", math.NaN()}, {"q", -1}} {
		if _, _, e = HolmAdjust(append(a, x), .05); e == nil {
			t.Fatal(x)
		}
	}
	r, _, e = HolmAdjust([]HolmHypothesis{{"b", .4}, {"a", .4}, {"z", 1}}, .5)
	if e != nil || r["a"] != r["b"] || r["a"].Adjusted != 1 {
		t.Fatal(r, e)
	}
}
