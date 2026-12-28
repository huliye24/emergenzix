package strategy

import (
	"reflect"
	"testing"
)

func c165Fixture() (C165Plan, []C165Mark) {
	p := C165Plan{Scope: "SYNTHETIC_ENGINEERING", Dataset: "x", Version: "v1", Source: "synthetic", Instrument: "SYNTH-X", Venue: "v", Split: "sealed", PriceUnit: "INTEGER_PRICE_TICKS", IndexUnit: "SIGNED_INDEX_TICKS", TimeUnit: "UTC_UNIX_MS", FrozenAt: 1, Cutoff: 100, Step: 10, DecisionLag: 1, TimeSteps: 3, MaxHoldSteps: 4, RecoveryAbs: 10, TrailBP: 1000, Fee: 1, Slippage: 1, Funding: 1, Cases: []C165Case{{ID: "a", EntryAt: 10, EntryPrice: 100, EntryIndex: -50, EntryAvailableAt: 10, Direction: 1}}}
	prices := []int64{120, 105, 110, 90, 95}
	indexes := []int64{-30, -5, 0, 20, 30}
	var a []C165Mark
	for i, price := range prices {
		e := int64(i+2) * 10
		a = append(a, C165Mark{CaseID: "a", Dataset: p.Dataset, Version: p.Version, Instrument: p.Instrument, Venue: p.Venue, Split: p.Split, Receipt: string(rune('a' + i)), End: e, AvailableAt: e, Price: price, Index: indexes[i], Known: true})
	}
	return p, a
}
func TestC165ExitPoliciesNextMarkAndCosts(t *testing.T) {
	p, a := c165Fixture()
	before := append([]C165Mark(nil), a...)
	r, e := EvaluateC165(p, a)
	if e != nil || r.CompleteCases != 1 || len(r.Rows) != 3 || r.CommonNetTicks != [3]int64{7, -13, 7} || r.Rows[0].TriggerAt != 31 || r.Rows[0].ExitAt != 40 || r.Rows[1].ExitAt != 50 || r.Rows[2].TriggerAt != 31 || r.Rows[1].MaxOpenDrawdownTicks != 30 || r.Summaries[1].RealizedDrawdownTicks != 13 {
		t.Fatalf("%+v %v", r, e)
	}
	if !reflect.DeepEqual(before, a) {
		t.Fatal("mutation")
	}
	r2, e := EvaluateC165(p, []C165Mark{a[3], a[1], a[0], a[4], a[2]})
	if e != nil || !reflect.DeepEqual(r, r2) {
		t.Fatal("input order changed result")
	}
}
func TestC165ShortAndMaxHold(t *testing.T) {
	p, a := c165Fixture()
	p.Cases[0].Direction = -1
	p.Cases[0].EntryIndex = 50
	for i := range a {
		a[i].Price = 200 - a[i].Price
		a[i].Index = 50
	}
	p.TrailBP = 9000
	r, e := EvaluateC165(p, a)
	if e != nil || r.Rows[0].TriggerReason != "MAX_HOLD" || r.Rows[2].TriggerReason != "MAX_HOLD" || r.Rows[0].NetTicks != -8 || r.Rows[1].NetTicks != -13 || r.Rows[2].NetTicks != -8 {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestC165MissingOnlyCensorsAffectedPolicy(t *testing.T) {
	p, a := c165Fixture()
	a[3].AvailableAt = 52
	r, e := EvaluateC165(p, a)
	if e != nil || r.CompleteCases != 0 || r.IncompleteCases != 1 || r.Rows[1].Status != "UNKNOWN_PATH" || r.Summaries[1].MetricsKnown || !r.Summaries[0].MetricsKnown || r.CommonNetTicks != [3]int64{} {
		t.Fatalf("%+v %v", r, e)
	}
	// Missing at trigger slot censors all policies.
	r, e = EvaluateC165(p, a[1:])
	if e != nil || r.Summaries[0].Unknown != 1 || r.Summaries[1].Unknown != 1 || r.Summaries[2].Unknown != 1 {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestC165FrozenIdentityAndValidation(t *testing.T) {
	for i, mut := range []func(*C165Plan, []C165Mark){
		func(p *C165Plan, a []C165Mark) { p.Cases[0].EntryAvailableAt = 11 },
		func(p *C165Plan, a []C165Mark) { p.FrozenAt = 10 },
		func(p *C165Plan, a []C165Mark) { p.Step = 0 },
		func(p *C165Plan, a []C165Mark) { p.RecoveryAbs = 50 },
		func(p *C165Plan, a []C165Mark) { a[0].AvailableAt = 19 },
		func(p *C165Plan, a []C165Mark) { a[0].Price = 0 },
		func(p *C165Plan, a []C165Mark) { a[0].Receipt = a[1].Receipt },
		func(p *C165Plan, a []C165Mark) { a[0].Version = "bad" },
	} {
		p, a := c165Fixture()
		mut(&p, a)
		if _, e := EvaluateC165(p, a); e == nil {
			t.Fatalf("%d accepted invalid fixture", i)
		}
	}
}
