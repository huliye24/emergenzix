package strategy

import (
	"reflect"
	"testing"
)

func c174Fixture() (C174Plan, []C174Observation) {
	id := C174Identity{"SYNTHETIC_HOLDOUT", "fixture", "v1", "BTC", "venue", "source", "PRICE_TICKS", "TOP_LEVEL_LOTS", "SYNTHETIC_CONSECUTIVE_TRADE_ID"}
	p := C174Plan{id, 0, 10, 10, 1, 41, 4, 5000, 5}
	rows := []C174Observation{
		{id, 10, 10, 10, 100, 102, 100, 100, 2, 1, 2},
		{id, 20, 20, 20, 100, 102, 40, 100, 2, 3, 4},
		{id, 30, 30, 30, 100, 107, 40, 0, 0, 0, 0},
		{id, 40, 40, 40, 100, 102, 40, 0, 2, 6, 7},
	}
	return p, rows
}
func TestC174WithdrawalSpreadAndTape(t *testing.T) {
	p, r := c174Fixture()
	before := append([]C174Observation(nil), r...)
	q, e := EvaluateC174(p, r)
	if e != nil || q.ActualVerified || q.Expected != 4 || q.BookObserved != 4 || q.TapeObserved != 4 || q.BidWithdrawals != 1 || q.AskWithdrawals != 1 || q.WideSpreads != 1 || q.NoTrades != 1 || q.SequenceGaps != 1 || q.LongConcerns != 3 || q.ShortConcerns != 2 || q.Rows[1].ShortConcern != "NO_OBSERVED_CONCERN" || q.Rows[0].LongConcern != "UNKNOWN" || q.Execution != "NO_EXECUTION" || !reflect.DeepEqual(before, r) {
		t.Fatal(q, e)
	}
	r[0], r[3] = r[3], r[0]
	q2, e := EvaluateC174(p, r)
	if e != nil || !reflect.DeepEqual(q, q2) {
		t.Fatal(q2, e)
	}
}
func TestC174IndependentDepthBoundary(t *testing.T) {
	for v := int64(0); v <= 100; v++ {
		p, r := c174Fixture()
		r[1].BidLots = v
		q, e := EvaluateC174(p, r)
		want := "NO_WITHDRAWAL"
		if v <= 50 {
			want = "WITHDRAWAL"
		}
		if e != nil || q.Rows[1].BidWithdrawal != want {
			t.Fatal(v, q, e)
		}
	}
}
func TestC174DistinctReceiptAndPrefix(t *testing.T) {
	p, r := c174Fixture()
	r[1].BookAvailableAt = 42
	r[1].BidLots = -1
	r[1].TapeAvailableAt = 22
	r[1].TradeCount = -1
	q, e := EvaluateC174(p, r)
	if e != nil || q.BookMissing != 1 || q.TapeLate != 1 || q.Rows[1].BookStatus != "MISSING" || q.Rows[1].TapeStatus != "LATE" || q.Rows[2].BidWithdrawal != "UNKNOWN" {
		t.Fatal(q, e)
	}
	r[1].BookAvailableAt = 0
	r[1].BidLots = 0
	other, e := EvaluateC174(p, r)
	if e != nil || !reflect.DeepEqual(q, other) {
		t.Fatal(other, e)
	}
	p, r = c174Fixture()
	p.Expected = 2
	p.Cutoff = 21
	q, e = EvaluateC174(p, r)
	other, e2 := EvaluateC174(p, r[:2])
	if e != nil || e2 != nil || !reflect.DeepEqual(q, other) {
		t.Fatal(q, e, e2)
	}
}
func TestC174Invalid(t *testing.T) {
	for _, mut := range []func(*C174Plan, []C174Observation){
		func(p *C174Plan, r []C174Observation) { p.FrozenAt = 1 },
		func(p *C174Plan, r []C174Observation) { r[0].Identity.DepthUnit = "USD" },
		func(p *C174Plan, r []C174Observation) { r[0].BookAvailableAt = 9 },
		func(p *C174Plan, r []C174Observation) { r[0].AskTicks = 100 },
		func(p *C174Plan, r []C174Observation) { r[1].FirstSequence = 2 },
		func(p *C174Plan, r []C174Observation) { r[0].TradeCount = 3 },
		func(p *C174Plan, r []C174Observation) { r[1] = r[0] },
	} {
		p, r := c174Fixture()
		mut(&p, r)
		q, e := EvaluateC174(p, r)
		if e == nil || len(q.Rows) > 0 {
			t.Fatal(q, e)
		}
	}
}
