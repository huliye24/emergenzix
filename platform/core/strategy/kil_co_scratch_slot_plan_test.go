package strategy

import (
	"math"
	"reflect"
	"testing"
)

func kilCO03v(id, owner string, shape []uint64, align uint64, define, last int, pin bool) KILCO03Value {
	return KILCO03Value{id, owner, "F64", shape, align, define, last, pin}
}
func kilCO03fixture() KILCO03Plan {
	return KILCO03Plan{"SYNTHETIC_OFFLINE", "p", 10, 256, []KILCO03Value{kilCO03v("cache", "SHARED_READ_ONLY_CACHE", []uint64{1}, 32, -1, 1, false), kilCO03v("a", "OWNED_TEMP", []uint64{1}, 16, 0, 1, false), kilCO03v("b", "OWNED_TEMP", []uint64{1}, 16, 1, 2, false), kilCO03v("c", "OWNED_TEMP", []uint64{1}, 16, 3, 4, true), kilCO03v("d", "OWNED_TEMP", []uint64{1}, 16, 5, 6, false), kilCO03v("e", "OWNED_TEMP", []uint64{2}, 16, 7, 8, false)}}
}
func TestKILCO03StrictLifetimesPinnedAndShape(t *testing.T) {
	p := kilCO03fixture()
	q, e := KILCO03PlanScratch(p)
	if e != nil || len(q.Slots) != 3 || q.ScratchBytes != 48 || q.ExternalBytes != 32 || q.PlannedPeakResidentBytes != 80 || q.Assignments[0].Slot != -1 || q.Assignments[1].Slot != 0 || q.Assignments[2].Slot != 1 || q.Assignments[3].Slot != 0 || q.Assignments[3].LiveUntil != 10 || q.Assignments[4].Slot != 1 || q.Assignments[5].Slot != 2 {
		t.Fatal(q, e)
	}
	p.ResidentCap = 79
	q, e = KILCO03PlanScratch(p)
	if e != nil || q.Status != "HOLD_RESIDENT_CAP" || q.Assignments != nil || q.Slots != nil {
		t.Fatal(q, e)
	}
}
func TestKILCO03AlignmentAndNoAlias(t *testing.T) {
	p := KILCO03Plan{"SYNTHETIC_OFFLINE", "align", 3, 128, []KILCO03Value{kilCO03v("a", "OWNED_TEMP", []uint64{1}, 8, 0, 1, false), kilCO03v("b", "OWNED_TEMP", []uint64{1}, 32, 1, 2, false)}}
	q, e := KILCO03PlanScratch(p)
	if e != nil || q.Slots[1].Offset != 32 || q.ScratchBytes != 64 {
		t.Fatal(q, e)
	}
	before := append([]uint64(nil), p.Values[0].Shape...)
	q.Slots[0].Shape[0] = 999
	if !reflect.DeepEqual(before, p.Values[0].Shape) {
		t.Fatal("metadata alias")
	}
	r, e := KILCO03PlanScratch(p)
	if e != nil || r.Slots[0].Shape[0] != 1 {
		t.Fatal(r, e)
	}
	p.Values[0], p.Values[1] = p.Values[1], p.Values[0]
	s, e := KILCO03PlanScratch(p)
	if e != nil || !reflect.DeepEqual(s, r) {
		t.Fatal(s, e)
	}
}
func TestKILCO03InvalidAndOverflow(t *testing.T) {
	for _, f := range []func(*KILCO03Plan){func(p *KILCO03Plan) { p.Values[1].Shape = []uint64{math.MaxUint64} }, func(p *KILCO03Plan) { p.Values[1].Alignment = 3 }, func(p *KILCO03Plan) { p.Values[1].DType = "wrong" }, func(p *KILCO03Plan) { p.Values[1].LastRead = -1 }, func(p *KILCO03Plan) { p.Values[1].ID = p.Values[0].ID }, func(p *KILCO03Plan) { p.Values[0].Define = 0 }, func(p *KILCO03Plan) { p.Values[1].Define = 2; p.Values[1].LastRead = 1 }, func(p *KILCO03Plan) { p.Values = make([]KILCO03Value, KILCO03MaxValues+1) }} {
		p := kilCO03fixture()
		f(&p)
		if q, e := KILCO03PlanScratch(p); e == nil || q.Assignments != nil {
			t.Fatal(q, e)
		}
	}
}
