package strategy

import (
	"reflect"
	"testing"
)

func c191Fixture() (C191Config, C191Trade) {
	c := C191Config{"frozen", "SYNTHETIC", "units", 100}
	p := C191Position{Active: true, Side: 1, Quantity: 1, Margin: 20, Maintenance: 0}
	a := C191Trade{ID: "a", EntryAt: 1, EntryPrice: 100, Marks: []C191Mark{{2, 2, 95, true}, {3, 3, 95, true}, {4, 4, 95, true}, {5, 5, 95, true}}, Stress: p, Reference: p}
	c191FreezeFixture(&a)
	return c, a
}
func TestC191ArchiveRepeatedLossGainAndSide(t *testing.T) {
	c, a := c191Fixture()
	r, e := C191OfflineRisk(c, []C191Trade{a})
	if e != nil || r.Rows[0].Stress != (C191Outcome{Known: true, Inspected: 4, Net: -5, WorstMarkNet: -5, ExitEventAt: 5, ExitKnownAt: 5}) {
		t.Fatal(r, e)
	}
	a.Marks = []C191Mark{{2, 2, 120, true}}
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
	a.Marks = []C191Mark{{2, 2, 90, true}, {3, 3, 81, true}, {4, 4, 120, true}}
	c191FreezeFixture(&a)
	a.Stress.Fee = 1
	a.Reference.Quantity = 1
	a.Reference.Margin = 50
	b := a
	b.ID = "b"
	b.EntryAt = 5
	b.Marks = []C191Mark{{6, 6, 95, true}}
	c191FreezeFixture(&b)
	z := a
	z.ID = "z"
	z.EntryAt = 7
	z.Marks = []C191Mark{{8, 0, 0, false}, {9, 9, 95, true}}
	c191FreezeFixture(&z)
	k := b
	k.ID = "d"
	k.EntryAt = 10
	k.Marks = []C191Mark{{11, 11, 94, true}}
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
	a.Marks = []C191Mark{{2, 2, 101, true}, {3, 3, 90, true}, {4, 4, 80, true}}
	c191FreezeFixture(&a)
	r, e := C191OfflineRisk(c, []C191Trade{a})
	if e != nil || r.Rows[0].Stress.Net != 57 || r.Rows[0].Stress.Inspected != 3 {
		t.Fatal(r, e)
	}
	for name, mut := range map[string]func(*C191Config, *C191Trade){
		"future":         func(c *C191Config, a *C191Trade) { a.Marks[0].AvailableAt = 101 },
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
