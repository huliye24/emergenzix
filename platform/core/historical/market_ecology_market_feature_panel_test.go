package historical

import (
	"math"
	"reflect"
	"testing"
)

func me268Fixture() (ME268Plan, []ME268Observation) {
	id := ME268Identity{"SYNTHETIC_FEATURE_METADATA", "D", "V", "SYNTH-A", "VENUE", "SPOT", "1h", "FE-v1", "UTC_UNIX_MS"}
	p := ME268Plan{id, 10, 30, []ME268Field{{"state64", "src", "code", "v1", true, 20}, {"depth", "src", "lots", "v1", true, 10}, {"funding", "src", "bp", "v1", true, 20}, {"notApplicable", "src", "bp", "v1", false, 20}}}
	v := []ME268Observation{}
	for i, f := range p.Fields[:3] {
		v = append(v, ME268Observation{id, ME268PlanSHA(p), f.Name, f.Source, f.Unit, f.Version, string(rune('a' + i)), 25, 26, true, true, float64(i)})
	}
	return p, v
}
func TestME268CoverageAndFingerprint(t *testing.T) {
	p, v := me268Fixture()
	before := append([]ME268Observation(nil), v...)
	r, e := ME268Panel(p, v)
	if e != nil || r.Expected != 4 || r.Applicable != 3 || r.Valid != 3 || r.NotApplicable != 1 || r.CoverageNumerator != 3 || r.CoverageDenominator != 3 || r.TradingPermitted || r.Fingerprint == "" || !reflect.DeepEqual(before, v) {
		t.Fatal(r, e)
	}
	q, e := ME268Panel(p, v[:2])
	if e != nil || q.Missing != 1 || q.Valid != 2 || q.Fingerprint == r.Fingerprint {
		t.Fatal(q, e)
	}
	v[0], v[2] = v[2], v[0]
	q, e = ME268Panel(p, v)
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, q, e)
	}
	p.Fields[0], p.Fields[1] = p.Fields[1], p.Fields[0]
	q, e = ME268Panel(p, v)
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, q, e)
	}
	v[0].Value = 9
	q, e = ME268Panel(p, v)
	if e != nil || q.Fingerprint == r.Fingerprint {
		t.Fatal(q, e)
	}
}
func TestME268StaleConflictAndFuture(t *testing.T) {
	p, v := me268Fixture()
	v[1].ObservedAt = 19
	v[1].AvailableAt = 20
	v[2].Version = "v2"
	r, e := ME268Panel(p, v)
	if e != nil || r.Stale != 1 || r.Conflict != 1 || r.Valid != 1 {
		t.Fatal(r, e)
	}
	p, v = me268Fixture()
	base, e := ME268Panel(p, v)
	future := v[0]
	future.AvailableAt = 31
	future.Value = math.NaN()
	future.Identity.Asset = "foreign"
	q, e := ME268Panel(p, append(v, future))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal(q, e)
	}
	q, e = ME268Panel(p, append(v, v[0]))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal(q, e)
	}
	dup := v[0]
	dup.ReceiptID = "new"
	dup.Value = 1
	q, e = ME268Panel(p, append(v, dup))
	if e != nil || q.Conflict != 1 || q.Valid != 2 {
		t.Fatal(q, e)
	}
}
func TestME268RejectInvalid(t *testing.T) {
	for _, mut := range []func(*ME268Observation){func(x *ME268Observation) { x.Identity.Asset = "foreign" }, func(x *ME268Observation) { x.Unit = "wrong" }, func(x *ME268Observation) { x.Value = math.NaN() }, func(x *ME268Observation) { x.AvailableAt = x.ObservedAt - 1 }, func(x *ME268Observation) { x.Source = "wrong" }} {
		p, v := me268Fixture()
		mut(&v[0])
		if _, e := ME268Panel(p, v); e == nil {
			t.Fatal("invalid")
		}
	}
	p, v := me268Fixture()
	p.Fields[0].MaxAge = 10
	if _, e := ME268Panel(p, v); e == nil {
		t.Fatal("posthoc max age")
	}
}

func TestME268NoReceiptSentinelOmission(t *testing.T) {
	p, v := me268Fixture()
	base, e := ME268Panel(p, v)
	if e != nil {
		t.Fatal(e)
	}
	missing := v[0]
	missing.Known = false
	missing.ReceiptID = ""
	missing.ObservedAt = 0
	missing.AvailableAt = 0
	missing.Value = 0
	for _, rows := range [][]ME268Observation{append([]ME268Observation{missing}, v...), append(append([]ME268Observation(nil), v...), missing)} {
		got, e := ME268Panel(p, rows)
		if e != nil || !reflect.DeepEqual(got, base) {
			t.Errorf("zero sentinel alters receipt %v", e)
		}
	}
	q, e := ME268Panel(p, v[1:])
	got, e2 := ME268Panel(p, append([]ME268Observation{missing}, v[1:]...))
	if e != nil || e2 != nil || !reflect.DeepEqual(q, got) {
		t.Errorf("zero sentinel manufactures receipt or changes coverage %v %v", e, e2)
	}
	missing.ReceiptID = "fabricated"
	if _, e := ME268Panel(p, []ME268Observation{missing}); e == nil {
		t.Error("no receipt marker invents receipt hash")
	}
}
