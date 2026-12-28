package strategy

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

func KILQB02Fixture() (KILQB02Plan, []KILQB02Receipt) {
	id := KILQB02Identity{"SYNTHETIC", "d", "src", "eval", "reward"}
	p := KILQB02Plan{Identity: id, FrozenAt: 1, Cutoff: 100, MinSupport: 2, Grid: []KILQB02Config{{0, 3}, {1, 3}, {1, 1}, {.5, 2}}}
	for _, n := range []string{"A", "B"} {
		q := KILQB02NodePlan{NodeID: n, StateSHA: n + "state"}
		for i := 0; i < 3; i++ {
			q.Opportunities = append(q.Opportunities, KILQB02Opportunity{fmt.Sprintf("%s-%d", n, i), int64(10 + i)})
		}
		p.Nodes = append(p.Nodes, q)
	}
	var rows []KILQB02Receipt
	for j, n := range p.Nodes {
		for i, a := range n.Opportunities {
			v := [][]float64{{10, -10, -10}, {3, 3, 3}}[j][i]
			rows = append(rows, KILQB02Receipt{id, KILQB02PlanDigest(p), n.NodeID, n.StateSHA, a.AttemptID, "terminal-" + a.AttemptID, "KNOWN", a.At, v})
		}
	}
	return p, rows
}
func TestKILQB02FrozenGridRankReversal(t *testing.T) {
	p, a := KILQB02Fixture()
	r, e := KILQB02AuditGrid(p, a)
	if e != nil || r.Status != "COMPLETE_RETROSPECTIVE_GRID" || r.Cells[0].Score != 10 || r.Cells[1].Score != 3 || math.Abs(r.Cells[2].Score+10.0/3) > 1e-14 || r.Cells[2].Rank != 2 || r.Cells[0].Rank != 1 || !r.Pairs[0].ReversalObserved || math.Abs(r.Nodes[0].FullMeanReference+10.0/3) > 1e-14 || !r.Sensitivity[0].RangeKnown {
		t.Fatal(r, e)
	}
	before := append([]KILQB02Receipt(nil), a...)
	q, e := KILQB02AuditGrid(p, a)
	if e != nil || !reflect.DeepEqual(q, r) || !reflect.DeepEqual(before, a) {
		t.Fatal(q, e)
	}
	a[0], a[5] = a[5], a[0]
	q, e = KILQB02AuditGrid(p, a)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
}
func TestKILQB02CensorAndFrozenGrid(t *testing.T) {
	p, a := KILQB02Fixture()
	a[1].Status = "FAILED"
	a[1].Reward = 0
	r, e := KILQB02AuditGrid(p, a)
	if e != nil || r.Nodes[0].Failed != 1 || r.Nodes[0].Known != 2 || r.Cells[0].ScoreKnown || r.Cells[0].EffectiveK != 2 || r.Pairs[0].Complete {
		t.Fatal(r, e)
	}
	p, a = KILQB02Fixture()
	r, e = KILQB02AuditGrid(p, a[1:])
	if e != nil || r.Nodes[0].Missing != 1 || r.Cells[2].ScoreKnown {
		t.Fatal(r, e)
	}
	p, a = KILQB02Fixture()
	a = append(a, a[0])
	r, e = KILQB02AuditGrid(p, a)
	if e != nil || r.Nodes[0].DuplicateRetries != 1 || r.Nodes[0].Known != 3 {
		t.Fatal(r, e)
	}
	p, a = KILQB02Fixture()
	p.Grid[0].Beta = .25
	if r, e = KILQB02AuditGrid(p, a); e == nil {
		t.Fatal("changed frozen grid", r)
	}
	p, a = KILQB02Fixture()
	p.Grid[1] = p.Grid[0]
	if r, e = KILQB02AuditGrid(p, a); e == nil {
		t.Fatal(r)
	}
	p, a = KILQB02Fixture()
	p.Grid[0].Beta = math.NaN()
	if r, e = KILQB02AuditGrid(p, a); e == nil {
		t.Fatal(r)
	}
	p, a = KILQB02Fixture()
	a[0].Reward = math.NaN()
	if r, e = KILQB02AuditGrid(p, a); e == nil {
		t.Fatal(r)
	}
	p, a = KILQB02Fixture()
	a[0].AvailableAt = 101
	a[0].Reward = math.NaN()
	r, e = KILQB02AuditGrid(p, a)
	if e != nil || r.Nodes[0].Missing != 1 || r.Cells[0].ScoreKnown {
		t.Fatal(r, e)
	}
}
func TestKILQB02TieAndInsufficientK(t *testing.T) {
	p, a := KILQB02Fixture()
	for j := 0; j < 3; j++ {
		a[j].Reward = 3
	}
	r, e := KILQB02AuditGrid(p, a)
	if e != nil || r.Cells[0].Rank != 1 || r.Cells[1].Rank != 1 || r.Pairs[0].ReversalObserved || r.Pairs[0].TieTransitionObserved {
		t.Fatal(r, e)
	}
	p.Grid[0].K = 4
	for i := range a {
		a[i].PlanSHA = KILQB02PlanDigest(p)
	}
	r, e = KILQB02AuditGrid(p, a)
	if e != nil || r.Cells[0].ScoreKnown || r.Cells[0].EffectiveK != 3 || r.Cells[0].RankKnown {
		t.Fatal(r, e)
	}
}

func TestKILQB02FutureOmission(t *testing.T) {
	p, a := KILQB02Fixture()
	want, e := KILQB02AuditGrid(p, append(append([]KILQB02Receipt{}, a[:1]...), a[2:]...))
	if e != nil {
		t.Fatal(e)
	}
	a[1].AvailableAt = 101
	a[1].TerminalID = a[0].TerminalID
	a[1].Reward = math.NaN()
	got, e := KILQB02AuditGrid(p, a)
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Fatal("late changes visible census", e)
	}
	p, a = KILQB02Fixture()
	want, e = KILQB02AuditGrid(p, a)
	if e != nil {
		t.Fatal(e)
	}
	late := a[0]
	late.AvailableAt = 101
	late.Status = "bad"
	late.Reward = math.NaN()
	got, e = KILQB02AuditGrid(p, append([]KILQB02Receipt{late}, a...))
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Fatal("late retry changed visible", e)
	}
	late.NodeID = "unknown"
	got, e = KILQB02AuditGrid(p, append(a, late))
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Fatal("future invalid node changed report", e)
	}
}
