package strategy

import (
	"math"
	"reflect"
	"testing"
)

func kilQB04Fixture() (KILQB04Plan, []KILQB04Reward, []KILQB04Competitor) {
	id := KILQB04Identity{"SYNTHETIC_OFFLINE", "fixture", "1", "reward", "unit", "r1", "TOP_K_BLEND_FIXED_K_BINARY64_RANK_V2"}
	p := KILQB04Plan{id, 1, 20, "candidate", []string{"a", "b", "c"}, []string{"other"}, 2, 1, 0, 1}
	ps := KILQB04PlanDigest(p)
	a := []KILQB04Reward{{id, "a", "ra", "VALID", ps, 2, 3, 100}, {id, "b", "rb", "VALID", ps, 2, 3, 10}, {id, "c", "rc", "VALID", ps, 2, 3, 9}}
	c := []KILQB04Competitor{{id, "other", "rr", "VALID", ps, 2, 3, 30}}
	return p, a, c
}
func kilQB04Refresh(p KILQB04Plan, a []KILQB04Reward, c []KILQB04Competitor) {
	ps := KILQB04PlanDigest(p)
	for i := range a {
		a[i].PlanSHA = ps
	}
	for i := range c {
		c[i].PlanSHA = ps
	}
}
func TestKILQB04FixedKFullMeanAndRank(t *testing.T) {
	p, a, c := kilQB04Fixture()
	before := append([]KILQB04Reward(nil), a...)
	q, e := KILQB04Audit(p, a, c)
	if e != nil || q.Status != "KNOWN_SYNTHETIC_INFLUENCE" || q.BaseBlend != 55 || q.FullMeanExact != "119/3" || q.LowerTailMean != 9 || q.LargestInfluence != 45.5 || q.Rank != 1 || q.RankChangedCount != 1 || q.Deletions[0].BlendExact != "19/2" || q.Deletions[0].Rank != 2 || q.ShareExact != "91/92" || !reflect.DeepEqual(before, a) {
		t.Fatal(q, e)
	}
	a[0], a[2] = a[2], a[0]
	r, e := KILQB04Audit(p, a, c)
	if e != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, e)
	}
}
func TestKILQB04TiesNegativeAndMissing(t *testing.T) {
	p, a, c := kilQB04Fixture()
	p.Beta = 0
	for i := range a {
		a[i].Value = -5
	}
	kilQB04Refresh(p, a, c)
	r, e := KILQB04Audit(p, a, c)
	if e != nil || r.BaseBlend != -5 || r.LargestInfluence != 0 || r.ShareKnown || r.RankChangedCount != 0 {
		t.Fatal(r, e)
	}
	p.Beta = 1
	p.K = 3
	kilQB04Refresh(p, a, c)
	r, e = KILQB04Audit(p, a, c)
	if e != nil || !r.FullKnown || r.DeletionKnown != 0 || r.Status != "UNKNOWN_INSUFFICIENT_AFTER_DELETION" {
		t.Fatal(r, e)
	}
	p.K = 2
	kilQB04Refresh(p, a, c)
	r, e = KILQB04Audit(p, a[:2], c)
	if e != nil || r.FullKnown || r.Unknown != 1 {
		t.Fatal(r, e)
	}
	a[2].Status = "FAILED"
	a[2].Value = 0
	r, e = KILQB04Audit(p, a, c)
	if e != nil || r.FullKnown || r.Failed != 1 {
		t.Fatal(r, e)
	}
}
func TestKILQB04InvalidAndExtreme(t *testing.T) {
	p, a, c := kilQB04Fixture()
	p.Beta = 2
	kilQB04Refresh(p, a, c)
	if q, e := KILQB04Audit(p, a, c); e == nil {
		t.Fatal(q)
	}
	p, a, c = kilQB04Fixture()
	a[0].Value = math.MaxFloat64
	a[1].Value = -math.MaxFloat64
	a[2].Value = 0
	q, e := KILQB04Audit(p, a, c)
	if e != nil || q.FullMean != 0 || !q.FullKnown {
		t.Fatal(q, e)
	}
	p, a, c = kilQB04Fixture()
	a[1].Receipt = a[0].Receipt
	if q, e = KILQB04Audit(p, a, c); e == nil {
		t.Fatal(q)
	}
	p, a, c = kilQB04Fixture()
	a[0].Value = math.NaN()
	if q, e = KILQB04Audit(p, a, c); e == nil {
		t.Fatal(q)
	}
}

func TestKILQB04ReviewerCommonRankPrecision(t *testing.T) {
	p, a, c := kilQB04Fixture()
	p.K = 3
	a[0].Value = .1
	a[1].Value = .1
	a[2].Value = math.Nextafter(.1, 0)
	c[0].Score = .1
	kilQB04Refresh(p, a, c)
	q, e := KILQB04Audit(p, a, c)
	if e != nil || q.BaseBlend != .1 || q.Rank != 1 {
		t.Fatal("same binary64 displayed score must tie", q, e)
	}
}
