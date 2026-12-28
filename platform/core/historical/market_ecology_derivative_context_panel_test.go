package historical

import (
	"reflect"
	"testing"
)

func me274Fixture() (ME274Plan, []ME274Observation) {
	id := ME274Identity{"SYNTHETIC_ENGINEERING", "D", "V", "S", "SYNTH-A", "VENUE", "C", "PERPETUAL", "UTC_UNIX_MS"}
	p := ME274Plan{id, [7]string{"1", "1", "1", "1", "1", "1", "1"}, 9, 20, 10, 70, 5, 100, 100}
	v := []ME274Observation{}
	fields, units := me274Fields(), me274Units()
	for i, x := range [][2]int64{{100, 10}, {110, 12}, {120, 8}, {115, 9}, {110, 8}} {
		e := int64(20 + i*10)
		for j, val := range []int64{x[0], 100, x[1], 2, -1, 3, 10} {
			eff := int64(0)
			if j == 3 {
				eff = e + 10
			}
			if j == 4 {
				eff = e
			}
			v = append(v, ME274Observation{id, ME274PlanSHA(p), fields[j], units[j], "1", e, e, e, eff, val, true})
		}
	}
	return p, v
}
func TestME274QuadrantsAndFunding(t *testing.T) {
	p, v := me274Fixture()
	before := append([]ME274Observation(nil), v...)
	r, e := ME274Audit(p, v)
	if e != nil || r.Quadrants != ([4]int{1, 1, 1, 1}) || r.KnownPairs != 4 || r.KnownFields[3] != 5 || r.KnownFields[4] != 5 || r.BasisKnown != 5 || r.FundingBasisDisagreement != 4 || r.Rows[1].BasisBP != "1000" || r.Rows[1].PriceStrength != "STRONG" || r.TradingPermitted || !reflect.DeepEqual(before, v) {
		t.Fatal(r, e)
	}
}
func TestME274LateMissingAndCutoff(t *testing.T) {
	p, v := me274Fixture()
	v[7].AvailableAt = 31
	v[7].Value = -1
	r, e := ME274Audit(p, v)
	q, e2 := ME274Audit(p, append(append([]ME274Observation(nil), v[:7]...), v[8:]...))
	if e != nil || e2 != nil || !reflect.DeepEqual(r, q) || r.UnknownPairs != 2 || r.KnownFields[0] != 4 {
		t.Fatal(r, q, e, e2)
	}
	p, v = me274Fixture()
	v[11].AvailableAt = 31 // settled receipt for slot30 unseen
	r, e = ME274Audit(p, v)
	if e != nil || r.KnownFields[3] != 5 || r.KnownFields[4] != 4 || r.Rows[1].Cells[4].Known {
		t.Fatal(r, e)
	}
	p.Cutoff = 30
	r, e = ME274Audit(p, v)
	if e != nil || r.Due != 2 || r.NotDue != 3 || r.NotDuePairs != 3 {
		t.Fatal(r, e)
	}
}
func TestME274Invalid(t *testing.T) {
	for _, mut := range []func(*ME274Observation){func(x *ME274Observation) { x.Identity.Asset = "bad" }, func(x *ME274Observation) { x.Identity.Contract = "other" }, func(x *ME274Observation) { x.Unit = "bad" }, func(x *ME274Observation) { x.AvailableAt-- }, func(x *ME274Observation) { x.Version = "2" }} {
		p, v := me274Fixture()
		mut(&v[0])
		if _, e := ME274Audit(p, v); e == nil {
			t.Fatal("invalid")
		}
	}
	p, v := me274Fixture()
	v[4].EffectiveAt = v[4].End + 1
	if _, e := ME274Audit(p, v); e == nil {
		t.Fatal("future settled")
	}
	p, v = me274Fixture()
	v[5].Value = 11
	if _, e := ME274Audit(p, v); e == nil {
		t.Fatal("taker > total")
	}
	p, v = me274Fixture()
	if _, e := ME274Audit(p, append(v, v[0])); e == nil {
		t.Fatal("duplicate")
	}
}

func TestME274SettledRevisionAndLateOffGrid(t *testing.T) {
	p, v := me274Fixture()
	v[11].EffectiveAt = v[4].EffectiveAt
	r, e := ME274Audit(p, v)
	if e != nil || r.KnownFields[4] != 5 {
		t.Fatal(r, e)
	}
	v[11].Value = -2
	if _, e := ME274Audit(p, v); e == nil {
		t.Error("same settled effective time conflicting value accepted")
	}
	p, v = me274Fixture()
	base, e := ME274Audit(p, v)
	if e != nil {
		t.Fatal(e)
	}
	late := v[0]
	late.End = 23
	late.AvailableAt = 24
	late.Field = "bad"
	late.Identity.Asset = "bad"
	got, e := ME274Audit(p, append(v, late))
	if e != nil || !reflect.DeepEqual(got, base) {
		t.Error("late unroutable slot changed visible report", e)
	}
	late.AvailableAt = 23
	if _, e := ME274Audit(p, append(v, late)); e == nil {
		t.Error("visible offgrid accepted")
	}
}

func TestME274SettledSnapshotSupport(t *testing.T) {
	p, v := me274Fixture()
	v[11].EffectiveAt = v[4].EffectiveAt
	r, e := ME274Audit(p, v)
	if e != nil || r.KnownFields[4] != 5 || r.SettledDistinctEffectiveTimes != 4 || r.FundingCountStatus != "FIELD_COUNTS_ARE_SYNTHETIC_SNAPSHOT_SUPPORT_NOT_ACTUAL_EVENTS" {
		t.Fatal(r, e)
	}
	// Forecast revisions targeting same future effective time need not equal.
	v[3].EffectiveAt = 70
	v[10].EffectiveAt = 70
	v[10].Value = 4
	if _, e := ME274Audit(p, v); e != nil {
		t.Fatal(e)
	}
}
