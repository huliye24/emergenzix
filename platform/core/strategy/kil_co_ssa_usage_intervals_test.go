package strategy

import (
	"reflect"
	"testing"
)

func kilCO02v(s string, v uint64) KILCO02ValueID { return KILCO02ValueID{s, v} }
func kilCO02d(s string, v uint64) KILCO02Definition {
	return KILCO02Definition{kilCO02v(s, v), "OWNED_TEMP"}
}
func TestKILCO02DiamondAndPins(t *testing.T) {
	p := KILCO02Plan{Scope: "SYNTHETIC_OFFLINE", PlanID: "diamond", Inputs: []KILCO02Definition{{kilCO02v("input", 1), "BORROWED_INPUT"}}, Nodes: []KILCO02Node{{"n0", []KILCO02Definition{kilCO02d("r", 1)}, []KILCO02ValueID{kilCO02v("input", 1)}}, {"n1", []KILCO02Definition{kilCO02d("left", 1)}, []KILCO02ValueID{kilCO02v("r", 1)}}, {"n2", []KILCO02Definition{kilCO02d("right", 1)}, []KILCO02ValueID{kilCO02v("r", 1)}}, {"n3", []KILCO02Definition{kilCO02d("root", 1)}, []KILCO02ValueID{kilCO02v("left", 1), kilCO02v("right", 1)}}}, Pins: []KILCO02Pin{{"output", "OUTPUT", kilCO02v("root", 1)}, {"evidence", "EVIDENCE", kilCO02v("left", 1)}}}
	q, e := KILCO02Analyze(p)
	if e != nil || q.PeakOwned != 3 || q.PeakBorrowed != 1 || q.PeakAll != 4 || q.UseCount != 5 || q.Intervals[1].FirstUse != 1 || q.Intervals[1].LastUse != 2 || q.Intervals[2].LiveUntil != 4 || q.Intervals[4].LastUse != -1 || q.Intervals[4].LiveUntil != 4 {
		t.Fatal(q, e)
	}
	q.Intervals[1].UsePositions[0] = 99
	if r, e := KILCO02Analyze(p); e != nil || r.Intervals[1].UsePositions[0] != 1 || p.Nodes[1].Uses[0] != kilCO02v("r", 1) {
		t.Fatal(r, e)
	}
}
func TestKILCO02OverwriteRepeatedUseTerminal(t *testing.T) {
	p := KILCO02Plan{Scope: "SYNTHETIC_OFFLINE", PlanID: "overwrite", Nodes: []KILCO02Node{{"a", []KILCO02Definition{kilCO02d("r", 1)}, nil}, {"b", []KILCO02Definition{kilCO02d("r", 2)}, []KILCO02ValueID{kilCO02v("r", 1), kilCO02v("r", 1)}}, {"c", nil, []KILCO02ValueID{kilCO02v("r", 2)}}}}
	q, e := KILCO02Analyze(p)
	if e != nil || len(q.Intervals) != 2 || q.PeakOwned != 2 || q.UseCount != 3 || !reflect.DeepEqual(q.Intervals[0].UsePositions, []int{1, 1}) || q.Intervals[0].LastUse != 1 || q.Intervals[1].LastUse != 2 {
		t.Fatal(q, e)
	}
}
func TestKILCO02InvalidOrderOrphansAndCaps(t *testing.T) {
	fixture := func() KILCO02Plan {
		return KILCO02Plan{Scope: "SYNTHETIC_OFFLINE", PlanID: "x", Nodes: []KILCO02Node{{"a", []KILCO02Definition{kilCO02d("r", 1)}, nil}, {"b", nil, []KILCO02ValueID{kilCO02v("r", 1)}}}}
	}
	for _, f := range []func(*KILCO02Plan){func(p *KILCO02Plan) { p.Nodes[0], p.Nodes[1] = p.Nodes[1], p.Nodes[0] }, func(p *KILCO02Plan) { p.Nodes[0].Defines = append(p.Nodes[0].Defines, kilCO02d("orphan", 1)) }, func(p *KILCO02Plan) { p.Nodes[1].Uses[0] = kilCO02v("r", 2) }, func(p *KILCO02Plan) { p.Nodes[0].Uses = []KILCO02ValueID{kilCO02v("r", 1)} }, func(p *KILCO02Plan) { p.Nodes[1].ID = "a" }, func(p *KILCO02Plan) { p.Pins = []KILCO02Pin{{"x", "OUTPUT", kilCO02v("missing", 1)}} }, func(p *KILCO02Plan) { p.Nodes = make([]KILCO02Node, KILCO02MaxNodes+1) }} {
		p := fixture()
		f(&p)
		if q, e := KILCO02Analyze(p); e == nil || q.Intervals != nil {
			t.Fatal(q, e)
		}
	}
}

func TestKILCO02PersistentAndMultipleOutputs(t *testing.T) {
	p := KILCO02Plan{Scope: "SYNTHETIC_OFFLINE", PlanID: "persist", Inputs: []KILCO02Definition{{kilCO02v("in", 1), "PERSISTENT"}}, Nodes: []KILCO02Node{{"a", []KILCO02Definition{{kilCO02v("cache", 1), "PERSISTENT"}, kilCO02d("temp", 1)}, []KILCO02ValueID{kilCO02v("in", 1)}}, {"b", nil, []KILCO02ValueID{kilCO02v("cache", 1), kilCO02v("temp", 1)}}}, Pins: []KILCO02Pin{{"x", "OUTPUT", kilCO02v("temp", 1)}, {"y", "EVIDENCE", kilCO02v("cache", 1)}}}
	q, e := KILCO02Analyze(p)
	if e != nil || q.PeakPersistent != 2 || q.PeakOwned != 1 || q.PeakAll != 3 || q.Intervals[0].LiveUntil != 2 || q.Intervals[1].LiveUntil != 2 || q.Intervals[2].LiveUntil != 2 {
		t.Fatal(q, e)
	}
}
