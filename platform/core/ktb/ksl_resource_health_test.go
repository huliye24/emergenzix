package ktb

import (
	"math"
	"testing"
)

func TestHealth125(t *testing.T) {
	a, b := HealthKey{"ktb", "disk"}, HealthKey{"worker", "gpu"}
	l := map[HealthKey]HealthLimit{a: {100, 8000, 9000}, b: {math.MaxInt64, 1, 10000}}
	x, y := HealthSample{a, "1", 4, 80, 100}, HealthSample{b, "2", 5, math.MaxInt64, math.MaxInt64}
	for _, used := range []int64{0, 80, 90, 100} {
		x.Used = used
		r, ok := ResourceHealth(l, []HealthSample{y, x}, 5, 1)
		if !ok || r.Observed != 2 || r.Critical != 1+int(used/90) || r.Warn != map[int64]int{80: 1}[used] {
			t.Fatal(r)
		}
	}
	if _, ok := ResourceHealth(l, []HealthSample{x, x}, 5, 1); ok {
		t.Fatal("duplicate")
	}
	for _, at := range []int64{0, 2, 6} {
		x.At = at
		r, _ := ResourceHealth(l, []HealthSample{x}, 5, 1)
		if r.Unknown != 2 {
			t.Fatal(r)
		}
	}
}
