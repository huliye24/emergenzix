package historical

import (
	"reflect"
	"testing"
)

func me278Fixture() (ME278Plan, []ME278Return) {
	id := ME278Identity{"SYNTHETIC_METADATA_ONLY", "D", "V", "S", "VENUE", "SYNTHETIC_CONTIGUOUS_UTC_GRID", "MICRO_NATURAL_LOG_RETURN", "UTC_UNIX_MS"}
	p := ME278Plan{id, 9, 100, 10, 5, []string{"SYNTH-A", "SYNTH-B", "SYNTH-C", "SYNTH-D"}, []ME278Event{{"e", "SHOCK", "SYNTH-A", 8, 40}, {"c", "CONTROL", "SYNTH-A", 8, 80}}, 1, []int{1, 2}}
	var v []ME278Return
	for _, e := range p.Events {
		for i, a := range p.Assets {
			for j, x := range [][3]int64{{1, 10, 0}, {1, 0, 7}, {1, -6, 0}, {1, 0, 0}}[i] {
				start := e.At + int64(j-1)*10
				v = append(v, ME278Return{id, ME278PlanSHA(p), e.ID, a, start, start + 10, start + 10, x, true})
			}
		}
	}
	return p, v
}
func TestME278ConditionalPaths(t *testing.T) {
	p, v := me278Fixture()
	before := append([]ME278Return(nil), v...)
	r, e := ME278Audit(p, v)
	if e != nil || r.ActualVerified || r.TradingPermitted || len(r.Rows) != 8 || r.Rows[0].Baseline.SumMicro != 1 || r.Rows[0].FirstDeclaredResponseSlots != 1 || r.Rows[1].FirstDeclaredResponseSlots != 2 || r.Rows[2].Responses[0].ResponseStatus != "NEGATIVE" || r.Rows[3].Responses[1].ResponseStatus != "NO_RESPONSE" || r.Rows[3].FirstResponseKnown || !reflect.DeepEqual(v, before) {
		t.Fatal(r, e)
	}
	if r.Counts[0].Kind != "SHOCK" || r.Counts[0].ExpectedEvents != 1 || r.Counts[2].Kind != "CONTROL" || r.Counts[2].ExpectedEvents != 1 {
		t.Fatal(r.Counts)
	}
}
func TestME278MissingAndAsOf(t *testing.T) {
	p, v := me278Fixture()
	r, e := ME278Audit(p, v[3:])
	if e != nil || r.Rows[0].Baseline.Missing != 1 || r.Rows[0].Responses[1].Missing != 2 || r.Rows[0].Responses[1].KnownTotal {
		t.Fatal(r, e)
	}
	p, v = me278Fixture()
	p.Cutoff = 50
	a, e := ME278Audit(p, v)
	future := ME278Return{End: 60, AvailableAt: 0, EventID: "bad", Asset: "bad"}
	b, e2 := ME278Audit(p, append(v, future))
	if e != nil || e2 != nil || !reflect.DeepEqual(a, b) || a.Rows[0].Responses[1].NotDue != 1 || a.Rows[0].Responses[1].KnownTotal {
		t.Fatal(a, b, e, e2)
	}
}
func TestME278RejectInvalid(t *testing.T) {
	for _, mut := range []func(*ME278Plan){func(p *ME278Plan) { p.Assets[0] = "BTC" }, func(p *ME278Plan) { p.Assets[1] = p.Assets[0] }, func(p *ME278Plan) { p.Events[1].At = 60 }, func(p *ME278Plan) { p.Events[1].ID = p.Events[0].ID }, func(p *ME278Plan) { p.Horizons = []int{2, 1} }} {
		p, v := me278Fixture()
		mut(&p)
		if _, e := ME278Audit(p, v); e == nil {
			t.Fatal("invalid plan")
		}
	}
	for _, mut := range []func(*ME278Return){func(x *ME278Return) { x.Start++ }, func(x *ME278Return) { x.AvailableAt-- }, func(x *ME278Return) { x.Identity.Calendar = "other" }, func(x *ME278Return) { x.Asset = "SYNTH-X" }} {
		p, v := me278Fixture()
		mut(&v[0])
		if _, e := ME278Audit(p, v); e == nil {
			t.Fatal("invalid row")
		}
	}
	p, v := me278Fixture()
	if _, e := ME278Audit(p, append(v, v[0])); e == nil {
		t.Fatal("duplicate")
	}
}

func TestME278BaselineActualAvailability(t *testing.T) {
	p, v := me278Fixture()
	v[0].AvailableAt = 41
	r, e := ME278Audit(p, v)
	q, e2 := ME278Audit(p, v[1:])
	if e != nil || e2 != nil || !reflect.DeepEqual(r, q) || r.Rows[0].Baseline.Missing != 1 || r.Rows[0].FirstResponseKnown || r.Counts[0].KnownEvents != 0 || r.Counts[0].MissingEvents != 1 {
		t.Fatal(r, q, e, e2)
	}
}

func TestME278LateBaselineMalformedOmission(t *testing.T) {
	p, v := me278Fixture()
	base, e := ME278Audit(p, v[1:])
	if e != nil {
		t.Fatal(e)
	}
	late := v[0]
	late.AvailableAt = 41
	late.Identity.Source = "bad"
	late.Asset = "bad"
	late.PlanSHA = "bad"
	late.LogMicro = 9999999999
	got, e := ME278Audit(p, append(v[1:], late))
	if e != nil || !reflect.DeepEqual(base, got) {
		t.Fatal("late baseline payload changed as-of", e)
	}
	late.AvailableAt = 40
	if _, e := ME278Audit(p, append(v[1:], late)); e == nil {
		t.Fatal("visible invalid baseline accepted")
	}
}
