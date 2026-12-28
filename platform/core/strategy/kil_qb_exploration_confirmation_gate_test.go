package strategy

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func kilQB05Hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func kilQB05Fixture() (KILQB05Plan, []KILQB05Attempt) {
	c := KILQB05Contract{"raw-reward", "reward", "unit", "cost1", "decision1", 100}
	p := KILQB05Plan{"SYNTHETIC_OFFLINE", kilQB05Hash("program"), kilQB05Hash("cfg"), "frozen selected candidate", 1, 100, c, c, []KILQB05Slot{{"a", "s1", kilQB05Hash("search"), kilQB05Hash("w1"), "search-source", 10, 20}, {"b", "s2", kilQB05Hash("search"), kilQB05Hash("w1"), "search-source", 10, 20}}, []KILQB05Slot{{"c", "s3", kilQB05Hash("dev"), kilQB05Hash("w2"), "dev-source", 30, 40}, {"d", "s4", kilQB05Hash("dev"), kilQB05Hash("w2"), "dev-source", 30, 40}}, 1, 1, 2, 0, 0}
	r := []KILQB05Attempt{}
	for _, s := range p.Search {
		v := 100.
		if s.ID == "b" {
			v = 0
		}
		r = append(r, KILQB05Attempt{KILQB05PlanDigest(p), p.ProgramSHA, p.ConfigSHA, "SEARCH", kilQB05Hash(s.ID), "VALID", p.SearchContract, s, s.End + 1, v})
	}
	for _, s := range p.Confirm {
		v := -10.
		if s.ID == "d" {
			v = -20
		}
		r = append(r, KILQB05Attempt{KILQB05PlanDigest(p), p.ProgramSHA, p.ConfigSHA, "CONFIRM", kilQB05Hash(s.ID), "VALID", p.ConfirmContract, s, s.End + 1, v})
	}
	return p, r
}
func kilQB05Refresh(p KILQB05Plan, r []KILQB05Attempt) {
	ps := KILQB05PlanDigest(p)
	for i := range r {
		r[i].PlanSHA = ps
		if r[i].Role == "SEARCH" {
			r[i].Contract = p.SearchContract
		} else {
			r[i].Contract = p.ConfirmContract
		}
	}
}
func TestKILQB05LuckyWinnerCollapse(t *testing.T) {
	p, r := kilQB05Fixture()
	before := append([]KILQB05Attempt(nil), r...)
	q, e := KILQB05Audit(p, r, kilQB05selection(p, r))
	if e != nil || q.Status != "SYNTHETIC_COMPLETE_NO_PROMOTION" || q.SearchScore != 100 || q.Search.Mean != 50 || q.Confirmation.Mean != -15 || q.Confirmation.LowerTailMean != -20 || math.Abs(q.Confirmation.SampleStd-math.Sqrt(50)) > 1e-12 || !q.GapKnown || q.MatchedMeanGap != -65 || q.ActualVerified || !reflect.DeepEqual(before, r) {
		t.Fatal(q, e)
	}
	r[0], r[3] = r[3], r[0]
	z, e := KILQB05Audit(p, r, kilQB05selection(p, r))
	if e != nil || !reflect.DeepEqual(q, z) {
		t.Fatal(z, e)
	}
}
func TestKILQB05MissingFailedAndIncomparable(t *testing.T) {
	p, r := kilQB05Fixture()
	q, e := KILQB05Audit(p, r[:3], kilQB05selection(p, r))
	if e != nil || q.Status != "HOLD_INCOMPLETE_EVIDENCE" || q.GapKnown || q.Confirmation.MeanKnown || q.Confirmation.Missing != 1 {
		t.Fatal(q, e)
	}
	r[3].Status = "FAILED_INFRASTRUCTURE"
	r[3].Reward = 0
	q, e = KILQB05Audit(p, r, kilQB05selection(p, r))
	if e != nil || q.Confirmation.InfrastructureFailed != 1 || q.Confirmation.Valid != 1 || q.GapKnown {
		t.Fatal(q, e)
	}
	p, r = kilQB05Fixture()
	p.ConfirmContract.Estimand = "other"
	kilQB05Refresh(p, r)
	q, e = KILQB05Audit(p, r, kilQB05selection(p, r))
	if e != nil || q.Status != "HOLD_INCOMPARABLE_CONTRACT" || q.GapKnown || !q.SearchScoreKnown {
		t.Fatal(q, e)
	}
	p, r = kilQB05Fixture()
	p.ConfirmContract.Budget++
	kilQB05Refresh(p, r)
	q, e = KILQB05Audit(p, r, kilQB05selection(p, r))
	if e != nil || q.GapKnown {
		t.Fatal(q, e)
	}
}
func TestKILQB05RejectOverlapIdentityAndNonfinite(t *testing.T) {
	for _, mut := range []func(*KILQB05Plan, []KILQB05Attempt){func(p *KILQB05Plan, r []KILQB05Attempt) {
		p.Confirm[0].Seed = p.Search[0].Seed
		r[2].Slot = p.Confirm[0]
	}, func(p *KILQB05Plan, r []KILQB05Attempt) {
		p.Confirm[0].Dataset = p.Search[0].Dataset
		r[2].Slot = p.Confirm[0]
	}, func(p *KILQB05Plan, r []KILQB05Attempt) { p.Confirm[0].Start = 15; r[2].Slot = p.Confirm[0] }, func(p *KILQB05Plan, r []KILQB05Attempt) { r[2].Receipt = r[0].Receipt }, func(p *KILQB05Plan, r []KILQB05Attempt) { r[2].Reward = math.Inf(1) }, func(p *KILQB05Plan, r []KILQB05Attempt) { r[2].ProgramSHA = kilQB05Hash("other") }} {
		p, r := kilQB05Fixture()
		mut(&p, r)
		kilQB05Refresh(p, r)
		if q, e := KILQB05Audit(p, r, kilQB05selection(p, r)); e == nil {
			t.Fatal(q)
		}
	}
}

