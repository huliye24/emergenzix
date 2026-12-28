package strategy

import (
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
)

func c178TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func c178Fixture() (C178Plan, []C178Reference, []C178Stress) {
	h := c178TestSHA
	p := C178Plan{"SYNTHETIC_INTRADAY_STRESS_ONLY", h("data"), h("version"), h("instrument"), h("venue"), h("world"), h("cost"), "QUOTE_ATOM_PER_BASE_LOT", "BASE_LOT", "QUOTE_ATOM", 10, 100, []C178Slot{{h("slot"), h("signal"), "LONG", 20, 40, 10}}}
	v := p.Slots[0]
	r := C178Reference{h("ref"), C178PlanSHA(p), v.ID, v.SignalSHA, p.WorldSHA, "", 20, 40, 20, 41, 10, 12}
	r.ReceiptSHA = C178ReferenceSHA(r)
	x := C178Stress{h("stress"), C178PlanSHA(p), v.ID, r.ReceiptSHA, p.CostSHA, "SYNTHETIC_CLOSED", "", 21, 22, 5, 9, 4, 25, 26, 40, 41, 42, 11, 12, 2, -1, 1, 0, 24, 25}
	x.ReceiptSHA = C178StressSHA(x)
	return p, []C178Reference{r}, []C178Stress{x}
}
func TestC178QueuePartialDelayCosts(t *testing.T) {
	p, r, x := c178Fixture()
	g, e := C178Audit(p, r, x)
	if e != nil || g.PartialFills != 1 || g.Rows[0].FilledLots != 4 || g.Rows[0].DelayMillis != 5 || g.MatchedReferenceNet != 20 || g.MatchedStressNet != 2 || g.MatchedDelta != -18 || g.ActualVerified || g.TradingPermitted {
		t.Fatal(g, e)
	}
	p.Slots[0].Side = "SHORT"
	r[0].PlanSHA = C178PlanSHA(p)
	r[0].ReceiptSHA = C178ReferenceSHA(r[0])
	x[0].PlanSHA = r[0].PlanSHA
	x[0].ReferenceSHA = r[0].ReceiptSHA
	x[0].ReceiptSHA = C178StressSHA(x[0])
	g, e = C178Audit(p, r, x)
	if e != nil || g.MatchedReferenceNet != -20 || g.MatchedStressNet != -6 || g.Stress.FullLeftTail != -6 || g.Stress.FullDrawdown != 6 {
		t.Fatal(g, e)
	}
}
func TestC178QueueRefusalAndNoFill(t *testing.T) {
	p, r, x := c178Fixture()
	x[0].FilledLots = 5
	x[0].ReceiptSHA = C178StressSHA(x[0])
	if g, e := C178Audit(p, r, x); e == nil || !reflect.DeepEqual(g, C178Report{}) {
		t.Fatal(g, e)
	}
	p, r, x = c178Fixture()
	a := &x[0]
	a.Status = "NO_FILL"
	a.FilledLots = 0
	a.EntryAt = 0
	a.EntryAvailableAt = 0
	a.ExitAt = 0
	a.ExitAvailableAt = 0
	a.EntryTicks = 0
	a.ExitTicks = 0
	a.FeeAtoms = 0
	a.FundingDebitAtoms = 0
	a.IncrementalSlipAtoms = 0
	a.ReceiptSHA = C178StressSHA(*a)
	g, e := C178Audit(p, r, x)
	if e != nil || g.NoFills != 1 || g.MatchedStressNet != 0 || g.MatchedDelta != -20 {
		t.Fatal(g, e)
	}
}
func TestC178PITAndStale(t *testing.T) {
	p, r, x := c178Fixture()
	g, e := C178Audit(p, r, nil)
	if e != nil || g.Unknown != 1 || g.Stress.Complete {
		t.Fatal(g, e)
	}
	x[0].FinalAvailableAt = 101
	x[0].ReceiptSHA = "bad"
	q, e := C178Audit(p, r, x)
	if e != nil || !reflect.DeepEqual(g, q) {
		t.Fatal(g, q, e)
	}
	p, r, x = c178Fixture()
	r[0].EntryTicks++
	r[0].ReceiptSHA = C178ReferenceSHA(r[0])
	if q, e := C178Audit(p, r, x); e == nil || !reflect.DeepEqual(q, C178Report{}) {
		t.Fatal(q, e)
	}
}

func TestC178ReviewerQueueLateAndReportCutoff(t *testing.T) {
	p, r, x := c178Fixture()
	g, e := C178Audit(p, r, x)
	if e != nil {
		t.Fatal(e)
	}
	p.Cutoff++
	q, e := C178Audit(p, r, x)
	if e != nil || q.PlanSHA != g.PlanSHA {
		t.Fatal(q, e)
	}
	a, b := reflect.ValueOf(g).FieldByName("Cutoff"), reflect.ValueOf(q).FieldByName("Cutoff")
	if !a.IsValid() || !b.IsValid() || a.Int() != p.Cutoff-1 || b.Int() != p.Cutoff || reflect.DeepEqual(g, q) {
		t.Errorf("as-of report cutoff missing")
	}
	p, r, x = c178Fixture()
	x[0].QueueAvailableAt = x[0].EntryAvailableAt
	x[0].ReceiptSHA = C178StressSHA(x[0])
	if q, e := C178Audit(p, r, x); e == nil || !reflect.DeepEqual(q, C178Report{}) {
		t.Errorf("queue receipt unavailable at entry admitted %+v %v", q, e)
	}
}

func TestC178ReviewerConsumptionThroughEntry(t *testing.T) {
	p, r, x := c178Fixture()
	g, e := C178Audit(p, r, x)
	if e != nil || !g.Rows[0].RetrospectiveCapChecked || g.Rows[0].QueueAvailableAt != 22 || g.Rows[0].ConsumptionThroughAt != 24 || g.Rows[0].ConsumptionAvailableAt != 25 {
		t.Fatal(g, e)
	}
	for _, times := range [][2]int64{{26, 26}, {24, 26}, {20, 24}, {24, 23}} {
		p, r, x = c178Fixture()
		x[0].ConsumptionThroughAt = times[0]
		x[0].ConsumptionAvailableAt = times[1]
		x[0].ReceiptSHA = C178StressSHA(x[0])
		if q, e := C178Audit(p, r, x); e == nil || !reflect.DeepEqual(q, C178Report{}) {
			t.Errorf("late or impossible cap accepted %v %+v %v", times, q, e)
		}
	}
}
