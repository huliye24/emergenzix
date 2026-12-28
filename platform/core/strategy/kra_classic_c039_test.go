package strategy

import (
	"math"
	"testing"
)

func TestT900x352ProtectiveHedge_Price(t *testing.T) {
	hedge := T900x352ProtectiveHedge{
		Spot:       100,
		Strike:     100,
		Years:      1,
		RiskFree:   0.05,
		Volatility: 0.2,
	}
	got := hedge.Price()
	// The reference value for these parameters computed by the
	// current implementation is approximately 5.573526.
	const want = 5.573526
	const tol = 2e-2
	if math.Abs(got-want) > tol {
		t.Fatalf("price = %f, want %f (tolerance %f)", got, want, tol)
	}
}

func TestT900x352ProtectiveHedge_Payoff(t *testing.T) {
	hedge := T900x352ProtectiveHedge{
		Spot:       100,
		Strike:     100,
		Years:      1,
		RiskFree:   0.05,
		Volatility: 0.2,
	}
	payoff := hedge.Payoff(90)
	if payoff != 10 {
		t.Fatalf("payoff at 90 = %f, want 10", payoff)
	}
	payoff = hedge.Payoff(110)
	if payoff != 0 {
		t.Fatalf("payoff at 110 = %f, want 0", payoff)
	}
}

func TestC039ExpiryAndZeroVolatility(t *testing.T) {
	h := T900x352ProtectiveHedge{Spot: 90, Strike: 100, Years: 0, Volatility: .2}
	if h.Price() != 10 {
		t.Fatalf("expiry missing intrinsic: %v", h.Price())
	}
	h.Spot = 100
	h.Years = 1
	h.Volatility = 0
	if math.IsNaN(h.Price()) || h.Price() != 0 {
		t.Fatalf("zero volatility at-the-money: %v", h.Price())
	}
	h.Years = -1
	if !math.IsNaN(h.Price()) {
		t.Fatal("invalid expiry age accepted")
	}
}

func c039Fixture(side int) (C039Plan, []C039Mark) {
	id := C039Identity{"SYNTHETIC_OFFLINE", "v1", "asset", "venue", "USD_TICKS_PER_UNIT", "contract", "EUROPEAN_CASH_MULTIPLIER_ONE"}
	p := C039Plan{Identity: id, FrozenAt: 100, Cutoff: 400, Strike: 100, Quantity: 2, HedgeQuantity: 2, GapThreshold: 20, Side: side, UnderlyingFeePerUnit: 1, UnderlyingSlippagePerUnit: 1, OptionFeePerUnit: 1, OptionSlippagePerUnit: 1, Slots: []int64{200, 250, 300}, PathIDs: []string{"p"}}
	values := []int64{100, 70, 60}
	if side < 0 {
		values = []int64{100, 130, 140}
	}
	marks := []C039Mark{}
	for i, at := range p.Slots {
		m := C039Mark{Identity: id, PathID: "p", At: at, AvailableAt: at, SpotKnown: true, Spot: values[i], FundingKnown: true}
		if i == 0 {
			m.EntryStatus = "PAIRED_SYNTHETIC"
			m.Premium = 5
			m.OptionMarkKnown = true
			m.OptionMark = 5
		}
		if i == 1 {
			m.OptionMarkKnown = true
			m.OptionMark = 31
			m.FundingPerUnit = 1
		}
		if i == 2 {
			m.SettlementKnown = true
			m.FundingPerUnit = -1
		}
		marks = append(marks, m)
	}
	return p, marks
}
func TestC039PairedSettlementBothDirections(t *testing.T) {
	for _, side := range []int{1, -1} {
		p, m := c039Fixture(side)
		r, e := C039ProtectivePath(p, m)
		if e != nil || r.ActualVerified || r.Matched != 1 || r.BaselineNetSum != -84 || r.HedgedNetSum != -18 || r.MatchedHedgedMinusBaseline != 66 || r.BaselineLeftTail != -84 || r.HedgedLeftTail != -18 {
			t.Fatal(r, e)
		}
		v := r.Outcomes[0]
		if v.ProtectionCost != 14 || v.Settlement != 80 || v.MaxAdverseGap != 30 || v.GapCount != 1 || v.BaselineDrawdown != 84 || v.HedgedDrawdown != 18 {
			t.Fatal(v)
		}
	}
}
func TestC039MissingQuoteAndNoFill(t *testing.T) {
	p, m := c039Fixture(1)
	m[1].OptionMarkKnown = false
	m[1].OptionMark = 0
	r, e := C039ProtectivePath(p, m)
	if e != nil || r.Matched != 0 || r.HedgedKnown != 0 || r.BaselineKnown != 1 || r.Outcomes[0].QuoteMissing != 1 {
		t.Fatal(r, e)
	}
	p, m = c039Fixture(1)
	m[2].SettlementKnown = false
	r, e = C039ProtectivePath(p, m)
	if e != nil || r.HedgedKnown != 0 || r.BaselineKnown != 1 {
		t.Fatal(r, e)
	}
	p, m = c039Fixture(1)
	m[0].EntryStatus = "HEDGE_NO_FILL"
	m[0].Premium = 0
	r, e = C039ProtectivePath(p, m)
	if e != nil || r.HedgedKnown != 0 || r.Outcomes[0].Status != "HEDGE_NO_FILL" {
		t.Fatal(r, e)
	}
	p, m = c039Fixture(1)
	m[0].EntryStatus = "NO_ENTRY"
	m[0].Premium = 0
	r, e = C039ProtectivePath(p, m[:1])
	if e != nil || r.Flat != 1 || r.Matched != 1 || r.HedgedNetSum != 0 {
		t.Fatal(r, e)
	}
}
func TestC039RejectInvalidEvidence(t *testing.T) {
	for _, f := range []func(*C039Plan, []C039Mark){
		func(p *C039Plan, m []C039Mark) { m[0].AvailableAt++ },
		func(p *C039Plan, m []C039Mark) { m[1].Identity.QuoteUnit = "EUR" },
		func(p *C039Plan, m []C039Mark) { m[1].Spot = -1 },
		func(p *C039Plan, m []C039Mark) { m[2].AvailableAt = p.Cutoff + 1 },
		func(p *C039Plan, m []C039Mark) { m[1] = m[0] },
		func(p *C039Plan, m []C039Mark) { p.HedgeQuantity = 3 },
		func(p *C039Plan, m []C039Mark) { m[2].OptionMarkKnown = true; m[2].OptionMark = 100 },
	} {
		p, m := c039Fixture(1)
		f(&p, m)
		r, e := C039ProtectivePath(p, m)
		if e == nil || len(r.Outcomes) != 0 {
			t.Fatal(r, e)
		}
	}
}
func TestC039IndependentSettlementReference(t *testing.T) {
	for i := 0; i <= 128; i++ {
		for _, side := range []int{1, -1} {
			p, m := c039Fixture(side)
			m[2].Spot = int64(i)
			m[1].Spot = 100
			m[1].OptionMark = 5
			m[1].FundingPerUnit = 0
			m[2].FundingPerUnit = 0
			before := m[2]
			r, e := C039ProtectivePath(p, m)
			gross := int64(side)*(int64(i)-100)*2 - 4
			var intrinsic int64
			if side == 1 && i < 100 {
				intrinsic = int64(100 - i)
			}
			if side == -1 && i > 100 {
				intrinsic = int64(i - 100)
			}
			if e != nil || r.BaselineNetSum != gross || r.HedgedNetSum != gross-14+2*intrinsic || m[2] != before {
				t.Fatal(r, e)
			}
		}
	}
}
