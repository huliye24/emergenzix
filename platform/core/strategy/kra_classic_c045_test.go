package strategy

import (
	"math"
	"reflect"
	"testing"
)

func TestT900x358LegacyFinite(t *testing.T) {
	if T900x358DetectReversal([]float64{.1, math.NaN(), .08, .09}, 3) || T900x358IsFundingRateCongested(math.Inf(1)) {
		t.Fatal("nonfinite legacy evidence accepted")
	}
}
func c045fixture() (C045Plan, []C045Price, []C045Rate, []C045FundingCash) {
	id := C045Identity{"SYNTHETIC_OFFLINE", "BTCUSD", "fixture", "quote", "rate", "cash", "v1", "TICK", "ATOM", "PPM_PER_SETTLEMENT"}
	p := C045Plan{id, 1, 10, 20, 30, 40, 50, 5, "LONG"}
	return p, []C045Price{{id, 10, 11, 100}, {id, 20, 21, 110}, {id, 30, 31, 102}}, []C045Rate{{id, 20, 22, 70}}, []C045FundingCash{{id, 20, 23, -3, "LONG", "r1"}}
}
func TestC045Hypothesis(t *testing.T) {
	p, m, f, c := c045fixture()
	before := append([]C045Price(nil), m...)
	r, e := C045Audit(p, m, f, c)
	if e != nil || r.Outcome != "PRICE_DIRECTION_REVERSED" || r.Crowding != "POSITIVE_RATE_PROXY" || r.FundingCashAtoms != -3 || r.FundingCashStatus != "SUPPLIED_SYNTHETIC_SETTLEMENT" || r.EconomicOutcomeKnown || r.ActualVerified || !reflect.DeepEqual(m, before) {
		t.Fatal(r, e)
	}
	m[2].PriceTicks = 120
	r, e = C045Audit(p, m, f, nil)
	if e != nil || r.Outcome != "TREND_CONTINUED" || r.FundingCashStatus != "UNKNOWN" {
		t.Fatal(r, e)
	}
	m[2].PriceTicks = 109
	r, e = C045Audit(p, m, f, c)
	if e != nil || r.Outcome != "NO_MATERIAL_REVERSAL" {
		t.Fatal(r, e)
	}
	m[0].PriceTicks = 120
	m[2].PriceTicks = 118
	f[0].RatePPM = -70
	p.PositionSide = "SHORT"
	c[0].PositionSide = "SHORT"
	c[0].CashAtoms = -4
	r, e = C045Audit(p, m, f, c)
	if e != nil || r.Outcome != "PRICE_DIRECTION_REVERSED" || r.Crowding != "NEGATIVE_RATE_PROXY" || r.FundingCashAtoms != -4 {
		t.Fatal(r, e)
	}
	f[0].RatePPM = -49
	r, e = C045Audit(p, m, f, c)
	if e != nil || r.Outcome != "NO_CROWDING_PROXY" {
		t.Fatal(r, e)
	}
}
func TestC045PIT(t *testing.T) {
	p, m, f, c := c045fixture()
	p.Cutoff = 25
	r, e := C045Audit(p, m, f, c)
	if e != nil || r.Outcome != "UNKNOWN" || r.ObservedPrices != 2 || r.ObservedRates != 1 {
		t.Fatal(r, e)
	}
	m[2].PriceTicks = -1
	v, e := C045Audit(p, m, f, c)
	if e != nil || !reflect.DeepEqual(v, r) {
		t.Fatal(v, e)
	}
	p.Cutoff = 40
	r, e = C045Audit(p, m[:2], nil, nil)
	if e != nil || r.Outcome != "UNKNOWN" || r.ObservedRates != 0 || r.Crowding != "UNKNOWN" {
		t.Fatal(r, e)
	}
}
func TestC045Invalid(t *testing.T) {
	for _, f := range []func(*C045Plan, []C045Price, []C045Rate, []C045FundingCash){func(p *C045Plan, _ []C045Price, _ []C045Rate, _ []C045FundingCash) { p.FrozenAt = p.PreAt }, func(_ *C045Plan, m []C045Price, _ []C045Rate, _ []C045FundingCash) { m[1] = m[0] }, func(_ *C045Plan, m []C045Price, _ []C045Rate, _ []C045FundingCash) { m[0].AvailableAt = 9 }, func(_ *C045Plan, m []C045Price, _ []C045Rate, _ []C045FundingCash) {
		m[1].Identity.DatasetVersion = "other"
	}, func(_ *C045Plan, _ []C045Price, f []C045Rate, _ []C045FundingCash) { f[0].RatePPM = 1000001 }, func(_ *C045Plan, _ []C045Price, _ []C045Rate, c []C045FundingCash) { c[0].PositionSide = "SHORT" }} {
		p, m, r, c := c045fixture()
		f(&p, m, r, c)
		if q, e := C045Audit(p, m, r, c); e == nil || q.Status != "INVALID" {
			t.Fatal(q, e)
		}
	}
}

