package historical

import (
	"math"
	"testing"
)

func TestFirstCUSUM(t *testing.T) {
	for _, d := range []int{-1, 1} {
		v := float64(2 * d)
		r, e := FirstCUSUM([]CUSUMSample{{1, v}, {2, v}, {5, math.NaN()}}, 0, 1, 2)
		if e != nil || r.Step != 2 || r.Direction != d {
			t.Fatal(r, e)
		}
	}
	if _, e := FirstCUSUM([]CUSUMSample{{1, 1}, {2, 1}, {5, 1}}, 1, 0, 1); e == nil {
		t.Fatal("gap")
	}
	if r, e := FirstCUSUM([]CUSUMSample{{1, 1}}, 1, 0, 1); e != nil || r.Direction != 0 {
		t.Fatal(r, e)
	}
}
