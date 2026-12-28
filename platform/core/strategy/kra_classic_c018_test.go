package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"reflect"
	"testing"
	"time"
)

func TestT900x333KRAClassicC018MetadataAndEmptyBar(t *testing.T) {
	k := T900x333NewKRAClassicC018()
	if k.ID() != "kra_classic_c018" || k.Version() != 1 {
		t.Fatal("metadata")
	}
	got := k.OnBar(Context{Instrument: "BTC"}, domain.Bar{})
	if len(got) != 1 || got[0].Kind != domain.DecisionWait || got[0].Instrument != "BTC" {
		t.Fatal(got)
	}
}

func TestC018RegressionBarCannotCreateOrder(t *testing.T) {
	k := T900x333NewKRAClassicC018()
	got := k.OnBar(Context{Instrument: "BTC"}, domain.Bar{Instrument: "BTC", High: 110, Low: 100, Close: 105})
	if len(got) != 1 || got[0].Kind != domain.DecisionWait || got[0].RiskUSDT != 0 {
		t.Fatalf("bar lacks inventory and synthetic L2 receipt; must WAIT, got %+v", got)
	}
}

func c018Fixture() (C018SyntheticConfig, []C018SyntheticEvent) {
	base := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	row := func(i int, side, demand, depth, mark int64) C018SyntheticEvent {
		q := base.Add(time.Duration(i) * 10 * time.Second)
		return C018SyntheticEvent{true, q, q, q.Add(time.Second), q.Add(2 * time.Second), q.Add(3 * time.Second), q.Add(4 * time.Second), q.Add(5 * time.Second), 100, 102, depth, depth, side, demand, mark}
	}
	// cap 3, nominal 2; first partial 1, second fills 2 and reaches cap,
	// third no fill despite demand, fourth closes 2 lots, fifth no demand.
	rows := []C018SyntheticEvent{row(0, 1, 1, 2, 99), row(1, 1, 2, 2, 98), row(2, 1, 2, 2, 97), row(3, -1, 2, 2, 104), row(4, -1, 0, 2, 104)}
	return C018SyntheticConfig{"synthetic-a", 5, 2, 3, 10, base.Add(time.Minute)}, rows
}
func TestC018SyntheticPathReference(t *testing.T) {
	cfg, rows := c018Fixture()
	before := append([]C018SyntheticEvent(nil), rows...)
	r, e := C018ReplaySynthetic(cfg, rows)
	if e != nil || !r.Defined || r.Expected != 5 || r.Complete != 5 || r.Missing != 0 || !reflect.DeepEqual(rows, before) {
		t.Fatalf("%+v %v", r, e)
	}
	again, e := C018ReplaySynthetic(cfg, rows)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal("non-determinism")
	}
	// Independent hand-computed quantities and cash including fees, mark
	// equity at each observation. Declared integer units: 1/10000 tick-lot.
	wantQ := []int64{1, 2, 0, 2, 0}
	wantInv := []int64{1, 3, 3, 1, 1}
	var cash int64
	for i, q := range wantQ {
		price := int64(100)
		if rows[i].Side < 0 {
			price = 102
		}
		cash -= rows[i].Side*price*q*10000 + price*q*10
		p := r.Capped.Steps[i]
		if p.MatchedLots != q || p.InventoryLots != wantInv[i] || p.Cash != cash || p.Equity != cash+wantInv[i]*rows[i].MarkTicks*10000 {
			t.Fatalf("step%d %+v want cash %d", i, p, cash)
		}
	}
	if r.Capped.PartialEvents != 1 || r.Capped.NoFillEvents != 2 || r.Capped.FilledEvents != 3 || r.Capped.CappedEvents != 1 || r.Capped.Commission != 5040 || r.Capped.AdverseMarkouts != -90000 || r.Capped.EndingInventory != 1 || r.Uncapped.EndingInventory != 3 || r.Capped.NetEquityChange != 74960 || r.Uncapped.NetEquityChange != 152960 || r.NetDifference != -78000 {
		t.Fatalf("summary %+v", r)
	}
	// Equity sequence -11000,-63000,-93000,74960,74960.
	if r.Capped.MaxDrawdown != 93000 || r.Capped.WorstStepDelta != -52000 {
		t.Fatalf("risk %+v", r.Capped)
	}
}
func TestC018MissingAndValidation(t *testing.T) {
	cfg, rows := c018Fixture()
	r, e := C018ReplaySynthetic(cfg, rows[:4])
	if e != nil || r.Defined || r.Missing != 1 || len(r.Capped.Steps) != 0 {
		t.Fatalf("missing %+v %v", r, e)
	}
	for _, mut := range []func(*C018SyntheticEvent){
		func(r *C018SyntheticEvent) { r.BidTicks = r.AskTicks },
		func(r *C018SyntheticEvent) { r.BookAvailableAt = r.Decision.Add(time.Second) },
		func(r *C018SyntheticEvent) { r.MarkTime = r.EventTime },
		func(r *C018SyntheticEvent) { r.DemandLots = -1 },
		func(r *C018SyntheticEvent) { r.Side = 0 },
	} {
		bad := append([]C018SyntheticEvent(nil), rows...)
		mut(&bad[0])
		if _, e := C018ReplaySynthetic(cfg, bad); e == nil {
			t.Fatal("bad event accepted")
		}
	}
	bad := append([]C018SyntheticEvent(nil), rows...)
	bad[1].Decision = bad[0].Decision
	if _, e := C018ReplaySynthetic(cfg, bad); e == nil {
		t.Fatal("overlapping receipts")
	}
	cfg.ExpectedRows = C018MaxRows + 1
	if _, e := C018ReplaySynthetic(cfg, rows); e == nil {
		t.Fatal("budget")
	}
}
func TestC018SyntheticMirroredInventoryAndDepth(t *testing.T) {
	cfg, rows := c018Fixture()
	for i := range rows {
		rows[i].Side = -rows[i].Side
	}
	rows[0].AskLots = 0
	r, e := C018ReplaySynthetic(cfg, rows)
	if e != nil || !r.Defined || r.Capped.Steps[0].MatchedLots != 0 || r.Capped.Steps[1].InventoryLots != -2 || r.Capped.Steps[2].InventoryLots != -3 || r.Capped.Steps[3].InventoryLots != -1 {
		t.Fatalf("%+v %v", r, e)
	}
}

