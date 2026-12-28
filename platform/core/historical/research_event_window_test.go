package historical

import (
	"reflect"
	"testing"
)

func eventFixture() (ResearchEventPlan, []ResearchEventMark) {
	p := ResearchEventPlan{"SYNTHETIC_ONLY", "fixture", "VALUE_ATOM", 1, 50, 1, []int64{-2, -1, 1, 2}, []ResearchEventSpec{{"a", "S", 10}, {"b", "S", 20}}}
	h := ResearchEventPlanSHA(p)
	r := []ResearchEventMark{}
	for _, v := range p.Events {
		for i, o := range p.Offsets {
			val := int64(10)
			if i >= 2 {
				if v.ID == "a" {
					val = 6
				} else {
					val = 12
				}
			}
			r = append(r, ResearchEventMark{h, v.ID, o, v.EventAt + o, v.EventAt + o, true, val})
		}
	}
	return p, r
}
func TestResearchEventPaired(t *testing.T) {
	p, r := eventFixture()
	cp := append([]ResearchEventMark(nil), r...)
	q, e := ResearchEventWindow(p, r)
	if e != nil || q.ExactMeanChange != "-1" || q.CompleteEvents != 2 || q.NegativeEvents != 1 || q.PositiveEvents != 1 || q.ActualVerified || !reflect.DeepEqual(cp, r) || q.Entries[0].ExactChange != "-4" {
		t.Fatal(q, e)
	}
}
func TestResearchEventMissingPIT(t *testing.T) {
	p, r := eventFixture()
	p.Cutoff = 11
	q, e := ResearchEventWindow(p, r)
	if e != nil || q.MeanKnown || q.Entries[0].NotDue != 2 || q.Entries[1].NotDue != 4 {
		t.Fatal(q, e)
	}
	p.Cutoff = 50
	r[0].AvailableAt = 11
	q, e = ResearchEventWindow(p, r)
	if e != nil || q.Entries[0].Late != 1 || q.CompleteEvents != 1 || q.ExactMeanChange != "2" {
		t.Fatal(q, e)
	}
}
func TestResearchEventOverlapAndInvalid(t *testing.T) {
	p, r := eventFixture()
	p.Events[1].EventAt = 14
	q, e := ResearchEventWindow(p, nil)
	if e != nil || q.OverlapEvents != 2 || q.MeanKnown {
		t.Fatal(q, e)
	}
	p, r = eventFixture()
	p.Events[1].ID = "a"
	if _, e = ResearchEventWindow(p, nil); e == nil {
		t.Fatal("duplicate event")
	}
	p, r = eventFixture()
	if _, e = ResearchEventWindow(p, append(r, r[0])); e == nil {
		t.Fatal("duplicate sample")
	}
	p.Unit = "different"
	if _, e = ResearchEventWindow(p, r); e == nil {
		t.Fatal("relabel")
	}
}
func TestResearchEventFutureInvisible(t *testing.T) {
	p, r := eventFixture()
	p.Cutoff = 11
	base, e := ResearchEventWindow(p, r)
	if e != nil {
		t.Fatal(e)
	}
	future := ResearchEventMark{EventID: "future-unbound", EventAt: 100, AvailableAt: 100, Known: true, Value: ResearchEventLimit + 1}
	q, e := ResearchEventWindow(p, append(r, future))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal(q, e)
	}
	future.Known = false
	future.AvailableAt = 0
	q, e = ResearchEventWindow(p, append(r, future))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal(q, e)
	}
}
func TestResearchEventForeignLate(t *testing.T) {
	p, r := eventFixture()
	base, e := ResearchEventWindow(p, r)
	if e != nil {
		t.Fatal(e)
	}
	x := ResearchEventMark{EventID: "foreign-late", Offset: -2, EventAt: 8, AvailableAt: 11, Known: true, Value: ResearchEventLimit + 1}
	q, e := ResearchEventWindow(p, append(r, x))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal("foreign late poisoned report", q, e)
	}
	x.Offset = 1
	x.EventAt = 11
	x.AvailableAt = 13
	q, e = ResearchEventWindow(p, append(r, x))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal("post late", q, e)
	}
	x.AvailableAt = 12
	if _, e = ResearchEventWindow(p, append(r, x)); e == nil {
		t.Fatal("timely foreign accepted")
	}
	x = r[0]
	x.AvailableAt = 11
	x.Value = ResearchEventLimit + 1
	q, e = ResearchEventWindow(p, append(r, x))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Fatal("late duplicate overrides timely", q, e)
	}
	q, e = ResearchEventWindow(p, append(r[1:], x, x))
	if e != nil || q.Entries[0].Late != 1 {
		t.Fatal("late-only count", q, e)
	}
}
