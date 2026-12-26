package historical

import (
	"math"
	"testing"
)

func TestResidual273(t *testing.T) {
	p := ResidualPlan{"ETH", "v", 1, 2, 1, 3, -2, .25}
	v := []ResidualPair{{"ETH", "v", 2, 2, 2, -.5, .25}, {"ETH", "v", 3, 3, 3, .5, -.125}}
	r, ok := AssetResiduals(p, v)
	if !ok || !r.Defined || r.Mean != .125 || r.Extreme != 1 || r.Min != 0 || r.Positive != 1 || r.RawRMS != .5 {
		t.Fatal(r)
	}
	if r, _ := AssetResiduals(p, v[:1]); r.Defined {
		t.Fatal("missing")
	}
	for i := 0; i < 4; i++ {
		a := v[0]
		switch i {
		case 0:
			a.BTCAt++
		case 1:
			a.Version = "b"
		case 2:
			a.BTCReturn = math.MaxFloat64
		case 3:
			a.Available = 4
		}
		if _, ok := AssetResiduals(p, []ResidualPair{a}); ok {
			t.Fatal(i)
		}
	}
}
