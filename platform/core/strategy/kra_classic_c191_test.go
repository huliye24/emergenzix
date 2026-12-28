package strategy

import (
	"reflect"
	"testing"
)

func c191Fixture() (C191Config, C191Trade) {
	id := C191Identity{"BTCUSD", "FIXTURE", "MARK_SOURCE", "ENTRY_SOURCE", "frozen", "ATOMS_PER_BASE_UNIT", "ATOM"}
	c := C191Config{"frozen", "SYNTHETIC", "ATOM", 100, id}
	p := C191Position{Active: true, Side: 1, Quantity: 1, Margin: 20, Maintenance: 0}
	a := C191Trade{ID: "a", Identity: id, FrozenAt: 0, EntryAt: 1, EntryPrice: 100, Marks: []C191Mark{{2, 2, 95, true, C191Identity{}}, {3, 3, 95, true, C191Identity{}}, {4, 4, 95, true, C191Identity{}}, {5, 5, 95, true, C191Identity{}}}, Stress: p, Reference: p}
	c191FreezeFixture(&a)
	return c, a
}
func TestC191ArchiveRepeatedLossGainAndSide(t *testing.T) {
	c, a := c191Fixture()
	r, e := C191OfflineRisk(c, []C191Trade{a})
	if e != nil || r.Rows[0].Stress != (C191Outcome{Known: true, Inspected: 4, Net: -5, WorstMarkNet: -5, ExitEventAt: 5, ExitKnownAt: 5}) {
		t.Fatal(r, e)
	}
	a.Marks = []C191Mark{{2, 2, 120, true, C191Identity{}}}
	c191FreezeFixture(&a)
	r, e = C191OfflineRisk(c, []C191Trade{a})
	if e != nil || r.Rows[0].Stress.Liquidated || r.Rows[0].Stress.Net != 20 {
		t.Fatal("gain liquidates", r, e)
	}
	a.Stress.Side = -1
	r, e = C191OfflineRisk(c, []C191Trade{a})
	if e != nil || !r.Rows[0].Stress.Liquidated || r.Rows[0].Stress.Net != -20 {
		t.Fatal(r, e)
	}
	a.Stress.Quantity = -1
	if _, e = C191OfflineRisk(c, []C191Trade{a}); e == nil {
		t.Fatal("negative quantity accepted")
	}
}
func TestC191EqualityCostMissingAndStreak(t *testing.T) {
	c, a := c191Fixture()
	a.Marks = []C191Mark{{2, 2, 90, true, C191Identity{}}, {3, 3, 81, true, C191Identity{}}, {4, 4, 120, true, C191Identity{}}}
	c191FreezeFixture(&a)
	a.Stress.Fee = 1
	a.Reference.Quantity = 1
	a.Reference.Margin = 50
	b := a
	b.ID = "b"
	b.EntryAt = 5
	b.Marks = []C191Mark{{6, 6, 95, true, C191Identity{}}}
	c191FreezeFixture(&b)
	z := a
	z.ID = "z"
	z.EntryAt = 7
	z.Marks = []C191Mark{{8, 0, 0, false, C191Identity{}}, {9, 9, 95, true, C191Identity{}}}
	c191FreezeFixture(&z)
	k := b
	k.ID = "d"
	k.EntryAt = 10
	k.Marks = []C191Mark{{11, 11, 94, true, C191Identity{}}}
	c191FreezeFixture(&k)
	rows := []C191Trade{a, b, z, k}
	old := append([]C191Trade(nil), rows...)
	for i := range old {
		old[i].Marks = append([]C191Mark(nil), old[i].Marks...)
		old[i].ExpectedMarkTimes = append([]int64(nil), old[i].ExpectedMarkTimes...)
	}
	r, e := C191OfflineRisk(c, rows)
	if e != nil || r.Rows[0].Stress != (C191Outcome{Known: true, Liquidated: true, Inspected: 2, Net: -20, Cost: 1, WorstMarkNet: -20, ExitEventAt: 3, ExitKnownAt: 3}) || r.Rows[0].Reference.Net != 20 || r.Rows[2].Stress.Known || r.Stress.Unknown != 1 || r.Stress.Valid != 3 || r.Stress.MaxConsecutiveLosses != 2 || r.Stress.Net != -33 || r.Stress.LeftTail != -20 || r.Stress.MaxDrawdown != 33 || r.PairedValid != 3 || r.PairedNetDifference != -42 || r.Stress.TotalCost != 3 || r.Stress.WorstMarkNet != -20 || !reflect.DeepEqual(old, rows) {
		t.Fatal(r, e)
	}
}
func TestC191IndependentHandReferenceAndBounds(t *testing.T) {
	c, a := c191Fixture()
	a.Stress.Margin = 500
	a.Stress.Quantity = 3
	a.Stress.Side = -1
	a.Stress.Funding = 2
	a.Stress.Slippage = 1
	a.Marks = []C191Mark{{2, 2, 101, true, C191Identity{}}, {3, 3, 90, true, C191Identity{}}, {4, 4, 80, true, C191Identity{}}}
	c191FreezeFixture(&a)
	r, e := C191OfflineRisk(c, []C191Trade{a})
	if e != nil || r.Rows[0].Stress.Net != 57 || r.Rows[0].Stress.Inspected != 3 {
		t.Fatal(r, e)
	}
	for name, mut := range map[string]func(*C191Config, *C191Trade){

		"preclose":       func(c *C191Config, a *C191Trade) { a.Marks[0].AvailableAt = 1 },
		"reversed":       func(c *C191Config, a *C191Trade) { a.Marks[1].At = 1 },
		"hidden missing": func(c *C191Config, a *C191Trade) { a.Marks[0].Known = false },
		"price":          func(c *C191Config, a *C191Trade) { a.Marks[0].Price = c191MaxPrice + 1 },
		"bad margin":     func(c *C191Config, a *C191Trade) { a.Stress.Maintenance = a.Stress.Margin },
		"cost":           func(c *C191Config, a *C191Trade) { a.Stress.Fee = -1 },
		"side":           func(c *C191Config, a *C191Trade) { a.Stress.Side = 0 },
		"unit":           func(c *C191Config, a *C191Trade) { c.Unit = " " },
		"sealed":         func(c *C191Config, a *C191Trade) { c.Partition = "SEALED_TEST" }} {
		t.Run(name, func(t *testing.T) {
			c, a := c191Fixture()
			mut(&c, &a)
			r, e := C191OfflineRisk(c, []C191Trade{a})
			if e == nil || len(r.Rows) > 0 {
				t.Fatal(r, e)
			}
		})
	}
	if _, e = C191OfflineRisk(c, make([]C191Trade, c191MaxTrades+1)); e == nil {
		t.Fatal("trade budget")
	}
}

