package historical

import (
	"math"
	"testing"
)

func TestQuantile231(t *testing.T) {
	v := []WeightedPoint{{4, 1}, {0, 0}, {2, 1}, {2, 1}, {9, 1}}
	for i, y := range []float64{2, 2, 2, 4, 9} {
		x, ok := WeightedQuantile(v, float64(i)/4)
		if !ok || x != y || v[0].Value != 4 {
			t.Fatal(i, x)
		}
	}
	if x, ok := WeightedQuantile([]WeightedPoint{{1, math.MaxFloat64}, {2, math.MaxFloat64}, {3, 1}}, .5); !ok || x != 2 {
		t.Fatal(x)
	}
	for _, w := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, ok := WeightedQuantile([]WeightedPoint{{0, w}}, 1); ok {
			t.Fatal(w)
		}
	}
}