func TestKILQB05ReviewerSelectionChronology(t *testing.T) {
	p, r := kilQB05Fixture()
	r[0].AvailableAt = p.Confirm[0].Start + 1
	q, e := KILQB05Audit(p, r, kilQB05selection(p, r))
	if e == nil && q.Status == "SYNTHETIC_COMPLETE_NO_PROMOTION" {
		t.Fatal("confirmation before complete search receipt accepted", q)
	}
}

func kilQB05selection(p KILQB05Plan, r []KILQB05Attempt) KILQB05Selection {
	a := []KILQB05Attempt{}
	for _, v := range r {
		if v.Role == "SEARCH" && v.AvailableAt <= p.Cutoff {
			a = append(a, v)
		}
	}
	s := KILQB05Selection{PlanSHA: KILQB05PlanDigest(p), ProgramSHA: p.ProgramSHA, ConfigSHA: p.ConfigSHA, SelectionRule: p.SelectionRule, SearchLedgerSHA: kilQB05searchLedger(a), AvailableAt: 22}
	s.ReceiptSHA = KILQB05SelectionDigest(s)
	return s
}
func TestKILQB05SelectionReceiptBinding(t *testing.T) {
	p, r := kilQB05Fixture()
	q, e := KILQB05Audit(p, r)
	if e != nil || q.SelectionKnown || q.GapKnown || q.Confirmation.MeanKnown || q.SearchLedgerSHA == "" || q.Status != "HOLD_SELECTION_RECEIPT_MISSING" {
		t.Fatal(q, e)
	}
	s := kilQB05selection(p, r)
	s.AvailableAt = 21
	s.ReceiptSHA = KILQB05SelectionDigest(s)
	q, e = KILQB05Audit(p, r, s)
	if e != nil || !q.SelectionKnown || !q.GapKnown || q.SelectionAt != 21 {
		t.Fatal(q, e)
	}
	for _, mut := range []func(*KILQB05Selection){func(s *KILQB05Selection) { s.AvailableAt = 20 }, func(s *KILQB05Selection) { s.AvailableAt = 30 }, func(s *KILQB05Selection) { s.SearchLedgerSHA = kilQB05Hash("other ledger") }, func(s *KILQB05Selection) { s.ProgramSHA = kilQB05Hash("other selection") }, func(s *KILQB05Selection) { s.SelectionRule = "other rule" }} {
		x := s
		mut(&x)
		x.ReceiptSHA = KILQB05SelectionDigest(x)
		if q, e = KILQB05Audit(p, r, x); e == nil {
			t.Fatal("invalid selection accepted", q)
		}
	}
	r[0].Reward++
	if q, e = KILQB05Audit(p, r, s); e == nil {
		t.Fatal("changed search ledger accepted", q)
	}
	p, r = kilQB05Fixture()
	s = kilQB05selection(p, r)
	r = r[1:]
	q, e = KILQB05Audit(p, r, s)
	if e != nil || q.SelectionKnown || q.GapKnown || q.Confirmation.MeanKnown {
		t.Fatal(q, e)
	}
}
