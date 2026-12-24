package historical

import (
	"math"
	"reflect"
	"testing"
)

func TestEnsembleEnergy(t *testing.T) {
	for _, c := range []struct {
		x    [][]float64
		y    []float64
		want float64
	}{
		{[][]float64{{3, 4}}, []float64{0, 0}, 5}, {[][]float64{{1}, {1}}, []float64{1}, 0}, {[][]float64{{0}, {2}}, []float64{0}, .5}, {[][]float64{{1}, {1}, {4}}, []float64{1}, 1.0 / 3}} {
		u := make([]string, len(c.y))
		for i := range u {
			u[i] = "u"
		}
		cp := make([][]float64, len(c.x))
		for i, v := range c.x {
			cp[i] = append([]float64(nil), v...)
		}
		a, e := EnsembleEnergy("fixed", u, c.x, c.y)
		if e != nil || math.Abs(a.Score-c.want) > 1e-12 || !reflect.DeepEqual(cp, c.x) {
			t.Fatal(a, e)
		}
		cp[0], cp[len(cp)-1] = cp[len(cp)-1], cp[0]
		b, _ := EnsembleEnergy("fixed", u, cp, c.y)
		if !reflect.DeepEqual(a, b) {
			t.Fatal(a, b)
		}
	}
	for _, x := range [][][]float64{nil, {{}}, {{math.NaN()}}, {{math.Inf(1)}}, {{math.MaxFloat64}}, make([][]float64, 257)} {
		if _, e := EnsembleEnergy("id", []string{"m"}, x, []float64{-math.MaxFloat64}); e == nil {
			t.Fatal("bad energy input")
		}
	}
}
