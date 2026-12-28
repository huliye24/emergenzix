package strategy

import (
	"reflect"
	"testing"
	"time"
)

func TestT900x326LegacyNeutral(t *testing.T) {
	for _, x := range []int64{0, time.Date(2024, 1, 1, 13, 0, 0, 0, time.UTC).UnixMilli(), time.Date(2024, 7, 5, 2, 0, 0, 0, time.UTC).UnixMilli()} {
		if T900x326WeeklyMultiplier(x) != 1 || T900x326MonthlyMultiplier(x) != 1 || T900x326UTCHourMultiplier(x) != 1 || T900x326TotalSeasonalFactor(x) != 1 {
			t.Fatal(x)
		}
	}
}
func c016Fixture() (C016Plan, []C016Receipt) {
	start := time.Date(2024, 1, 1, 13, 0, 0, 0, time.UTC).UnixMilli()
	week := int64(7 * 24 * 60 * 60 * 1000)
	p := C016Plan{"SYNTHETIC_HOLDOUT", "data", "v1", "caller", "NET_RETURN_BP", "explicit", start - 1, start + 12*week - 1, start + 24*week, 50000, nil}
	for i := int64(0); i < 24; i++ {
		p.Episodes = append(p.Episodes, C016Episode{start + i*week, start + i*week + 1000})
	}
	h := C016PlanSHA(p)
	q := make([]C016Receipt, 0, 24)
	for _, x := range p.Episodes {
		q = append(q, C016Receipt{h, x.Start, x.End, x.End, 2, 1})
	}
	return p, q
}
func TestC016FrozenGroupingExactFamilyAndReplication(t *testing.T) {
	p, q := c016Fixture()
	before := append([]C016Receipt(nil), q...)
	r, e := C016Evaluate(p, q)
	if e != nil || r.ActualVerified || r.Expected != 24 || r.Known != 24 || len(r.Buckets) != 62 || r.FamilySize != 62 || !reflect.DeepEqual(q, before) {
		t.Fatal(r, e)
	}
	for _, k := range []int{1, 7 + 31 + 13} {
		b := r.Buckets[k]
		if b.Dev.Expected != 12 || b.Dev.Positive != 12 || b.Dev.NetBPSum != 12 || b.Holdout.Positive != 12 || b.DevBonferroniP != "31/1024" || b.HoldoutBonferroniP != "31/1024" || b.Status != "REPLICATED_SYNTHETIC_IID_ONLY" {
			t.Fatal(b)
		}
	}
	if r.Buckets[0].Status != "NO_DEV_EPISODES" {
		t.Fatal(r.Buckets[0])
	}
	for i := 12; i < 24; i++ {
		q[i].GrossBP = 0
	}
	r, e = C016Evaluate(p, q)
	if e != nil || r.Buckets[1].Status != "NOT_REPLICATED_SYNTHETIC" {
		t.Fatal(r, e)
	}
}
func TestC016NoLookaheadOrSurvivorSignificance(t *testing.T) {
	p, q := c016Fixture()
	q[0].AvailableAt = p.DevCutoff + 1
	r, e := C016Evaluate(p, q)
	if e != nil || r.Missing != 1 || r.Buckets[1].Status != "UNKNOWN_DEV_INCOMPLETE" || r.Buckets[1].DevBonferroniP != "" {
		t.Fatal(r, e)
	}
	p, q = c016Fixture()
	want, e := C016Evaluate(p, q)
	if e != nil {
		t.Fatal(e)
	}
	late := q[0]
	late.AvailableAt = p.DevCutoff + 1
	late.GrossBP = -100
	gotLate, e := C016Evaluate(p, append(append([]C016Receipt(nil), q...), late))
	if e != nil || !reflect.DeepEqual(want, gotLate) {
		t.Fatal("late dev receipt changed frozen evidence", gotLate, e)
	}
	p, q = c016Fixture()
	p.Cutoff = p.DevCutoff
	r, e = C016Evaluate(p, q)
	if e != nil || r.Known != 12 || r.Pending != 12 || r.Buckets[1].Status != "UNKNOWN_HOLDOUT_INCOMPLETE" {
		t.Fatal(r, e)
	}
	q[23].PlanSHA = "foreign"
	q[23].Start = -1
	got, e := C016Evaluate(p, q)
	if e != nil || !reflect.DeepEqual(r, got) {
		t.Fatal(got, e)
	}
}
func TestC016ValidationAndNonSignificant(t *testing.T) {
	p, q := c016Fixture()
	for i := range q {
		q[i].GrossBP = 1
	}
	r, e := C016Evaluate(p, q)
	if e != nil || r.Buckets[1].Dev.Zero != 12 || r.Buckets[1].DevBonferroniP != "1" || r.Buckets[1].Status != "NO_DEV_SIGNAL" {
		t.Fatal(r, e)
	}
	for _, bad := range []C016Receipt{q[0], {q[0].PlanSHA, q[1].Start, q[1].End, q[1].End - 1, 1, 1}, {q[0].PlanSHA, q[1].Start, q[1].End, q[1].End, 1, -1}, {q[0].PlanSHA, q[1].Start + 1, q[1].End, q[1].End, 1, 1}} {
		if _, e := C016Evaluate(p, append(append([]C016Receipt(nil), q[:1]...), bad)); e == nil {
			t.Fatal(bad)
		}
	}
	p.Episodes[1].Start = p.Episodes[0].End
	if _, e := C016Evaluate(p, nil); e == nil {
		t.Fatal("overlap or same boundary")
	}
}
