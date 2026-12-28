package strategy

import (
	"reflect"
	"testing"
)

func c169Fixture() (C169Plan, []C169Observation) {
	id := C169Identity{"SYNTHETIC_METADATA_ONLY", "D", "V", "S", "VENUE", "UTC_UNIX_MS"}
	p := C169Plan{Identity: id, Windows: []C169Window{{"w1", 9, 10, 20, []string{"SYNTH-A", "SYNTH-B", "SYNTH-C"}}, {"w2", 19, 20, 30, []string{"SYNTH-D"}}, {"w3", 29, 30, 40, nil}}, Cutoff: 40}
	p.PlanSHA = C169Digest(p)
	v := []C169Observation{{id, p.PlanSHA, "w1", "SYNTH-A", "r1", 10, 11, true}, {id, p.PlanSHA, "w1", "SYNTH-B", "r2", 12, 14, true}, {id, p.PlanSHA, "w1", "SYNTH-C", "r3", 15, 20, true}, {id, p.PlanSHA, "w2", "SYNTH-D", "r4", 23, 24, true}}
	return p, v
}
func TestC169FrozenRosterAndDenominator(t *testing.T) {
	p, v := c169Fixture()
	r, e := C169Audit(p, v)
	if e != nil || r.Expected != 4 || r.Known != 4 || r.EmptyWindows != 1 || r.TradingPermitted || r.Rows[2].Symbol != "SYNTH-C" {
		t.Fatal(r, e)
	}
	swapped := append([]C169Observation(nil), v...)
	swapped[0], swapped[3] = swapped[3], swapped[0]
	q, e := C169Audit(p, swapped)
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, q, e)
	}
	p.Windows[0].Symbols[0] = "SYNTH-X"
	if _, e := C169Audit(p, v); e == nil {
		t.Fatal("changed frozen roster")
	}
}
func TestC169MissingLateAndCutoff(t *testing.T) {
	p, v := c169Fixture()
	q, e := C169Audit(p, v[1:])
	if e != nil || q.Missing != 1 || q.Expected != 4 {
		t.Fatal(q, e)
	}
	late := v[0]
	late.AvailableAt = 21
	late.Symbol = "bad"
	late.Identity.Source = "bad"
	r, e := C169Audit(p, append(v[1:], late))
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, q, e)
	}
	late.AvailableAt = 41
	late.WindowID = "bad"
	r, e = C169Audit(p, append(v[1:], late))
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, q, e)
	}
	p.Cutoff = 20
	r, e = C169Audit(p, v)
	if e != nil || r.Due != 3 || r.NotDue != 1 || r.Known != 3 {
		t.Fatal(r, e)
	}
}
func TestC169RejectInvalid(t *testing.T) {
	for _, mut := range []func(*C169Plan){func(p *C169Plan) { p.Windows[0].Symbols = append(p.Windows[0].Symbols, "SYNTH-X") }, func(p *C169Plan) { p.Windows[0].Symbols[1] = p.Windows[0].Symbols[0] }, func(p *C169Plan) { p.Windows[0].Symbols[0] = "BTC" }, func(p *C169Plan) { p.Windows[0].FrozenAt = p.Windows[0].Start }, func(p *C169Plan) { p.Windows[1].Start = 15 }} {
		p, _ := c169Fixture()
		mut(&p)
		p.PlanSHA = C169Digest(p)
		if _, e := C169Audit(p, nil); e == nil {
			t.Fatal("invalid plan")
		}
	}
	for _, mut := range []func(*C169Observation){func(x *C169Observation) { x.Symbol = "SYNTH-X" }, func(x *C169Observation) { x.AvailableAt = x.ObservedAt - 1 }, func(x *C169Observation) { x.ObservedAt = 20 }, func(x *C169Observation) { x.PlanSHA = "other" }} {
		p, v := c169Fixture()
		mut(&v[0])
		if _, e := C169Audit(p, v); e == nil {
			t.Fatal("bad receipt")
		}
	}
	p, v := c169Fixture()
	if _, e := C169Audit(p, append(v, v[0])); e == nil {
		t.Fatal("duplicate")
	}
}

func TestC169UnfrozenRosterInvisible(t *testing.T) {
	p, _ := c169Fixture()
	p.Cutoff = 15
	a, e := C169Audit(p, nil)
	if e != nil || a.Expected != 3 || len(a.Rows) != 3 || a.Windows != 1 || a.UnfrozenWindows != 2 || a.EmptyWindows != 0 {
		t.Fatal(a, e)
	}
	p.Windows[1].Symbols = []string{"SYNTH-NEW", "SYNTH-OTHER", "SYNTH-THIRD"}
	p.Windows[2].Symbols = []string{"SYNTH-HIDDEN"}
	p.PlanSHA = C169Digest(p)
	b, e := C169Audit(p, nil)
	if e != nil {
		t.Fatal(e)
	}
	b.PlanSHA = a.PlanSHA // global declared commitment may differ; visible prefix must not
	if !reflect.DeepEqual(a, b) {
		t.Fatal("future roster changes visible prefix", a, b)
	}
}
