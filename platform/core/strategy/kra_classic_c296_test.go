package strategy

import (
	"reflect"
	"testing"
)

func c296Fixture() (C296Config, []C296Period) {
	c := C296Config{"frozen", "SYNTHETIC", "USD-cent", 0, 30, 10, 30, 100, 50, 20, "STATIC_INITIAL"}
	p := []C296Period{{EndAt: 10, AvailableAt: 10, Known: true, Active: true, Gross: 30}, {EndAt: 20, AvailableAt: 20, Known: true, Active: true, Gross: -20}, {EndAt: 30, AvailableAt: 30, Known: true, Active: true, Gross: 40, Fee: 2}}
	return c, p
}
func TestC296ModeAndBoundary(t *testing.T) {
	c, p := c296Fixture()
	old := append([]C296Period(nil), p...)
	r, e := C296SimulateAssessment(c, p)
	if e != nil || r.Status != C296Ended || !r.Terminal || r.Net != 48 || r.Equity != 148 || r.MaxObservedDrawdown != 20 || r.TotalCost != 2 || r.LeftTail != -20 || r.Losses != 1 || r.Valid != 3 || !reflect.DeepEqual(p, old) {
		t.Fatal(r, e)
	}
	c.DrawdownMode = "TRAILING_PEAK"
	r, e = C296SimulateAssessment(c, p)
	if e != nil || r.Status != C296Failed || r.TerminalAt != 20 || r.Unexamined != 1 || r.Equity != 110 {
		t.Fatal("trailing boundary", r, e)
	}
	c.DrawdownMode = "STATIC_INITIAL"
	p[0].Gross = -20
	r, e = C296SimulateAssessment(c, p)
	if e != nil || r.Status != C296Failed || r.TerminalAt != 10 {
		t.Fatal("static equality", r, e)
	}
	p[0].Gross = 50
	p[1] = C296Period{EndAt: 20}
	r, e = C296SimulateAssessment(c, p)
	if e != nil || r.Status != C296Target || r.TerminalAt != 10 || r.Unexamined != 2 || !r.EquityKnown {
		t.Fatal("absorbing target", r, e)
	}
}
func TestC296MissingAndActive(t *testing.T) {
	c, p := c296Fixture()
	p[1] = C296Period{EndAt: 20}
	r, e := C296SimulateAssessment(c, p)
	if e != nil || r.Status != C296Unknown || r.Terminal || r.EquityKnown || r.Valid != 1 || r.Unknown != 1 || r.Unexamined != 1 {
		t.Fatal(r, e)
	}
	c.Cutoff = 9
	r, e = C296SimulateAssessment(c, nil)
	if e != nil || r.Status != C296Active || r.ExpectedSoFar != 0 || r.Equity != 100 {
		t.Fatal(r, e)
	}
	c.Cutoff = 10
	p[0] = C296Period{EndAt: 10, AvailableAt: 10, Known: true}
	r, e = C296SimulateAssessment(c, p[:1])
	if e != nil || r.Status != C296Active || r.FlatPeriods != 1 || r.Valid != 1 {
		t.Fatal(r, e)
	}
}
func TestC296InvalidAndBounded(t *testing.T) {
	for name, alter := range map[string]func(*C296Config, []C296Period){
		"gap":                 func(c *C296Config, p []C296Period) { p[1].EndAt = 21 },
		"future":              func(c *C296Config, p []C296Period) { p[1].AvailableAt = 31 },
		"preclose":            func(c *C296Config, p []C296Period) { p[1].AvailableAt = 19 },
		"missing value":       func(c *C296Config, p []C296Period) { p[1].Known = false },
		"flat cost":           func(c *C296Config, p []C296Period) { p[2].Active = false },
		"negative cost":       func(c *C296Config, p []C296Period) { p[0].Funding = -1 },
		"gross out of bounds": func(c *C296Config, p []C296Period) { p[0].Gross = c296MaxMinor + 1 },
		"duration":            func(c *C296Config, p []C296Period) { c.EndAt = 31 },
		"unit":                func(c *C296Config, p []C296Period) { c.Unit = "" },
		"sealed":              func(c *C296Config, p []C296Period) { c.Partition = "SEALED_TEST" },
		"mode":                func(c *C296Config, p []C296Period) { c.DrawdownMode = "PLATFORM_RULE" },
		"limit":               func(c *C296Config, p []C296Period) { c.MaxDrawdown = 101 }} {
		t.Run(name, func(t *testing.T) {
			c, p := c296Fixture()
			alter(&c, p)
			r, e := C296SimulateAssessment(c, p)
			if e == nil || r != (C296Result{}) {
				t.Fatal(r, e)
			}
		})
	}
	c, p := c296Fixture()
	if _, e := C296SimulateAssessment(c, p[:2]); e == nil {
		t.Fatal("missing declared row accepted")
	}
	c.EndAt = 1000010
	c.Cutoff = c.EndAt
	if _, e := C296SimulateAssessment(c, nil); e == nil {
		t.Fatal("work bound")
	}
}

// The chronological transition is retrospective; its causal knowledge time
// is capped by the latest evidence availability in the consumed prefix.
func TestC296TerminalEventAndKnowledgeTimes(t *testing.T) {
	check := func(c C296Config, p []C296Period, want string, event, known int64) {
		t.Helper()
		r, e := C296SimulateAssessment(c, p)
		if e != nil || r.Status != want || !r.Terminal || r.TerminalAt != event {
			t.Fatalf("wrong terminal %+v %v", r, e)
		}
		f := reflect.ValueOf(r).FieldByName("TerminalKnownAt")
		if !f.IsValid() || f.Int() != known {
			t.Errorf("retrospective event %d not available until %d: %+v", event, known, r)
		}
	}
	c, p := c296Fixture()
	c.Cutoff = 60
	p[0].Gross = 50
	p[0].AvailableAt = 40
	check(c, p, C296Target, 10, 40)
	c, p = c296Fixture()
	c.DrawdownMode = "TRAILING_PEAK"
	c.Cutoff = 60
	p[0].AvailableAt = 45
	p[1].AvailableAt = 22
	check(c, p, C296Failed, 20, 45)
	c, p = c296Fixture()
	c.Cutoff = 60
	p[0].AvailableAt = 50
	p[2].AvailableAt = 40
	check(c, p, C296Ended, 30, 50)
	c, p = c296Fixture()
	check(c, p, C296Ended, 30, 30)
}
