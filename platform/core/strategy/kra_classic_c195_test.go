package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"reflect"
	"strings"
	"testing"
)

func TestC195NeverEmitsResearchOrders(t *testing.T) {
	if d := (C195{}).OnBar(Context{EquityUSDT: 0}, domain.Bar{Instrument: "SYNTH", Close: 200}); len(d) != 0 {
		t.Fatal(d)
	}
}
func c195Fixture() (C195Plan, []C195Trial) {
	p := C195Plan{Partition: "SYNTHETIC", DatasetSHA: strings.Repeat("a", 64), SourceSHA: strings.Repeat("b", 64), Instrument: "SYNTH", PriceUnit: "QUOTE_TICKS_PER_UNIT", RuleVersion: "fixed-v1", FillConvention: "SYNTHETIC_MARK_FILL_NEXT_SLOT", FrozenAt: 1, Cutoff: 500, Step: 10, Level: 100, TouchTolerance: 1, Rebound: 5, Invalidate: 4, Fee: 1, Slippage: 1, Funding: 0, Side: 1, Slots: 9, MaxWait: 5, Hold: 1, TrialStarts: []int64{100, 200}}
	prices := [][]int64{{100, 106, 108, 100, 106, 108, 120, 122, 121}, {100, 106, 108, 96, 95, 99, 100, 101, 102}}
	var trials []C195Trial
	for j, start := range p.TrialStarts {
		t := C195Trial{Start: start, DatasetSHA: p.DatasetSHA, SourceSHA: p.SourceSHA, Instrument: p.Instrument, PriceUnit: p.PriceUnit, RuleVersion: p.RuleVersion}
		for i, v := range prices[j] {
			at := start + int64(i)*p.Step
			t.Slots = append(t.Slots, C195Slot{at, at, v, true, true, true})
		}
		trials = append(trials, t)
	}
	return p, trials
}
func TestC195FirstVsSecondCostAndFalse(t *testing.T) {
	p, ts := c195Fixture()
	r, e := C195Audit(p, ts)
	// first entry 108, exit100/96 => -8/-12 gross, -10/-14 net.
	// second first trial entry108 exit120 =>+12 gross,+10 net; second invalidated => no signal.
	if e != nil || !r.PairedComplete || r.First.NetTicks != -24 || r.First.FailedGross != 2 || r.First.ClosedPathDrawdownTicks != 24 || r.First.WorstTicks != -14 || r.Second.NetTicks != 10 || r.Second.NoSignal != 1 || r.PairedDifferenceTicks != 34 || r.Trials[0].First.SignalAt != 110 || r.Trials[0].Second.SignalAt != 140 || r.Trials[0].Second.EntryAt != 150 {
		t.Fatal(r, e)
	}
	// Mirror both sides; all outcomes are invariant in signed price units.
	p.Side = -1
	for i := range ts {
		for j := range ts[i].Slots {
			ts[i].Slots[j].Price = 200 - ts[i].Slots[j].Price
		}
	}
	r2, e := C195Audit(p, ts)
	if e != nil || r2.First != r.First || r2.Second != r.Second || !reflect.DeepEqual(r.Trials, r2.Trials) {
		t.Fatal(r2, e)
	}
}
func TestC195MissingLateNoFillAndNoMutation(t *testing.T) {
	p, ts := c195Fixture()
	ts[0].Slots[2].FillAllowed = false
	r, e := C195Audit(p, ts)
	if e != nil || r.Trials[0].First.Status != "NO_FILL" || r.First.NoFill != 1 || !r.First.Complete {
		t.Fatal(r, e)
	}
	p, ts = c195Fixture()
	ts[0].Slots[3] = C195Slot{At: 130}
	r, e = C195Audit(p, ts)
	if e != nil || r.Trials[0].Second.Status != "UNKNOWN" || r.Second.Complete || r.PairedComplete {
		t.Fatal(r, e)
	}
	p, ts = c195Fixture()
	ts[0].Slots[1].AvailableAt = 111
	r, e = C195Audit(p, ts)
	if e != nil || r.Trials[0].First.Status != "UNKNOWN" {
		t.Fatal(r, e)
	}
	p, ts = c195Fixture()
	before := append([]C195Slot(nil), ts[0].Slots...)
	r, e = C195Audit(p, ts)
	rev := []C195Trial{ts[1], ts[0]}
	r2, e2 := C195Audit(p, rev)
	if e != nil || e2 != nil || !reflect.DeepEqual(r, r2) || !reflect.DeepEqual(ts[0].Slots, before) {
		t.Fatal(r, r2, e, e2)
	}
	r, e = C195Audit(p, ts[:1])
	if e != nil || r.PairedComplete || r.First.Expected != 2 || r.First.Known != 1 {
		t.Fatal(r, e)
	}
}
func TestC195InvalidAndOpenExit(t *testing.T) {
	p, ts := c195Fixture()
	ts[0].Slots[3].FillAllowed = false
	r, e := C195Audit(p, ts)
	if e != nil || r.Trials[0].First.Status != "OPEN_UNKNOWN" || r.First.Complete {
		t.Fatal(r, e)
	}
	for _, mut := range []func(*C195Plan, []C195Trial){func(p *C195Plan, t []C195Trial) { p.Partition = "SEALED" }, func(p *C195Plan, t []C195Trial) { t[0].PriceUnit = "USD" }, func(p *C195Plan, t []C195Trial) { t[0].Slots[0].At++ }, func(p *C195Plan, t []C195Trial) { t[0].Slots[1].AvailableAt = 109 }, func(p *C195Plan, t []C195Trial) { p.Rebound = 0 }, func(p *C195Plan, t []C195Trial) { t[1] = t[0] }} {
		p, t2 := c195Fixture()
		mut(&p, t2)
		if _, e := C195Audit(p, t2); e == nil {
			t.Fatal("invalid freeze accepted")
		}
	}
}