// c191FreezeFixture fixes the full planned event schedule before deleting or
// changing observations. Reflection lets the same red test compile against
// the old candidate that did not expose a planned exit or schedule.
func c191FreezeFixture(a *C191Trade) {
	a.Entry = C191EntryReceipt{Identity: a.Identity, TradeID: a.ID, ReceiptID: "entry-" + a.ID, Status: "SYNTHETIC_MARK", At: a.EntryAt, AvailableAt: a.EntryAt, Price: a.EntryPrice}
	for i := range a.Marks {
		a.Marks[i].Identity = a.Identity
	}
	v := reflect.ValueOf(a).Elem()
	times := make([]int64, len(a.Marks))
	for i, m := range a.Marks {
		times[i] = m.At
	}
	if f := v.FieldByName("ExpectedMarkTimes"); f.IsValid() {
		f.Set(reflect.ValueOf(times))
	}
	if f := v.FieldByName("ExitAt"); f.IsValid() {
		f.SetInt(times[len(times)-1])
	}
}
func TestC191FrozenScheduleAndConfirmationTime(t *testing.T) {
	c, a := c191Fixture()
	// A removed intrapath loss may conceal liquidation; retaining only the
	// surviving marks must not turn this into an observed exit.
	a.Marks[1].Price = 70
	c191FreezeFixture(&a)
	a.Marks = append(append([]C191Mark(nil), a.Marks[:1]...), a.Marks[2:]...)
	r, e := C191OfflineRisk(c, []C191Trade{a})
	if e != nil || r.Rows[0].Stress.Known || r.Stress.Unknown != 1 {
		t.Errorf("missing intermediate promoted to exit: %+v %v", r, e)
	}
	c, a = c191Fixture()
	c191FreezeFixture(&a)
	a.Marks = a.Marks[:len(a.Marks)-1]
	r, e = C191OfflineRisk(c, []C191Trade{a})
	if e != nil || r.Rows[0].Stress.Known || r.Stress.Unknown != 1 {
		t.Errorf("missing planned tail promoted to exit: %+v %v", r, e)
	}
	// Retrospective liquidation at event 3 is not confirmed until prior
	// event 2 is available at 50, even when mark 3 arrived on time.
	c, a = c191Fixture()
	c191FreezeFixture(&a)
	a.Marks[0].AvailableAt = 50
	a.Marks[1].Price = 80
	a.Marks = a.Marks[:2] // omission after confirmed liquidation is irrelevant
	r, e = C191OfflineRisk(c, []C191Trade{a})
	if e != nil || !r.Rows[0].Stress.Liquidated {
		t.Fatalf("known terminal failed: %+v %v", r, e)
	}
	v := reflect.ValueOf(r.Rows[0].Stress)
	event, known := v.FieldByName("ExitEventAt"), v.FieldByName("ExitKnownAt")
	if !event.IsValid() || !known.IsValid() || event.Int() != 3 || known.Int() != 50 {
		t.Errorf("confirmation availability missing or wrong: %+v", r.Rows[0].Stress)
	}
	// A scheduled ordinary exit also has a retrospective event and late
	// causal confirmation based on the whole observed prefix.
	c, a = c191Fixture()
	c191FreezeFixture(&a)
	a.Marks[0].AvailableAt = 40
	a.Marks[3].AvailableAt = 30
	r, e = C191OfflineRisk(c, []C191Trade{a})
	if e != nil || !r.Rows[0].Stress.Known || r.Rows[0].Stress.Liquidated {
		t.Fatal(r, e)
	}
	v = reflect.ValueOf(r.Rows[0].Stress)
	event, known = v.FieldByName("ExitEventAt"), v.FieldByName("ExitKnownAt")
	if !event.IsValid() || !known.IsValid() || event.Int() != 5 || known.Int() != 40 {
		t.Errorf("exit confirmation time wrong: %+v", r.Rows[0].Stress)
	}
}