func TestC045LateProxyCannotPredict(t *testing.T) {
	p, m, f, c := c045fixture()
	f[0].AvailableAt = p.PostAt
	r, e := C045Audit(p, m, f, c)
	if e != nil || r.Outcome != "UNKNOWN" || r.ProxyKnownAt != p.PostAt || r.OutcomeKnownAt != 0 {
		t.Fatal(r, e)
	}
}

func TestT900x358FundingRateThreshold(t *testing.T) {
	if T900x358FundingRateThreshold() != 0.05 {
		t.Fatalf("expected 0.05, got %v", T900x358FundingRateThreshold())
	}
}

func TestT900x358IsFundingRateCongested(t *testing.T) {
	if !T900x358IsFundingRateCongested(0.06) {
		t.Fatalf("expected rate 0.06 to be congested")
	}
	if T900x358IsFundingRateCongested(0.04) {
		t.Fatalf("expected rate 0.04 to be not congested")
	}
}

func TestT900x358DetectReversal(t *testing.T) {
	revRates := []float64{0.10, 0.09, 0.08, 0.07, 0.08}
	if !T900x358DetectReversal(revRates, 3) {
		t.Fatalf("expected reversal detection to succeed")
	}

	norevRates := []float64{0.10, 0.09, 0.08, 0.07, 0.06}
	if T900x358DetectReversal(norevRates, 3) {
		t.Fatalf("expected no reversal detection")
	}

	// insufficient data
	insufficient := []float64{0.12, 0.10, 0.08}
	if T900x358DetectReversal(insufficient, 3) {
		t.Fatalf("expected false due to insufficient data")
	}
}

func TestC045ReviewerUnits(t *testing.T) {
	for _, mutate := range []func(*C045Identity){func(i *C045Identity) { i.PriceUnit = "SECONDS" }, func(i *C045Identity) { i.CashUnit = "SECONDS" }} {
		p, m, f, c := c045fixture()
		mutate(&p.Identity)
		for j := range m {
			m[j].Identity = p.Identity
		}
		f[0].Identity = p.Identity
		c[0].Identity = p.Identity
		if r, e := C045Audit(p, m, f, c); e == nil || r.Status != "INVALID" {
			t.Error("invalid dimension accepted", r, e)
		}
	}
}

func TestC045ReviewerCashIndependence(t *testing.T) {
	p, m, f, c := c045fixture()
	c[0].CashAtoms = 7
	r, e := C045Audit(p, m, f, c)
	if e != nil || r.FundingCashAtoms != 7 || r.CashKnownAt != 23 || r.RateKnownAt != 22 || !r.PreMoveKnown || !r.PostMoveKnown {
		t.Fatal(r, e)
	}
	r, e = C045Audit(p, m[:1], nil, c)
	if e != nil || r.FundingCashAtoms != 7 || r.FundingCashStatus != "SUPPLIED_SYNTHETIC_SETTLEMENT" || r.ProxyKnownAt != 0 || r.RateKnownAt != 0 || r.PreMoveKnown || r.PostMoveKnown {
		t.Fatal(r, e)
	}
	c[0].CashAtoms = 0
	r, e = C045Audit(p, m, nil, c)
	if e != nil || r.ObservedCash != 1 || r.FundingCashAtoms != 0 {
		t.Fatal(r, e)
	}
}
