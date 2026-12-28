package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
)

func KILQB07Hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func KILQB07Fixture(id, market string, score int64) KILQB07Receipt {
	h := KILQB07Hash
	c := KILQB07Config{500000, 2, 4, 10000, "TOP_K_BLEND", "STABLE_ID"}
	b := c
	b.BetaPPM = 1000000
	x := KILQB07Receipt{RunID: h(id), CheckerID: h("checker"), SourceEvidence: h(id + "evidence"), Context: KILQB07Context{"SYNTHETIC_DEVELOPMENT", market, h("env"), h("data"), h("eval"), h("reward"), h("pool"), h("model"), h("seeds"), "SCORE_ATOMS"}, Candidate: KILQB07Arm{h(id + "A"), c, 4, 4, 0, 0, score}, Baseline: KILQB07Arm{h(id + "B"), b, 4, 4, 0, 0, 20}, FrozenAt: 10, FinishedAt: 20, AvailableAt: 21, Cutoff: 23}
	x.ReceiptSHA = KILQB07ReceiptSHA(x)
	return x
}
func KILQB07Pins(v ...KILQB07Receipt) []KILQB07Pin {
	var p []KILQB07Pin
	for _, x := range v {
		p = append(p, KILQB07Pin{x.RunID, x.ReceiptSHA, x.CheckerID, x.AvailableAt + 1})
	}
	return p
}
func TestKILQB07ContextNegativeAndObsolete(t *testing.T) {
	a := KILQB07Fixture("a", "BTC", 12)
	b := KILQB07Fixture("b", "ETH", 40)
	c := KILQB07Fixture("c", "BTC", 22)
	c.FrozenAt = 24
	c.FinishedAt = 25
	c.AvailableAt = 26
	c.Cutoff = 28
	c.Supersedes = a.RunID
	c.ReceiptSHA = KILQB07ReceiptSHA(c)
	pins := KILQB07Pins(a, b, c)
	l, e := NewKILQB07Ledger(30, pins)
	if e != nil {
		t.Fatal(e)
	}
	pins[0].ReceiptSHA = "mutated"
	r, e := l.Add(a)
	if e != nil || r.Status != "NO_IMPROVEMENT" || !r.DifferenceKnown || r.DifferenceNumerator != -8 || r.DifferenceDenominator != 4 || r.ActualVerified {
		t.Fatal(r, e)
	}
	if _, e = l.Add(a); e == nil {
		t.Fatal("duplicate")
	}
	if _, e = l.Add(b); e != nil {
		t.Fatal(e)
	}
	if _, e = l.Add(c); e != nil {
		t.Fatal(e)
	}
	q, e := l.Lookup(a.Candidate.Config, a.Baseline.Config, a.Context)
	if e != nil || len(q.Compatible) != 2 || len(q.Incompatible) != 1 || q.Incompatible[0].Reusable || l.Count() != 3 {
		t.Fatal(q, e)
	}
	for _, m := range q.Compatible {
		if m.Record.Receipt.RunID == a.RunID && (!m.Obsolete || m.Reusable || m.Record.Status != "NO_IMPROVEMENT") {
			t.Fatal(m)
		}
	}
	old := q
	q.Compatible = append([]KILQB07Match(nil), q.Compatible...)
	q.Compatible[0].Record.Status = "mutated"
	again, e := l.Lookup(a.Candidate.Config, a.Baseline.Config, a.Context)
	if e != nil || !reflect.DeepEqual(old, again) {
		t.Fatal(again, e)
	}
}
func TestKILQB07UnknownCounts(t *testing.T) {
	a := KILQB07Fixture("partial", "BTC", 12)
	a.Candidate.Attempted = 3
	a.Candidate.Succeeded = 2
	a.Candidate.Failed = 1
	a.Candidate.Missing = 1
	a.ReceiptSHA = KILQB07ReceiptSHA(a)
	l, e := NewKILQB07Ledger(30, KILQB07Pins(a))
	if e != nil {
		t.Fatal(e)
	}
	r, e := l.Add(a)
	if e != nil || r.DifferenceKnown || r.Status != "UNKNOWN_INCOMPLETE_PAIR" || r.Receipt.Candidate.Failed != 1 || r.Receipt.Candidate.Missing != 1 {
		t.Fatal(r, e)
	}
	q, e := l.Lookup(a.Candidate.Config, a.Baseline.Config, a.Context)
	if e != nil || q.Compatible[0].Reusable {
		t.Fatal(q, e)
	}
}
func TestKILQB07MalformedStaleAndBounded(t *testing.T) {
	a := KILQB07Fixture("a", "BTC", 10)
	l, e := NewKILQB07Ledger(30, KILQB07Pins(a))
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range []func(*KILQB07Receipt){
		func(r *KILQB07Receipt) { r.Candidate.ScoreAtoms++ }, func(r *KILQB07Receipt) { r.Candidate.Attempted = 5 }, func(r *KILQB07Receipt) { r.Context.Scope = "SEALED" }, func(r *KILQB07Receipt) { r.Baseline.Config.Budget++ }, func(r *KILQB07Receipt) { r.SourceEvidence = "" }, func(r *KILQB07Receipt) { r.AvailableAt = 31 }, func(r *KILQB07Receipt) { r.CheckerID = KILQB07Hash("other") },
	} {
		r := a
		f(&r)
		r.ReceiptSHA = KILQB07ReceiptSHA(r)
		if q, e := l.Add(r); e == nil || q.Status != "" || l.Count() != 0 {
			t.Fatal(q, e)
		}
	}
	if _, e := NewKILQB07Ledger(30, make([]KILQB07Pin, KILQB07MaxRecords+1)); e == nil {
		t.Fatal("cap")
	}
	p := KILQB07Pins(a)
	p[0].CheckedAt = 20
	l, e = NewKILQB07Ledger(30, p)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = l.Add(a); e == nil {
		t.Fatal("stale check")
	}
}

func TestKILQB07GlobalEvidenceOwnership(t *testing.T) {
	a := KILQB07Fixture("a", "BTC", 12)
	for _, mut := range []func(*KILQB07Receipt){
		func(r *KILQB07Receipt) { r.Candidate.ID = a.Candidate.ID; r.Candidate.ScoreAtoms = 99 },
		func(r *KILQB07Receipt) { r.Baseline.ID = a.Candidate.ID },
		func(r *KILQB07Receipt) { r.SourceEvidence = a.SourceEvidence },
		func(r *KILQB07Receipt) { r.Candidate.ID = a.SourceEvidence },
	} {
		b := KILQB07Fixture("b", "BTC", 20)
		mut(&b)
		b.ReceiptSHA = KILQB07ReceiptSHA(b)
		l, e := NewKILQB07Ledger(30, KILQB07Pins(a, b))
		if e != nil {
			t.Fatal(e)
		}
		first, e := l.Add(a)
		if e != nil {
			t.Fatal(e)
		}
		if q, e := l.Add(b); e == nil || q.Status != "" || l.Count() != 1 {
			t.Errorf("duplicate member evidence accepted")
		}
		q, e := l.Lookup(a.Candidate.Config, a.Baseline.Config, a.Context)
		if e != nil || len(q.Compatible) != 1 || q.Compatible[0].Record != first {
			t.Errorf("first evidence changed")
		}
	}
}
