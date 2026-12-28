package strategy

import (
	"fmt"
	"reflect"
	"testing"
)

func KILQB03Fixture() (KILQB03Plan, []KILQB03Attempt) {
	id := KILQB03Identity{"SYNTHETIC", "d", "src", "eval", "reward"}
	p := KILQB03Plan{Identity: id, FrozenAt: 1, Cutoff: 1000, Quota: 2, K: 2, Mode: "MATCHED_PREFIX", Seed: 7}
	var a []KILQB03Attempt
	for j, n := range []int{2, 100} {
		idn := []string{"A", "B"}[j]
		q := KILQB03NodePlan{NodeID: idn, StateSHA: idn + "state", WindowStart: 10, WindowEnd: 200, Cutoff: 300, CostBudget: 1000, DepthBudget: 3}
		for i := 0; i < n; i++ {
			key := fmt.Sprintf("key-%03d", i)
			aid := idn + key
			at := int64(10 + i)
			q.Opportunities = append(q.Opportunities, KILQB03Opportunity{key, aid, at})
			v := float64(i%2 - 1)
			if i == 99 {
				v = 20
			}
			a = append(a, KILQB03Attempt{id, "", idn, q.StateSHA, key, aid, "term" + key, "KNOWN", at, 1, 1, v})
		}
		p.Nodes = append(p.Nodes, q)
	}
	KILQB03Bind(p, a)
	return p, a
}
func KILQB03Bind(p KILQB03Plan, a []KILQB03Attempt) {
	for i := range a {
		a[i].PlanSHA = KILQB03PlanDigest(p)
	}
}
func TestKILQB03MatchedPrefixKnownZeroLoss(t *testing.T) {
	p, a := KILQB03Fixture()
	r, e := KILQB03AuditMatched(p, a)
	if e != nil || !r.Comparable || r.Nodes[0].Known != 2 || r.Nodes[1].Known != 100 || r.Nodes[0].MatchedMax != 0 || r.Nodes[1].MatchedMax != 0 || r.Nodes[1].FullMax != 20 {
		t.Fatal(r, e)
	}
	a = append(a, a[0])
	q, e := KILQB03AuditMatched(p, a)
	if e != nil || !q.Comparable || q.Nodes[0].DuplicateRetries != 1 || q.Nodes[0].DistinctTerminal != 2 {
		t.Fatal(q, e)
	}
	p.K = 3
	KILQB03Bind(p, a)
	q, e = KILQB03AuditMatched(p, a)
	if e != nil || q.Comparable {
		t.Fatal(q, e)
	}
}
func TestKILQB03FrozenSelectionAndCensor(t *testing.T) {
	p, a := KILQB03Fixture()
	p.Mode = "SEEDED_MATCHED_SUBSAMPLE"
	KILQB03Bind(p, a)
	r, e := KILQB03AuditMatched(p, a)
	if e != nil || !r.Comparable {
		t.Fatal(r, e)
	}
	q, e := KILQB03AuditMatched(p, a[1:])
	if e != nil || q.Comparable || !reflect.DeepEqual(q.MatchedOpportunityKeys, r.MatchedOpportunityKeys) {
		t.Fatal(q, e)
	}
	p, a = KILQB03Fixture()
	a[0].Status = "FAILED"
	a[0].Reward = 0
	q, e = KILQB03AuditMatched(p, a)
	if e != nil || q.Comparable || q.Nodes[0].Failed != 1 || q.Nodes[0].MatchedCensored != 1 {
		t.Fatal(q, e)
	}
	p, a = KILQB03Fixture()
	a[0].Cost = 2
	q, e = KILQB03AuditMatched(p, a)
	if e != nil || q.Comparable {
		t.Fatal(q, e)
	}
	p, a = KILQB03Fixture()
	p.Nodes[0].Cutoff = 301
	KILQB03Bind(p, a)
	q, e = KILQB03AuditMatched(p, a)
	if e != nil || q.Comparable {
		t.Fatal(q, e)
	}
	p, a = KILQB03Fixture()
	a[1].TerminalID = a[0].TerminalID
	if q, e = KILQB03AuditMatched(p, a); e == nil {
		t.Fatal(q)
	}
	p, a = KILQB03Fixture()
	q, e = KILQB03AuditMatched(p, nil)
	if e != nil || q.Comparable || q.Nodes[0].Missing != 2 {
		t.Fatal(q, e)
	}
}

func TestKILQB03SeedPlanBinding(t *testing.T) {
	p, a := KILQB03Fixture()
	p.Seed++
	if q, e := KILQB03AuditMatched(p, a); e == nil {
		t.Fatal(q)
	}
}

func TestKILQB03FutureOmission(t *testing.T) {
	p, a := KILQB03Fixture()
	want, e := KILQB03AuditMatched(p, append(append([]KILQB03Attempt{}, a[:1]...), a[2:]...))
	if e != nil {
		t.Fatal(e)
	}
	a[1].AvailableAt = 301
	a[1].TerminalID = a[0].TerminalID
	a[1].Cost = -1
	a[1].Reward = 0
	got, e := KILQB03AuditMatched(p, a)
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Fatal("late changes visible census", e)
	}
	p, a = KILQB03Fixture()
	want, e = KILQB03AuditMatched(p, a)
	if e != nil {
		t.Fatal(e)
	}
	late := a[0]
	late.AvailableAt = 301
	late.Status = "bad"
	late.Depth = -1
	got, e = KILQB03AuditMatched(p, append([]KILQB03Attempt{late}, a...))
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Fatal("late retry changed visible", e)
	}
	late.NodeID = "unknown"
	late.AvailableAt = p.Cutoff + 1
	got, e = KILQB03AuditMatched(p, append(a, late))
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Fatal("future invalid node changed report", e)
	}
}
