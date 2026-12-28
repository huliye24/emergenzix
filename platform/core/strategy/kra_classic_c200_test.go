package strategy

import (
	"reflect"
	"testing"
)

func c200fixture() (C200Plan, []C200ExitReceipt, []C200SignalReceipt, []C200CostReceipt) {
	id := C200Identity{"SYNTHETIC_OFFLINE", "D", "V", "SYNTH", "exit", "signal", "cost", "QUOTE_TICKS", "UTC-ms", "SYNTHETIC_SAME_OPPORTUNITY_COST_V1"}
	p := C200Plan{id, 0, 100, []C200Slot{{"a", 10, 20}, {"b", 30, 40}, {"c", 50, 60}}}
	ex := []C200ExitReceipt{{id, "a", "ex1", "old", "orig-old", 10, 11}, {id, "b", "ex2", "new", "orig-new", 30, 31}, {id, "c", "ex3", "new", "orig-new", 50, 51}}
	si := []C200SignalReceipt{{id, "a", "sig1", "old", "orig-old", 5, 6}, {id, "b", "sig2", "new", "orig-new", 25, 26}, {id, "c", "sig3", "next", "orig-next", 55, 56}}
	co := []C200CostReceipt{{id, "a", "cost1", "CLOSED", 20, 21, 21, 3, 2, -1}, {id, "b", "cost2", "CLOSED", 40, 41, 41, 3, 2, 1}, {id, "c", "cost3", "CLOSED", 60, 61, 61, 3, 2, 0}}
	return p, ex, si, co
}
func TestC200StrictNewSignalAndCosts(t *testing.T) {
	p, a, b, c := c200fixture()
	q, e := C200Audit(p, a, b, c)
	if e != nil || q.Allowed != 1 || q.Blocked != 2 || !q.PairedComplete || q.BaselineCost != 15 || q.CandidateCost != 5 || q.AvoidedCost != 10 || q.TradingPermitted {
		t.Fatal(q, e)
	}
	// A truly new signal must be AFTER known exit, not merely after exit event.
	p, a, b, c = c200fixture()
	b[0].SignalID = "fresh"
	b[0].Origin = "fresh-origin"
	b[0].At = 11
	b[0].AvailableAt = 12
	q, e = C200Audit(p, a, b, c)
	if e != nil || q.Rows[0].Gate != "BLOCKED_NO_INDEPENDENT_POST_EXIT_SIGNAL" {
		t.Fatal(q, e)
	}
	b[0].At = 12
	q, e = C200Audit(p, a, b, c)
	if e != nil || q.Rows[0].Gate != "ALLOWED_SYNTHETIC_NEW_SIGNAL" || q.Allowed != 2 {
		t.Fatal(q, e)
	}
}
func TestC200UnknownLateAndCostSemantics(t *testing.T) {
	p, a, b, c := c200fixture()
	r, e := C200Audit(p, a, b[:2], c)
	if e != nil || r.Unknown != 1 || r.PairedComplete || r.CostKnown != 3 {
		t.Fatal(r, e)
	}
	b[2].AvailableAt = 61
	b[2].Identity.SignalSource = "wrong"
	q, e := C200Audit(p, a, b, c)
	if e != nil || !reflect.DeepEqual(q, r) {
		t.Fatal(q, e)
	}
	p, a, b, c = c200fixture()
	c[0].Status = "NO_FILL"
	c[0].FeeTicks = 0
	c[0].SlippageTicks = 0
	c[0].FundingTicks = 0
	r, e = C200Audit(p, a, b, c)
	if e != nil || r.NoFill != 1 || r.BaselineCost != 11 || r.AvoidedCost != 6 {
		t.Fatal(r, e)
	}
	c[1].Status = "FAILED"
	c[1].FeeTicks = 0
	c[1].SlippageTicks = 0
	c[1].FundingTicks = 0
	r, e = C200Audit(p, a, b, c)
	if e != nil || r.PairedComplete || r.Failed != 1 || r.CostKnown != 2 {
		t.Fatal(r, e)
	}
}
func TestC200IdentityConflictAndImmutability(t *testing.T) {
	p, a, b, c := c200fixture()
	r, e := C200Audit(p, a, b, c)
	if e != nil {
		t.Fatal(e)
	}
	r.Plan.Slots[0].ID = "mutated"
	if p.Slots[0].ID != "a" {
		t.Fatal("plan alias")
	}
	for _, mut := range []func(*C200Plan, []C200ExitReceipt, []C200SignalReceipt, []C200CostReceipt){func(p *C200Plan, a []C200ExitReceipt, b []C200SignalReceipt, c []C200CostReceipt) {
		b[2].Origin = b[1].Origin
	}, func(p *C200Plan, a []C200ExitReceipt, b []C200SignalReceipt, c []C200CostReceipt) {
		b[0].ReceiptID = a[0].ReceiptID
	}, func(p *C200Plan, a []C200ExitReceipt, b []C200SignalReceipt, c []C200CostReceipt) { c[0].FeeTicks = -1 }, func(p *C200Plan, a []C200ExitReceipt, b []C200SignalReceipt, c []C200CostReceipt) {
		p.Slots[1].ExitAt = 19
	}, func(p *C200Plan, a []C200ExitReceipt, b []C200SignalReceipt, c []C200CostReceipt) {
		a[0].AvailableAt = 9
	}} {
		p, a, b, c = c200fixture()
		mut(&p, a, b, c)
		if q, e := C200Audit(p, a, b, c); e == nil {
			t.Fatal(q)
		}
	}
}

func TestC200CloseMustFollowAttempt(t *testing.T) {
	p, a, b, c := c200fixture()
	c[0].AvailableAt = p.Slots[0].AttemptAt
	if q, e := C200Audit(p, a, b, c); e == nil && q.Rows[0].CostKnown {
		t.Fatal("closure known at attempt", q)
	}
}

func TestC200OutcomeClockAndReceiptBinding(t *testing.T) {
	p, a, b, c := c200fixture()
	q, e := C200Audit(p, a, b, c)
	if e != nil || q.Rows[0].OutcomeAt != 21 || q.Rows[0].OutcomeAvailableAt != 21 {
		t.Fatal(q, e)
	}
	for _, mut := range []func(*C200CostReceipt){
		func(v *C200CostReceipt) { v.OutcomeAt = 20 },
		func(v *C200CostReceipt) { v.AttemptAt = 19 },
		func(v *C200CostReceipt) { v.OutcomeAt = 22 },
		func(v *C200CostReceipt) { v.Identity.Dataset = "foreign" },
	} {
		p, a, b, c = c200fixture()
		mut(&c[0])
		if q, e = C200Audit(p, a, b, c); e == nil {
			t.Fatal(q)
		}
	}
	p, a, b, c = c200fixture()
	c[0].OutcomeAt = 101
	c[0].AvailableAt = 102
	c[0].Identity.CostSource = "late malformed"
	q, e = C200Audit(p, a, b, c)
	want, e2 := C200Audit(p, a, b, c[1:])
	if e != nil || e2 != nil || !reflect.DeepEqual(q, want) || q.Rows[0].CostKnown || q.PairedComplete {
		t.Fatal(q, e, e2)
	}
}