func TestC191ScheduleValidation(t *testing.T) {
	for name, mut := range map[string]func(*C191Trade){
		"empty":             func(a *C191Trade) { a.ExpectedMarkTimes = nil },
		"duplicate":         func(a *C191Trade) { a.ExpectedMarkTimes[1] = a.ExpectedMarkTimes[0] },
		"exit mismatch":     func(a *C191Trade) { a.ExitAt++ },
		"unregistered mark": func(a *C191Trade) { a.ExpectedMarkTimes[1] = a.ExpectedMarkTimes[2] - 1; a.Marks[1].At = 99 },
	} {
		t.Run(name, func(t *testing.T) {
			c, a := c191Fixture()
			mut(&a)
			if r, e := C191OfflineRisk(c, []C191Trade{a}); e == nil || len(r.Rows) > 0 {
				t.Fatal(r, e)
			}
		})
	}
	c, a := c191Fixture()
	c.Cutoff = 4
	a.Marks = a.Marks[:3]
	r, e := C191OfflineRisk(c, []C191Trade{a})
	if e != nil || r.Rows[0].Stress.Known {
		t.Fatal("future planned exit treated as known", r, e)
	}
}

func TestC191ReviewFutureAndUnit(t *testing.T) {
	c, a := c191Fixture()
	c.Cutoff = 4
	short := a
	short.Marks = short.Marks[:3]
	want, e := C191OfflineRisk(c, []C191Trade{short})
	if e != nil {
		t.Fatal(e)
	}
	got, e := C191OfflineRisk(c, []C191Trade{a})
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Errorf("future event affects as-of report: %+v %v", got, e)
	}
	c, a = c191Fixture()
	a.Marks[1].AvailableAt = c.Cutoff + 1
	wantTrade := a
	wantTrade.Marks = append(append([]C191Mark(nil), a.Marks[:1]...), a.Marks[2:]...)
	want, e = C191OfflineRisk(c, []C191Trade{wantTrade})
	if e != nil {
		t.Fatal(e)
	}
	got, e = C191OfflineRisk(c, []C191Trade{a})
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Errorf("future availability affects as-of report: %+v %v", got, e)
	}
	c, a = c191Fixture()
	c.Unit = "SECONDS"
	if got, e = C191OfflineRisk(c, []C191Trade{a}); e == nil {
		t.Errorf("untyped price/cash accepted: %+v", got)
	}
}
func TestC191ReviewMissingEntry(t *testing.T) {
	c, a := c191Fixture()
	v := reflect.ValueOf(&a).Elem().FieldByName("Entry")
	if v.IsValid() {
		v.Set(reflect.Zero(v.Type()))
	}
	got, e := C191OfflineRisk(c, []C191Trade{a})
	if e != nil || got.Rows[0].Stress.Known {
		t.Errorf("active path without entry evidence known: %+v %v", got, e)
	}
}

