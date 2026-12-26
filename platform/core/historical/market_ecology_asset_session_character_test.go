package historical

import (
	"math"
	"testing"
	"time"
)

func TestSessions286(t *testing.T) {
	a := time.Date(2024, 1, 7, 23, 0, 0, 0, time.UTC).Unix()
	p := SessionPlan{Contract: "X", Start: a, End: a + 10800, Step: 3600, Cutoff: a + 7200}
	for i := range p.Bucket {
		p.Bucket[i] = "weekday"
		if i >= 120 {
			p.Bucket[i] = "weekend"
		}
	}
	v := []SessionSample{{"X", a, a, -.125, 0}, {"X", a + 7200, a + 7200, 0, 2}}
	r, ok := AssetSessions(p, v)
	if !ok || r["weekday"].Defined || r["weekday"].Missing != 1 || r["weekday"].Flat != 1 || r["weekend"].Down != 1 || r["weekend"].MeanAbs != .125 {
		t.Fatal(r)
	}
	for _, x := range [][]SessionSample{{v[1], v[0]}, {v[0], v[0]}, {{"X", a, a, 0, math.Inf(1)}}} {
		if _, ok := AssetSessions(p, x); ok {
			t.Fatal(x)
		}
	}
}
