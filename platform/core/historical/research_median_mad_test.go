package historical

import (
	"math"
	"testing"
)

func TestMedianMADRobust(t *testing.T) {
	x := []float64{100, 1, 3, 2}
	r, e := MedianMAD(x)
	if e != nil || r.Median != 2.5 || r.MAD != 1 || x[0] != 100 {
		t.Fatal(r, e)
	}
	r, e = MedianMAD([]float64{math.MaxFloat64, math.MaxFloat64})
	if e != nil || !r.Degenerate || r.Median != math.MaxFloat64 {
		t.Fatal(r, e)
	}
	for _, a := range [][]float64{nil, {math.NaN()}, {-math.MaxFloat64, math.MaxFloat64, math.MaxFloat64}} {
		if _, e = MedianMAD(a); e == nil {
			t.Fatal(a)
		}
	}
}
