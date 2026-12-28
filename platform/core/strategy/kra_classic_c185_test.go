package strategy

import (
	"reflect"
	"testing"
)

func c185Fixture() (C185Plan, []C185Mark) {
	id := C185Identity{"ds", "SYNTHETIC", "BTC", "sim", "ticks", "explicit-fill", "atoms"}
	p := C185Plan{Identity: id, FrozenAt: 2, Cutoff: 100, Quantity: 10, BreachTicks: 2, RecoveryTicks: 1}
	path := C185Path{ID: "p1", LevelID: "L1", Side: 1, Level: 100, LevelEventAt: 1, LevelAvailableAt: 2, EntryDeadlineAt: 8, Slots: []C185Slot{{3, "TICK"}, {4, "TICK"}, {5, "TICK"}, {6, "CLOSE"}, {7, "TICK"}, {8, "CLOSE"}, {9, "CLOSE"}}}
	p.Paths = []C185Path{path}
	var r []C185Mark
	for i, price := range []int64{105, 100, 96, 102, 104, 106, 109} {
		s := path.Slots[i]
		f := C185Fill{C185FillKnown, price, 1, 1}
		r = append(r, C185Mark{id, path.ID, path.LevelID, s, true, s.At, price, true, 1, f, f})
	}
	return p, r
}
func TestC185TouchRecoverySamePathReference(t *testing.T) {
	p, m := c185Fixture()
	before := append([]C185Mark(nil), m...)
	q, e := C185FalseBreakout(p, m)
	// Entry touch 96 at t5; confirmation 104 at t7; terminal 109 t9.
	// Direct 130 gross -40 fees/slip -40 funding=50; confirm 50-40-20=-10.
	if e != nil || !q.Complete || q.Matched != 1 || q.Results[0].SignalAt != 4 || q.Results[0].EntryAt != 5 || q.Results[0].Net != 50 || q.Results[1].SignalAt != 6 || q.Results[1].EntryAt != 7 || q.Results[1].Net != -10 || q.MatchedConfirmationMinusTouch != -60 || q.Results[0].ExitAt != 9 || !reflect.DeepEqual(before, m) {
		t.Fatal(q, e)
	}
	m[0], m[6] = m[6], m[0]
	again, e := C185FalseBreakout(p, m)
	if e != nil || !reflect.DeepEqual(q, again) {
		t.Fatal(q, again, e)
	}
	p, m = c185Fixture()
	p.Paths[0].Side = -1
	for i := range m {
		m[i].Price = 200 - m[i].Price
		m[i].Entry.Price = 200 - m[i].Entry.Price
		m[i].Exit.Price = 200 - m[i].Exit.Price
	}
	rev, e := C185FalseBreakout(p, m)
	if e != nil || !reflect.DeepEqual(q, rev) {
		t.Fatal(q, rev, e)
	}
}
func TestC185NoFillUnknownAndCausal(t *testing.T) {
	p, m := c185Fixture()
	m[4].Entry = C185Fill{Status: C185NoFill}
	m[5].Entry = C185Fill{Status: C185NoFill}
	q, e := C185FalseBreakout(p, m)
	if e != nil || q.Results[1].Status != C185NotEntered || !q.Results[1].TotalKnown || q.Results[1].NoFills != 2 || q.Results[1].Net != 0 {
		t.Fatal(q, e)
	}
	p, m = c185Fixture()
	m[2].Entry = C185Fill{Status: C185Unknown}
	q, e = C185FalseBreakout(p, m)
	if e != nil || q.Results[0].TotalKnown || !q.Results[1].TotalKnown || q.Complete {
		t.Fatal(q, e)
	}
	p, m = c185Fixture()
	m = append(m[:2], m[3:]...)
	q, e = C185FalseBreakout(p, m)
	if e != nil || q.Results[0].TotalKnown || q.Results[1].TotalKnown {
		t.Fatal(q, e)
	}
	p, m = c185Fixture()
	m[1].AvailableAt = m[2].Slot.At
	q, e = C185FalseBreakout(p, m)
	if e != nil || q.Results[0].TotalKnown || q.Results[1].TotalKnown {
		t.Fatal(q, e)
	}
	p, m = c185Fixture()
	m[6].Exit = C185Fill{Status: C185NoFill}
	q, e = C185FalseBreakout(p, m)
	if e != nil || q.Results[0].Status != C185Open || q.Results[1].TotalKnown || q.Complete {
		t.Fatal(q, e)
	}
	p, m = c185Fixture()
	for i := range m {
		m[i].Price = 105
	}
	q, e = C185FalseBreakout(p, m[:6])
	if e != nil || !q.Complete || q.Results[0].Status != C185Flat || q.Results[1].Status != C185Flat {
		t.Fatal(q, e)
	}
}
func TestC185Invalid(t *testing.T) {
	for name, f := range map[string]func(*C185Plan, []C185Mark){"future level": func(p *C185Plan, m []C185Mark) { p.Paths[0].LevelAvailableAt = 3 }, "wrong level": func(p *C185Plan, m []C185Mark) { m[0].LevelID = "other" }, "duplicate": func(p *C185Plan, m []C185Mark) { m[1] = m[0] }, "source": func(p *C185Plan, m []C185Mark) { m[0].Identity.PriceSource = "other" }, "invalid fee": func(p *C185Plan, m []C185Mark) { m[0].Entry.FeePerUnit = -1 }, "hidden fill": func(p *C185Plan, m []C185Mark) { m[0].Entry.Status = C185NoFill }, "late chronology": func(p *C185Plan, m []C185Mark) { m[0].AvailableAt = m[0].Slot.At - 1 }, "extreme": func(p *C185Plan, m []C185Mark) { m[0].Price = c185MaxValue + 1 }, "sealed": func(p *C185Plan, m []C185Mark) { p.Identity.Partition = "SEALED" }, "wrong deadline": func(p *C185Plan, m []C185Mark) { p.Paths[0].EntryDeadlineAt = 9 }, "hidden funding": func(p *C185Plan, m []C185Mark) { m[0].FundingKnown = false }} {
		t.Run(name, func(t *testing.T) {
			p, m := c185Fixture()
			f(&p, m)
			q, e := C185FalseBreakout(p, m)
			if e == nil || q.ExpectedPaths != 0 {
				t.Fatal(q, e)
			}
		})
	}
}

func TestC185ConfirmationNeedsObservedBreachAndClose(t *testing.T) {
	p, m := c185Fixture()
	m[2].Price = 99 // touch but no 2-tick adverse breach
	q, e := C185FalseBreakout(p, m)
	if e != nil || !q.Results[0].Entered || q.Results[1].Status != C185Flat || q.Results[1].SignalAt != 0 {
		t.Fatal(q, e)
	}
	p, m = c185Fixture()
	p.Paths[0].Slots[3].Kind = "TICK"
	m[3].Slot.Kind = "TICK"
	p.Paths[0].Slots[5].Kind = "TICK"
	m[5].Slot.Kind = "TICK"
	q, e = C185FalseBreakout(p, m)
	if e != nil || q.Results[1].SignalAt != 0 || q.Results[1].Status != C185Flat {
		t.Fatal(q, e)
	}
	p, m = c185Fixture()
	m[3].FundingKnown = false
	m[3].FundingPerUnit = 0
	q, e = C185FalseBreakout(p, m)
	if e != nil || q.Results[0].TotalKnown || !q.Results[1].TotalKnown {
		t.Fatal(q, e)
	}
}