func TestC191ReviewEntryScopeAndTiming(t *testing.T) {
	c, a := c191Fixture()
	a.Entry.AvailableAt = 50
	r, e := C191OfflineRisk(c, []C191Trade{a})
	if e != nil || !r.Rows[0].Stress.Known || r.Rows[0].Stress.ExitKnownAt != 50 {
		t.Fatal(r, e)
	}
	a.Entry.AvailableAt = c.Cutoff + 1
	a.Entry.Price = -9
	a.Entry.TradeID = "garbage"
	want := a
	want.Entry = C191EntryReceipt{}
	r, e = C191OfflineRisk(c, []C191Trade{a})
	q, e2 := C191OfflineRisk(c, []C191Trade{want})
	if e != nil || e2 != nil || !reflect.DeepEqual(r, q) || r.Rows[0].Stress.Known {
		t.Fatal(r, q, e, e2)
	}
	c, a = c191Fixture()
	a.Entry.Status = "NO_FILL"
	a.Entry.Price = 0
	a.EntryPrice = 0
	r, e = C191OfflineRisk(c, []C191Trade{a})
	if e != nil || !r.Rows[0].Stress.Known || !r.Rows[0].Stress.NoFill || r.Rows[0].Stress.Flat || r.Stress.NoFill != 1 || r.Rows[0].Stress.Net != 0 {
		t.Fatal(r, e)
	}
	c, a = c191Fixture()
	a.Stress = C191Position{}
	a.Entry = C191EntryReceipt{}
	r, e = C191OfflineRisk(c, []C191Trade{a})
	if e != nil || !r.Rows[0].Stress.Flat || r.Rows[0].Reference.Known {
		t.Fatal(r, e)
	}
	for _, mut := range []func(*C191Config, *C191Trade){func(_ *C191Config, a *C191Trade) { a.Entry.TradeID = "wrong" }, func(_ *C191Config, a *C191Trade) { a.Entry.Identity.Venue = "OTHER" }, func(_ *C191Config, a *C191Trade) { a.Marks[0].Identity.QuoteSource = "OTHER" }, func(_ *C191Config, a *C191Trade) { a.FrozenAt = a.EntryAt }, func(c *C191Config, a *C191Trade) {
		c.Identity.PriceUnit = "SECONDS"
		a.Identity = c.Identity
		a.Entry.Identity = c.Identity
		for i := range a.Marks {
			a.Marks[i].Identity = c.Identity
		}
	}, func(_ *C191Config, a *C191Trade) { a.Entry.AvailableAt = a.Entry.At - 1 }} {
		c, a = c191Fixture()
		mut(&c, &a)
		if r, e = C191OfflineRisk(c, []C191Trade{a}); e == nil {
			t.Fatal(r)
		}
	}
	c, a = c191Fixture()
	a.Marks[1].AvailableAt = c.Cutoff + 1
	a.Marks[1].Price = -9
	a.Marks[1].Identity.Venue = "OTHER"
	want = a
	want.Marks = append(append([]C191Mark(nil), a.Marks[:1]...), a.Marks[2:]...)
	r, e = C191OfflineRisk(c, []C191Trade{a})
	q, e2 = C191OfflineRisk(c, []C191Trade{want})
	if e != nil || e2 != nil || !reflect.DeepEqual(r, q) {
		t.Fatal(r, q, e, e2)
	}
}

func TestC191ReviewLateDuplicateInvisible(t *testing.T) {
	c, a := c191Fixture()
	want, e := C191OfflineRisk(c, []C191Trade{a})
	if e != nil {
		t.Fatal(e)
	}
	late := a.Marks[0]
	late.AvailableAt = c.Cutoff + 1
	late.Price = -1
	late.Identity.Venue = "OTHER"
	a.Marks = append([]C191Mark{late}, a.Marks...)
	got, e := C191OfflineRisk(c, []C191Trade{a})
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Fatal(got, e)
	}
}