func TestC018IncompleteStillValidatesPresentEvidence(t *testing.T) {
	cfg, rows := c018Fixture()
	bad := append([]C018SyntheticEvent(nil), rows[:4]...)
	bad[0].BidTicks = bad[0].AskTicks
	if r, e := C018ReplaySynthetic(cfg, bad); e == nil {
		t.Fatalf("invalid known book counted as complete with missing evidence: %+v", r)
	}
	bad = append([]C018SyntheticEvent(nil), rows...)
	bad[1].Complete = false
	bad[2] = bad[0] // internally valid but repeats the earlier known receipt across missing slot
	if r, e := C018ReplaySynthetic(cfg, bad); e == nil {
		t.Fatalf("known chronological contradiction bypassed by missing row: %+v", r)
	}
}

func TestC018UnknownPayloadIgnoredWithoutMetrics(t *testing.T) {
	cfg, rows := c018Fixture()
	rows[1] = C018SyntheticEvent{Complete: false, BidTicks: -999}
	r, e := C018ReplaySynthetic(cfg, rows)
	if e != nil || r.Defined || r.Complete != 4 || r.Missing != 1 || len(r.Capped.Steps) != 0 || len(r.Uncapped.Steps) != 0 || r.NetDifference != 0 {
		t.Fatalf("unknown payload must not be interpreted: %+v %v", r, e)
	}
}
