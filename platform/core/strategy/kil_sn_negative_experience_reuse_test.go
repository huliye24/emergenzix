package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func kILSN10TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func kILSN10Fixture() (KILSN10Plan, []KILSN10Record, []KILSN10Pin) {
	h := kILSN10TestSHA
	c := KILSN10Context{"SYNTHETIC_DEVELOPMENT", h("data"), h("split"), h("eval"), h("window")}
	p := KILSN10Plan{"SYNTHETIC_DEVELOPMENT", "seed", 100, 25, 3, []KILSN10Context{c}}
	var rows []KILSN10Record
	var pins []KILSN10Pin
	for i, v := range []struct{ cat, kind, origin string }{{"LOW_SCORE", "HYPOTHESIS_NEGATIVE", "GP"}, {"ILLEGAL_SEMANTICS", "DETERMINISTIC_INVALID", "MCTS"}, {"NUMERIC_ERROR", "INFRASTRUCTURE", "GP"}, {"SUCCESS", "SUCCESS", "GP"}, {"INSUFFICIENT_DATA", "UNKNOWN", "GP"}} {
		id := fmt.Sprint(i)
		r := KILSN10Record{h(id), h("expr" + id), h("prog" + id), h("run" + id), v.origin, KILSN10ContextSHA(c), v.cat, v.kind, h("evidence" + id), "", 80, 81, nil}
		r.ReceiptSHA = KILSN10ReceiptSHA(r)
		rows = append(rows, r)
		pins = append(pins, KILSN10Pin{r.ID, r.ReceiptSHA, h("checker"), 82})
	}
	return p, rows, pins
}
func TestKILSN10DistinctNegatives(t *testing.T) {
	p, r, pins := kILSN10Fixture()
	q, e := KILSN10Sample(p, r, pins)
	if e != nil || q.Eligible != 2 || q.Infrastructure != 1 || q.Unknown != 1 || q.Successful != 1 || len(q.SelectedIDs) != 2 || q.PPOPermitted || q.ActualVerified {
		t.Fatal(q, e)
	}
	for _, v := range q.Items {
		if v.StatisticalNegative != (v.Record.Category == "LOW_SCORE") || v.PPOPermitted {
			t.Fatal(v)
		}
	}
	r[0], r[4] = r[4], r[0]
	v, e := KILSN10Sample(p, r, pins)
	if e != nil || !reflect.DeepEqual(q, v) {
		t.Fatal(v, e)
	}
}
func TestKILSN10DuplicateContextAndStale(t *testing.T) {
	p, r, pins := kILSN10Fixture()
	a := r[0]
	a.ID = kILSN10TestSHA("dup")
	a.RunSHA = kILSN10TestSHA("newrun")
	a.ReceiptSHA = KILSN10ReceiptSHA(a)
	r = append(r, a)
	pins = append(pins, KILSN10Pin{a.ID, a.ReceiptSHA, kILSN10TestSHA("checker"), 82})
	q, e := KILSN10Sample(p, r, pins)
	if e != nil || q.Duplicates != 1 || q.Eligible != 2 {
		t.Fatal(q, e)
	}
	c := p.Contexts[0]
	c.WindowSHA = kILSN10TestSHA("different")
	p.Contexts = append(p.Contexts, c)
	r[5].ContextSHA = KILSN10ContextSHA(c)
	r[5].ReceiptSHA = KILSN10ReceiptSHA(r[5])
	pins[5].ReceiptSHA = r[5].ReceiptSHA
	q, e = KILSN10Sample(p, r, pins)
	if e != nil || q.Duplicates != 0 || q.Eligible != 3 {
		t.Fatal(q, e)
	}
	p.MaxAge = 1
	q, e = KILSN10Sample(p, r, pins)
	if e != nil || q.Eligible != 0 || q.Stale == 0 {
		t.Fatal(q, e)
	}
}
func TestKILSN10CycleAndAllSuccess(t *testing.T) {
	p, r, pins := kILSN10Fixture()
	r[0].Parents = []string{r[1].ID}
	r[1].Parents = []string{r[0].ID}
	for i := 0; i < 2; i++ {
		r[i].ReceiptSHA = KILSN10ReceiptSHA(r[i])
		pins[i].ReceiptSHA = r[i].ReceiptSHA
	}
	if q, e := KILSN10Sample(p, r, pins); e == nil || !reflect.DeepEqual(q, KILSN10Report{}) {
		t.Fatal(q, e)
	}
	p, r, pins = kILSN10Fixture()
	q, e := KILSN10Sample(p, r[3:4], pins[3:4])
	if e != nil || q.Status != "UNKNOWN_NO_ELIGIBLE" || len(q.SelectedIDs) != 0 {
		t.Fatal(q, e)
	}
}

func TestKILSN10ReviewerFuturePinAndEventAge(t *testing.T) {
	p, r, pins := kILSN10Fixture()
	base, e := KILSN10Sample(p, r, pins)
	if e != nil {
		t.Fatal(e)
	}
	future := KILSN10Pin{r[0].ID, "bad", "bad", p.Cutoff + 1}
	q, e := KILSN10Sample(p, r, append(append([]KILSN10Pin(nil), pins...), future))
	if e != nil || !reflect.DeepEqual(base, q) {
		t.Errorf("unseen future pin changes historical report: %+v %v", q, e)
	}
	r[0].OccurredAt = 1
	r[0].AvailableAt = 99
	r[0].ReceiptSHA = KILSN10ReceiptSHA(r[0])
	pins[0].ReceiptSHA = r[0].ReceiptSHA
	pins[0].CheckedAt = 100
	q, e = KILSN10Sample(p, r, pins)
	if e != nil || q.Stale != 1 || q.Eligible != 1 {
		t.Errorf("stale old event revived by fresh arrival: %+v %v", q, e)
	}
}
