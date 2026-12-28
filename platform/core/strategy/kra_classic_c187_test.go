package strategy

import (
	"reflect"
	"testing"
)

func c187Fixture() (C187Plan, []C187Row) {
	id := C187Identity{"ds", "SYNTHETIC", "BTC", "sim", "source", "ticks", "atoms", "boolean-v1", "synthetic-fixed-risk"}
	p := C187Plan{Identity: id, FrozenAt: 1, Cutoff: 100, RiskUnits: 100}
	var rows []C187Row
	for i, mask := range []int{7, 6, 5, 3, 7, 0} {
		slot := C187Slot{int64(2 + 2*i), int64(3 + 2*i)}
		p.Slots = append(p.Slots, slot)
		c := func(bit int) C187Condition {
			return C187Condition{true, mask&bit != 0, slot.DecisionAt, slot.DecisionAt}
		}
		o := C187Outcome{Status: C187Filled, AvailableAt: slot.CloseAt, Gross: 10, Fee: 1, Slippage: 2, FundingCost: 1}
		if i == 1 {
			o.Gross = -4
		}
		if i == 2 {
			o.Gross = 20
		}
		if i == 3 {
			o.Gross = 2
		}
		if i == 4 {
			o = C187Outcome{Status: C187NoFill, AvailableAt: slot.CloseAt}
		}
		rows = append(rows, C187Row{id, slot, p.RiskUnits, c(1), c(2), c(4), o})
	}
	return p, rows
}
func TestC187AblationExactReference(t *testing.T) {
	p, r := c187Fixture()
	old := append([]C187Row(nil), r...)
	q, e := C187Ablation(p, r)
	if e != nil || q.Expected != 6 || q.Missing != 0 {
		t.Fatal(q, e)
	}
	want := []int64{6, -2, 22, 4}
	for i, a := range q.Arms {
		if !a.FullWindowKnown || a.FullNet != want[i] || a.Known != 6 || a.NoFill != 1 {
			t.Fatal(i, a)
		}
	}
	if q.Arms[1].MaxDrawdown != 8 || q.Arms[1].WorstNet != -8 || q.Arms[3].WorstNet != -2 || q.Pairs[0].MatchedDelta != -8 || q.Pairs[1].MatchedDelta != 16 || q.Pairs[2].MatchedDelta != -2 {
		t.Fatal(q)
	}
	r[0], r[2] = r[2], r[0]
	again, e := C187Ablation(p, r)
	if e != nil || !reflect.DeepEqual(q, again) || !reflect.DeepEqual(r[1], old[1]) {
		t.Fatal(q, again, e)
	}
}
func TestC187UnknownAndKnownFalse(t *testing.T) {
	p, r := c187Fixture()
	r[0].Direction = C187Condition{}
	r[1].Outcome = C187Outcome{Status: C187Unknown}
	r = append(r[:2], r[3:]...)
	q, e := C187Ablation(p, r)
	if e != nil || q.Missing != 1 || q.Arms[0].Unknown != 2 || q.Arms[1].Unknown != 2 || q.Arms[0].FullWindowKnown || q.Pairs[0].Complete || q.Arms[0].FullNet != 0 {
		t.Fatal(q, e)
	}
	// Known false can establish no exposure despite another unknown condition.
	p, r = c187Fixture()
	r[0].Direction = C187Condition{}
	r[0].Level.Pass = false
	r[0].Outcome = C187Outcome{Status: C187Unknown}
	q, e = C187Ablation(p, r)
	if e != nil || !q.Arms[0].FullWindowKnown || q.Arms[2].FullWindowKnown {
		t.Fatal(q, e)
	}
}
func TestC187Invalid(t *testing.T) {
	for name, mut := range map[string]func(*C187Plan, []C187Row){"mixed identity": func(p *C187Plan, r []C187Row) { r[0].Identity.Venue = "other" }, "mixed risk": func(p *C187Plan, r []C187Row) { r[0].RiskUnits++ }, "reverse condition": func(p *C187Plan, r []C187Row) { r[0].Direction.ObservedAt++ }, "late condition": func(p *C187Plan, r []C187Row) { r[0].Direction.AvailableAt++ }, "late outcome": func(p *C187Plan, r []C187Row) { r[0].Outcome.AvailableAt = p.Cutoff + 1 }, "early outcome": func(p *C187Plan, r []C187Row) { r[0].Outcome.AvailableAt = r[0].Slot.DecisionAt }, "hidden money": func(p *C187Plan, r []C187Row) { r[0].Outcome.Status = C187Unknown }, "negative fee": func(p *C187Plan, r []C187Row) { r[0].Outcome.Fee = -1 }, "overlap": func(p *C187Plan, r []C187Row) { p.Slots[1].DecisionAt = p.Slots[0].DecisionAt }, "duplicate": func(p *C187Plan, r []C187Row) { r[1] = r[0] }, "sealed": func(p *C187Plan, r []C187Row) { p.Identity.Partition = "SEALED" }, "extreme": func(p *C187Plan, r []C187Row) { r[0].Outcome.Gross = c187MaxMoney + 1 }} {
		t.Run(name, func(t *testing.T) {
			p, r := c187Fixture()
			mut(&p, r)
			q, e := C187Ablation(p, r)
			if e == nil || q.Expected != 0 {
				t.Fatal(q, e)
			}
		})
	}
}
