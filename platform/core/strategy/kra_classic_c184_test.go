package strategy

import (
	"reflect"
	"testing"
)

func c184Fixture() (C184Config, []C184Mark) {
	c := C184Config{DatasetVersion: "frozen", Instrument: "X", Venue: "sim", Source: "synthetic", Partition: "SYNTHETIC", LevelID: "L", PriceUnit: "tick", LevelTicks: 100, GeneratedAt: 1, LevelAvailableAt: 2, Cutoff: 100, MinDepartureTicks: 5, TouchToleranceTicks: 1, Side: 1, ExpectedTimes: []int64{3, 4, 5, 6, 7, 8, 9}}
	p := []int64{110, 101, 100, 106, 101, 108, 99}
	m := make([]C184Mark, len(p))
	for i, v := range p {
		at := c.ExpectedTimes[i]
		m[i] = c184Mark(c, at, at, v, true)
	}
	return c, m
}
func TestC184DepartureFirstRetestAndDecay(t *testing.T) {
	c, m := c184Fixture()
	old := append([]C184Mark(nil), m...)
	times := append([]int64(nil), c.ExpectedTimes...)
	r, e := C184LevelLifecycle(c, m)
	want := []C184Touch{{1, 4, 4, 10, 0}, {2, 7, 7, 6, 4000}, {3, 9, 9, 8, 2000}}
	if e != nil || r.Status != C184ObservedRetests || !r.Complete || r.Expected != 7 || r.Valid != 7 || r.FirstDepartureAt != 3 || r.FirstDepartureKnownAt != 3 || r.MaxDepartureTicks != 10 || r.DepartureCount != 3 || r.Dwelling != 1 || !reflect.DeepEqual(r.Touches, want) || !reflect.DeepEqual(m, old) || !reflect.DeepEqual(c.ExpectedTimes, times) {
		t.Fatal(r, e)
	}
	again, e := C184LevelLifecycle(c, m)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal("nondeterministic", again, e)
	}
	c.Side = -1
	for i := range m {
		m[i].PriceTicks = 200 - m[i].PriceTicks
	}
	rev, e := C184LevelLifecycle(c, m)
	wantRev := r
	wantRev.Side = -1
	if e != nil || !reflect.DeepEqual(rev, wantRev) {
		t.Fatal("resistance mirror", rev, e)
	}
}
func TestC184MinimumAndMissingBoundary(t *testing.T) {
	c, m := c184Fixture()
	c.MinDepartureTicks = 1000
	r, e := C184LevelLifecycle(c, m)
	if e != nil || r.Status != C184NoDeparture || len(r.Touches) != 0 || r.MaxDepartureTicks != 10 {
		t.Fatal(r, e)
	}
	c, m = c184Fixture()
	m = append(append([]C184Mark(nil), m[:1]...), m[2:]...)
	r, e = C184LevelLifecycle(c, m)
	if e != nil || r.Status != C184Unknown || r.Valid != 1 || r.Missing != 1 || r.Unexamined != 5 || r.Complete || len(r.Touches) != 0 {
		t.Fatal(r, e)
	}
	c, m = c184Fixture()
	m = m[:6]
	r, e = C184LevelLifecycle(c, m)
	if e != nil || r.Status != C184Unknown || len(r.Touches) != 2 || r.Complete {
		t.Fatal(r, e)
	}
	c, m = c184Fixture()
	c.Cutoff = 8
	m = m[:6]
	r, e = C184LevelLifecycle(c, m)
	if e != nil || r.Status != C184Unknown {
		t.Fatal("planned future touch not yet observed", r, e)
	}
}
func TestC184EventAvailabilityAndInvalidation(t *testing.T) {
	c, m := c184Fixture()
	m[0].AvailableAt = 50
	m[2].PriceTicks = 98
	m = m[:3]
	r, e := C184LevelLifecycle(c, m)
	if e != nil || r.Status != C184Invalidated || r.InvalidationAt != 5 || r.InvalidationKnownAt != 50 || r.Unexamined != 4 || !r.Complete || r.FirstDepartureKnownAt != 50 || len(r.Touches) != 1 || r.Touches[0].KnownAt != 50 {
		t.Fatal(r, e)
	}
	c, m = c184Fixture()
	m[1] = c184Mark(c, 4, 0, 0, false)
	r, e = C184LevelLifecycle(c, m)
	if e != nil || r.Status != C184Unknown || r.Valid != 1 {
		t.Fatal(r, e)
	}
}
func TestC184InvalidAndReference(t *testing.T) {
	for name, mut := range map[string]func(*C184Config, []C184Mark){
		"duplicate expected":          func(c *C184Config, m []C184Mark) { c.ExpectedTimes[1] = c.ExpectedTimes[0] },
		"before generation available": func(c *C184Config, m []C184Mark) { c.LevelAvailableAt = 4 },
		"opposite side":               func(c *C184Config, m []C184Mark) { c.Side = 0 },
		"false availability":          func(c *C184Config, m []C184Mark) { m[0].AvailableAt = 2 },
		"unexpected event": func(c *C184Config, m []C184Mark) {
			c.ExpectedTimes[1] = 5
			c.ExpectedTimes[2] = 6
			c.ExpectedTimes[3] = 7
			c.ExpectedTimes[4] = 8
			c.ExpectedTimes[5] = 9
			c.ExpectedTimes[6] = 10
		},
		"out of bound":      func(c *C184Config, m []C184Mark) { m[0].PriceTicks = c184MaxPrice + 1 },
		"overlap tolerance": func(c *C184Config, m []C184Mark) { c.MinDepartureTicks = c.TouchToleranceTicks },
		"hidden price":      func(c *C184Config, m []C184Mark) { m[0].Known = false },
		"unit":              func(c *C184Config, m []C184Mark) { c.PriceUnit = "" },
		"sealed":            func(c *C184Config, m []C184Mark) { c.Partition = "SEALED_TEST" }} {
		t.Run(name, func(t *testing.T) {
			c, m := c184Fixture()
			mut(&c, m)
			r, e := C184LevelLifecycle(c, m)
			if e == nil || r.Expected != 0 {
				t.Fatal(r, e)
			}
		})
	}
	// Independent direct ratio reference for exact single-mark legs of a
	// deterministic varying excursion series, no state machine shared.
	c, _ := c184Fixture()
	c.ExpectedTimes = nil
	c.Cutoff = 1000
	var m []C184Mark
	for i := 0; i < 20; i++ {
		at := int64(3 + i*2)
		peak := int64(10 + i)
		c.ExpectedTimes = append(c.ExpectedTimes, at, at+1)
		m = append(m, c184Mark(c, at, at, 100+peak, true), c184Mark(c, at+1, at+1, 100, true))
	}
	r, e := C184LevelLifecycle(c, m)
	if e != nil || len(r.Touches) != 20 {
		t.Fatal(r, e)
	}
	for i, v := range r.Touches {
		if v.DecayBP != 10000-int64(10+i)*1000 || v.PriorDeparturePeakTicks != int64(10+i) {
			t.Fatal(i, v)
		}
	}
}

