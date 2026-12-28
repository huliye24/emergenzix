package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestT900x324C009NoInceptionProfit(t *testing.T) {
	r, e := T900x324C009Carry(T900x324C009CarryInput{100, 105, .01, .005, 10, 1, 1, true})
	if e != nil || r.Status != "UNKNOWN_EXIT_AND_SETTLEMENT" || r.Net != 0 || r.BasisPnL != 0 || math.Abs(r.BasisReturn-.05) > 1e-12 {
		t.Fatal(r, e)
	}
}
func c009Fixture() (C009Plan, []C009Receipt) {
	p := C009Plan{"SYNTHETIC_HOLDOUT", "data", "v1", "caller", "BTC", "spot", "future", "PRICE_TICKS_QUANTITY_ATOMS_RATES_PPM", "FROZEN_SETTLEMENTS", 1, 10, 30, 35, 1, 1, 1000, 5000, []int64{20}}
	h := C009PlanSHA(p)
	return p, []C009Receipt{{h, "SPOT_ENTRY", 10, 10, 100, 0}, {h, "FUTURE_ENTRY", 10, 10, 105, 0}, {h, "SPOT_EXIT", 30, 30, 110, 0}, {h, "FUTURE_EXIT", 30, 30, 112, 0}, {h, "FUNDING", 20, 20, 108, 10000}}
}
func TestC009MatchedRoundtripIndependentCashflow(t *testing.T) {
	p, q := c009Fixture()
	orig := append([]C009Receipt(nil), q...)
	r, e := C009Evaluate(p, q)
	if e != nil || !r.NetKnown || r.ActualVerified || r.Expected != 5 || r.Known != 5 || r.EntryBasisTicks != 5 || r.ExitBasisTicks != 2 || r.SpotPnLMicro != 10000000 || r.FuturePnLMicro != -7000000 || r.MatchedBasisPnLMicro != 3000000 || r.ResidualPnLMicro != 0 || r.FundingPnLMicro != 1080000 || r.FinancingCostMicro != 500000 || r.FeesMicro != 427000 || r.NetMicro != 3153000 || !reflect.DeepEqual(q, orig) {
		t.Fatal(r, e)
	}
	p.FutureQty = 2
	h := C009PlanSHA(p)
	for i := range q {
		q[i].PlanSHA = h
	}
	r, e = C009Evaluate(p, q)
	if e != nil || r.ResidualFutureQty != 1 || r.ResidualPnLMicro != -7000000 || r.MatchedBasisPnLMicro+r.ResidualPnLMicro != r.SpotPnLMicro+r.FuturePnLMicro || r.NetMicro != -2984000 {
		t.Fatal(r, e)
	}
	q[4].FundingPPM = -10000
	r, e = C009Evaluate(p, q)
	if e != nil || r.FundingPnLMicro != -2160000 || r.NetMicro != -7304000 {
		t.Fatal(r, e)
	}
}
func TestC009MissingAndPIT(t *testing.T) {
	p, q := c009Fixture()
	r, e := C009Evaluate(p, q[:4])
	if e != nil || r.NetKnown || r.Status != "UNKNOWN" || !r.BasisKnown || r.Missing != 1 || r.NetMicro != 0 {
		t.Fatal(r, e)
	}
	p.Cutoff = 20
	r, e = C009Evaluate(p, q)
	if e != nil || r.NetKnown || r.Status != "PENDING" || r.Known != 3 || r.Pending != 2 || r.BasisKnown {
		t.Fatal(r, e)
	}
	bad := q[2]
	bad.PlanSHA = "foreign"
	bad.AvailableAt = 100
	got, e := C009Evaluate(p, append(append([]C009Receipt(nil), q...), bad))
	if e != nil || !reflect.DeepEqual(r, got) {
		t.Fatal(got, e)
	}
}
func TestC009RejectAndBound(t *testing.T) {
	p, q := c009Fixture()
	for _, bad := range []C009Receipt{q[0], {q[0].PlanSHA, "BAD", 10, 10, 100, 0}, {q[0].PlanSHA, "SPOT_EXIT", 10, 10, 100, 0}, {q[0].PlanSHA, "SPOT_EXIT", 30, 29, 100, 0}, {q[0].PlanSHA, "SPOT_EXIT", 30, 30, 1000001, 0}, {q[0].PlanSHA, "SPOT_EXIT", 30, 30, 100, 1}} {
		if _, e := C009Evaluate(p, append(append([]C009Receipt(nil), q[:1]...), bad)); e == nil {
			t.Fatal(bad)
		}
	}
	p.FundingAt = []int64{20, 20}
	if _, e := C009Evaluate(p, nil); e == nil {
		t.Fatal("duplicate settlement")
	}
	p.FundingAt = []int64{p.End}
	if _, e := C009Evaluate(p, nil); e == nil {
		t.Fatal("exit-time funding ambiguous")
	}
	p, _ = c009Fixture()
	p.FeePPM = 1000001
	if _, e := C009Evaluate(p, nil); e == nil {
		t.Fatal("fee budget")
	}
}
