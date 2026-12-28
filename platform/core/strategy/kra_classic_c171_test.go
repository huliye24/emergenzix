package strategy

import (
	"reflect"
	"testing"
)

func c171Fixture() (C171Plan, []C171Leg) {
	p := C171Plan{Dataset: "fixture", Version: "v1", Source: "synthetic", Instrument: "SYNTH-X", Venue: "fixture", Split: "sealed", Scope: "SYNTHETIC_ENGINEERING", TimeUnit: "UTC_UNIX_MS", PriceUnit: "INTEGER_PRICE_TICKS", FrozenAt: 1, Cutoff: 150, SignalLag: 2, EntryLag: 2, Holding: 4, Events: []C171Event{{"e1", 30, 31, 20, 40}, {"e2", 100, 101, 80, 120}}}
	rows := []C171Leg{}
	for _, e := range p.Events {
		for _, phase := range []string{"PRE", "POST"} {
			d := e.PreDecisionAt
			if phase == "POST" {
				d = e.PostDecisionAt
			}
			rows = append(rows, C171Leg{EventID: e.ID, Phase: phase, Dataset: p.Dataset, Version: p.Version, Instrument: p.Instrument, Venue: p.Venue, Split: p.Split, Receipt: e.ID + phase, PreviousObservedAt: d - 4, PreviousAvailableAt: d - 3, SignalObservedAt: d - 2, SignalAvailableAt: d - 1, EntryAt: d + 2, ExitAt: d + 6, FillAvailableAt: d + 7, PreviousPrice: 100, SignalPrice: 110, EntryPrice: 110, ExitPrice: 120, Fee: 1, Slippage: 2, Funding: 1, Known: true, Filled: true})
		}
	}
	return p, rows
}
func TestC171MatchedEventNetAndCosts(t *testing.T) {
	p, x := c171Fixture()
	x[1].PreviousPrice = 120
	x[1].ExitPrice = 100 // short momentum
	x[2].ExitPrice = 100 // long loses 14
	x[3].Funding = -2    // receipt credit
	before := append([]C171Leg(nil), x...)
	r, e := EvaluateC171(p, x)
	if e != nil || r.CommonPairs != 2 || r.Pre.NetTicks != -8 || r.Post.NetTicks != 15 || r.Pre.RealizedDrawdownTicks != 14 || r.Pre.WorstTradeTicks != -14 || r.Post.Loss != 0 || !r.PairedMetricsKnown {
		t.Fatalf("%+v %v", r, e)
	}
	if !reflect.DeepEqual(x, before) {
		t.Fatal("input mutation")
	}
	r2, e := EvaluateC171(p, []C171Leg{x[3], x[0], x[2], x[1]})
	if e != nil || !reflect.DeepEqual(r, r2) {
		t.Fatalf("order mismatch %+v %v", r2, e)
	}
}
func TestC171MissingLateFlatAndNoFill(t *testing.T) {
	p, x := c171Fixture()
	x[0].SignalAvailableAt = 21 // actual late
	x[1].SignalPrice = x[1].PreviousPrice
	x[1].Filled = false
	x[1].EntryAt = 0
	x[1].ExitAt = 0
	x[1].FillAvailableAt = 0
	x[1].EntryPrice = 0
	x[1].ExitPrice = 0
	x[1].Fee = 0
	x[1].Slippage = 0
	x[1].Funding = 0
	x[2].Filled = false
	x[2].EntryAt = 0
	x[2].ExitAt = 0
	x[2].FillAvailableAt = 86
	x[2].EntryPrice = 0
	x[2].ExitPrice = 0
	x[2].Fee = 0
	x[2].Slippage = 0
	x[2].Funding = 0
	x[3].FillAvailableAt = 151
	r, e := EvaluateC171(p, x)
	if e != nil || r.Pre.Missing != 1 || r.Post.Missing != 1 || r.Pre.Unfilled != 1 || r.Post.Flat != 1 || r.PairedMetricsKnown || r.CommonPairs != 0 || r.MissingPairs != 2 {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestC171FrozenTimingAndReceiptRejection(t *testing.T) {
	for i, mut := range []func(*C171Plan, []C171Leg){
		func(p *C171Plan, x []C171Leg) { p.Events[0].EventAvailableAt = 39 },
		func(p *C171Plan, x []C171Leg) { p.Events[0].PublicationAt = 25 },
		func(p *C171Plan, x []C171Leg) { x[0].SignalAvailableAt = 17 },
		func(p *C171Plan, x []C171Leg) { x[0].FillAvailableAt = 25 },
		func(p *C171Plan, x []C171Leg) { x[1].Receipt = x[0].Receipt },
		func(p *C171Plan, x []C171Leg) { x[1].Venue = "foreign" },
		func(p *C171Plan, x []C171Leg) { x[1].Fee = -1 },
		func(p *C171Plan, x []C171Leg) { x[1].SignalPrice = 0 },
	} {
		p, x := c171Fixture()
		mut(&p, x)
		if _, e := EvaluateC171(p, x); e == nil {
			t.Fatalf("%d expected reject", i)
		}
	}
}

func TestC171PrematureNoFillOrderInvariant(t *testing.T) {
	p, x := c171Fixture()
	q := x[0]
	q.Receipt = "early-incomplete"
	q.Filled = false
	q.EntryAt = 0
	q.ExitAt = 0
	q.EntryPrice = 0
	q.ExitPrice = 0
	q.Fee = 0
	q.Slippage = 0
	q.Funding = 0
	q.FillAvailableAt = 25
	want, e := EvaluateC171(p, x)
	if e != nil {
		t.Fatal(e)
	}
	// Separate two-row order fixture: both attempts must ignore the premature
	// no-fill evidence rather than depend on supplied ordering.
	l := []C171Leg{q, x[0], x[1], x[2]}
	r := []C171Leg{x[0], q, x[1], x[2]}
	a, ea := EvaluateC171(p, l)
	b, eb := EvaluateC171(p, r)
	if ea != nil || eb != nil || !reflect.DeepEqual(a, b) || a.Pre.NetTicks != want.Pre.NetTicks || a.Post.Missing != 1 {
		t.Fatalf("order-dependent result: %+v %v / %+v %v", a, ea, b, eb)
	}
}

func TestC171PrematureReceiptDoesNotReserveIdentity(t *testing.T) {
	p, x := c171Fixture()
	q := x[0]
	q.Filled = false
	q.EntryAt = 0
	q.ExitAt = 0
	q.EntryPrice = 0
	q.ExitPrice = 0
	q.Fee = 0
	q.Slippage = 0
	q.Funding = 0
	q.FillAvailableAt = 25
	a, ea := EvaluateC171(p, []C171Leg{q, x[0], x[1], x[2]})
	b, eb := EvaluateC171(p, []C171Leg{x[0], q, x[1], x[2]})
	if ea != nil || eb != nil || !reflect.DeepEqual(a, b) {
		t.Fatalf("premature ID reservation %v %v", ea, eb)
	}
	q = x[0]
	q.Receipt = "second-valid"
	if _, e := EvaluateC171(p, []C171Leg{q, x[0], x[1], x[2]}); e == nil {
		t.Fatal("complete duplicate accepted")
	}
}
