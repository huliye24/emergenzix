package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func kILSN08TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func kILSN08Fixture() (KILSN08Plan, []KILSN08Proposal, []KILSN08Eval, []KILSN08Pin) {
	h := kILSN08TestSHA
	c := KILSN08Context{"SYNTHETIC_DEVELOPMENT", h("data"), h("split"), h("eval"), h("reward"), h("window"), 1, 10}
	p := KILSN08Plan{20, 100, []KILSN08Context{c}, []KILSN08Run{{h("run1"), "MCTS", h("policy"), "FAMILY", "v1", 30}, {h("run2"), "GP", h("policy2"), "FAMILY", "v1", 30}}}
	cs := KILSN08ContextSHA(c)
	a := KILSN08Proposal{h("p1"), h("a1"), p.Runs[0].ID, h("expr"), cs, "EVALUATED", h("e1"), nil, 21, 2}
	b := KILSN08Proposal{h("p2"), h("a2"), p.Runs[1].ID, a.ExpressionSHA, cs, "CACHE_REUSE", a.EvalID, []string{a.ID}, 31, 1}
	e := KILSN08Eval{a.EvalID, a.ID, a.ExpressionSHA, cs, h("result"), h("checker"), "", 25, 10}
	e.ReceiptSHA = KILSN08EvalSHA(e)
	return p, []KILSN08Proposal{a, b}, []KILSN08Eval{e}, []KILSN08Pin{{e.ID, e.ReceiptSHA, e.CheckerSHA, 26}}
}
func TestKILSN08CrossSearchReuse(t *testing.T) {
	p, v, e, pins := kILSN08Fixture()
	r, err := KILSN08Audit(p, v, e, pins)
	if err != nil || r.Proposed != 2 || r.Unique != 1 || r.Duplicate != 1 || r.Evaluated != 1 || r.CacheReuse != 1 || r.ActualVerified {
		t.Fatal(r, err)
	}
	v[0], v[1] = v[1], v[0]
	q, err := KILSN08Audit(p, v, e, pins)
	if err != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(q, err)
	}
	v[0].Parents[0] = "changed"
	if r.Proposals[1].Parents[0] == "changed" {
		t.Fatal("alias")
	}
}
func TestKILSN08MutationStaleCycleAndRetry(t *testing.T) {
	for _, f := range []func(*KILSN08Plan, []KILSN08Proposal, []KILSN08Eval, []KILSN08Pin){func(p *KILSN08Plan, v []KILSN08Proposal, e []KILSN08Eval, r []KILSN08Pin) {
		v[1].ExpressionSHA = kILSN08TestSHA("mutated")
	}, func(p *KILSN08Plan, v []KILSN08Proposal, e []KILSN08Eval, r []KILSN08Pin) { r[0].CheckedAt = 32 }, func(p *KILSN08Plan, v []KILSN08Proposal, e []KILSN08Eval, r []KILSN08Pin) {
		v[0].Parents = []string{v[1].ID}
	}, func(p *KILSN08Plan, v []KILSN08Proposal, e []KILSN08Eval, r []KILSN08Pin) {
		v[1].AttemptID = v[0].AttemptID
	}, func(p *KILSN08Plan, v []KILSN08Proposal, e []KILSN08Eval, r []KILSN08Pin) { p.Runs[0].Budget = 11 }} {
		p, v, e, pins := kILSN08Fixture()
		f(&p, v, e, pins)
		q, err := KILSN08Audit(p, v, e, pins)
		if err == nil || !reflect.DeepEqual(q, KILSN08Report{}) {
			t.Fatal(q, err)
		}
	}
}
func TestKILSN08DifferentWindow(t *testing.T) {
	p, v, e, pins := kILSN08Fixture()
	c := p.Contexts[0]
	c.WindowSHA = kILSN08TestSHA("new window")
	p.Contexts = append(p.Contexts, c)
	v[1].ContextSHA = KILSN08ContextSHA(c)
	v[1].Status = "PROPOSED"
	v[1].EvalID = ""
	q, err := KILSN08Audit(p, v, e, pins)
	if err != nil || q.Unique != 2 || q.CacheReuse != 0 {
		t.Fatal(q, err)
	}
}
