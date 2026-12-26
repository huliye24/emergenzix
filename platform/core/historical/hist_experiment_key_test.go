package historical

import (
	"testing"
	"time"
)

func TestHistExperimentKey(t *testing.T) {
	r := HistRequestV1{RequestID: "a", Source: "a10", Purpose: "offline", Contract: "BTC", Start: time.Unix(1, 0), End: time.Unix(9, 0), DataCutoff: 8, StrategyVersion: "v1", EngineVersion: "v1", Seed: "42", InputSummaries: map[string]string{"market": "m", "policy": "p", "costs": "c"}}
	k, e := HistExperimentKey(r)
	if e != nil {
		t.Fatal(e)
	}
	r.Source = "cpu"
	r.RequestID = "other"
	r.Budget = 2
	if z, _ := HistExperimentKey(r); k != z {
		t.Fatal("placement counted as sample")
	}
	for i := 0; i < 5; i++ {
		x := r
		switch i {
		case 0:
			x.Fee = .1
		case 1:
			x.StrategyVersion = "v2"
		case 2:
			x.DataCutoff--
		case 3:
			x.EngineVersion = "v2"
		case 4:
			x.InputSummaries = map[string]string{"market": "n", "policy": "p", "costs": "c"}
		}
		if y, e := HistExperimentKey(x); e != nil || y == k {
			t.Fatal(i, e)
		}
	}
	a := HistExperimentAttempt{"a", "1", "KHS", "one", 1}
	b := a
	b.Build = "two"
	if a.Reusable(b) || !a.Reusable(a) {
		t.Fatal("reuse")
	}
	delete(r.InputSummaries, "policy")
	if _, e := HistExperimentKey(r); e == nil {
		t.Fatal("missing policy")
	}
}