func c184Mark(c C184Config, at, available, price int64, known bool) C184Mark {
	return C184Mark{DatasetVersion: c.DatasetVersion, Partition: c.Partition, LevelID: c.LevelID, PriceUnit: c.PriceUnit, Instrument: c.Instrument, Venue: c.Venue, Source: c.Source, At: at, AvailableAt: available, PriceTicks: price, Known: known}
}

func TestC184FrozenMarkIdentity(t *testing.T) {
	for _, field := range []string{"Instrument", "Venue", "Source", "DatasetVersion", "PriceUnit", "LevelID", "Partition"} {
		t.Run(field, func(t *testing.T) {
			c, m := c184Fixture()
			v := reflect.ValueOf(&m[0]).Elem().FieldByName(field)
			if !v.IsValid() {
				t.Fatal("unbound mark identity", field)
			}
			v.SetString("mismatched")
			if _, e := C184LevelLifecycle(c, m); e == nil {
				t.Fatal("mixed identity accepted")
			}
		})
	}
}

func TestC184CutoffReceiptOmission(t *testing.T) {
	c, m := c184Fixture()
	c.Cutoff = 5
	want, e := C184LevelLifecycle(c, m[:3])
	if e != nil || want.Status != C184Unknown {
		t.Fatal(want, e)
	}
	got, e := C184LevelLifecycle(c, m)
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Errorf("future event changed report: %+v %v", got, e)
	}
	c, m = c184Fixture()
	m[2].PriceTicks = 98
	c.Cutoff = 5
	want, e = C184LevelLifecycle(c, m[:3])
	if e != nil || want.Status != C184Invalidated {
		t.Fatal(want, e)
	}
	got, e = C184LevelLifecycle(c, m)
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Errorf("future suffix invalidated confirmed evidence: %+v %v", got, e)
	}
	c, m = c184Fixture()
	m[1].AvailableAt = c.Cutoff + 1
	m[1].PriceTicks = -1
	m[1].Source = "other"
	omitted := append(append([]C184Mark(nil), m[:1]...), m[2:]...)
	want, e = C184LevelLifecycle(c, omitted)
	if e != nil || want.Status != C184Unknown {
		t.Fatal(want, e)
	}
	got, e = C184LevelLifecycle(c, m)
	if e != nil || !reflect.DeepEqual(want, got) {
		t.Errorf("future receipt changed report: %+v %v", got, e)
	}
}

func TestC184FrozenNotDueIsNotMissing(t *testing.T) {
	c, m := c184Fixture()
	c.Cutoff = 8
	r, e := C184LevelLifecycle(c, m)
	if e != nil || r.NotDue != 1 || r.Missing != 0 || r.Inspected != 6 || r.Unexamined != 0 || r.Status != C184Unknown {
		t.Fatalf("not due counted missing: %+v %v", r, e)
	}
}
func TestC184DueMissingAndPendingCensus(t *testing.T) {
	c, m := c184Fixture()
	c.Cutoff = 5
	r, e := C184LevelLifecycle(c, []C184Mark{m[0]})
	if e != nil || r.Expected != 7 || r.Valid != 1 || r.Inspected != 2 || r.Missing != 1 || r.Unexamined != 1 || r.NotDue != 4 || r.Expected != r.Inspected+r.Unexamined+r.NotDue {
		t.Fatal(r, e)
	}
	m[1].PriceTicks = 98
	r, e = C184LevelLifecycle(c, m)
	if e != nil || !r.TerminalInvalidation || r.Inspected != 2 || r.Unexamined != 1 || r.NotDue != 4 || r.Missing != 0 {
		t.Fatal(r, e)
	}
}
