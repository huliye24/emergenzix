package historical

import (
	"math"
	"testing"
)

func TestHorizon229(t *testing.T) {
	v := []HorizonObservation{{"a", "bp", "x", 60, 2, 4, false}, {"a", "bp", "y", 60, 5, 1, false}, {"a", "bp", "x", 300, 0, 0, true}}
	r, ok := HorizonErrors(v)
	if !ok || r[60].MAE != 3 || r[60].MSE != 10 || r[300].Defined || r[300].Missing != 1 {
		t.Fatal(r)
	}
	v[1].Forecast = math.MaxFloat64
	if _, ok := HorizonErrors(v); ok {
		t.Fatal("overflow")
	}
}
