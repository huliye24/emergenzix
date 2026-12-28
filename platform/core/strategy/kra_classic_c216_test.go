package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"reflect"
	"strings"
	"testing"
)

func TestC216OfflineComparisonEntryPoint(t *testing.T) {
	if _, e := C216Compare(C216Plan{}, nil); e == nil {
		t.Fatal("invalid plan accepted")
	}
	if d := (&KRAClassicC216{}).OnBar(Context{}, domain.Bar{}); len(d) != 0 {
		t.Fatal(d)
	}
}
func c216Fixture() (C216Plan, []C216Trial) {
	p := C216Plan{Partition: "SYNTHETIC", DatasetSHA: strings.Repeat("a", 64), SourceSHA: strings.Repeat("b", 64), Underlying: "SYNTH", MoneyUnit: "QUOTE_TICKS", RuleVersion: "baseline-v1", FillConvention: "SYNTHETIC_LONG_OPTION_PREMIUM_CASH_SETTLEMENT", FrozenAt: 1, Cutoff: 500, Step: 10, FeePerContract: 1, SlippagePerContract: 1, RiskBudget: 25, MaxQty: 10, Seed: 7, Slots: 3, Specs: []C216Spec{{"call", "opt1", "CALL", "EUROPEAN_CASH_LONG", 100, 130, 100, 2}, {"put", "opt2", "PUT", "EUROPEAN_CASH_LONG", 200, 230, 100, 2}}}
	var ts []C216Trial
	for i, s := range p.Specs {
		t := C216Trial{Spec: s, DatasetSHA: p.DatasetSHA, SourceSHA: p.SourceSHA, Underlying: p.Underlying, MoneyUnit: p.MoneyUnit, RuleVersion: p.RuleVersion, SettlementKnown: true, SettlementAt: s.Expiry, SettlementAvailableAt: s.Expiry + 1, UnderlyingSettlementTicks: 110}
		for j, v := range []int64{4, 2, 5} {
			at := s.Start + int64(j)*p.Step
			t.Quotes = append(t.Quotes, C216Quote{at, at, v, 5, true, true, true, true})
		}
		if i == 1 {
			t.UnderlyingSettlementTicks = 105
		}
		ts = append(ts, t)
	}
	return p, ts
}
func TestC216CallPutSameWorldCostsAndRisk(t *testing.T) {
	p, ts := c216Fixture()
	r, e := C216Compare(p, ts)
	// call gross (10-4)*2=12, net10. put OTM gross -8, net -10.
	// fixed risk per contract max(4,5)*2+2=12, qty2 each.
	if e != nil || !r.PairedComplete || !r.Hold.Complete || r.Hold.NetTicks != 0 || r.Hold.Loss != 1 || r.Hold.WorstTicks != -10 || r.Hold.TailSumTicks != -10 || r.FixedRisk.NetTicks != 0 || r.Trials[0].FixedRisk.Qty != 2 || r.Trials[0].FixedRisk.NetTicks != 20 || r.Trials[1].FixedRisk.NetTicks != -20 || r.Trials[0].Hold.MarkPathDrawdownTicks != 6 || r.Trials[1].Hold.MarkPathDrawdownTicks != 10 || r.Candidate.Complete || r.Candidate.Unknown != 2 {
		t.Fatal(r, e)
	}
	for i, s := range p.Specs {
		v := ts[i].Quotes[c216Choice(p.Seed, s.ID, p.Slots)]
		payoff := int64(0)
		if i == 0 {
			payoff = 10
		}
		want := (payoff-v.PremiumTicks)*2 - 2
		if r.Trials[i].Random.EntryAt != v.At || r.Trials[i].Random.NetTicks != want {
			t.Fatal(i, r.Trials[i].Random, want)
		}
	}
	before := append([]C216Quote(nil), ts[0].Quotes...)
	rev := []C216Trial{ts[1], ts[0]}
	r2, e := C216Compare(p, rev)
	if e != nil || !reflect.DeepEqual(r, r2) || !reflect.DeepEqual(before, ts[0].Quotes) {
		t.Fatal(r2, e)
	}
}
func TestC216MissingMarkRandomNoFillAndSettlement(t *testing.T) {
	p, ts := c216Fixture()
	idx := c216Choice(p.Seed, p.Specs[0].ID, p.Slots)
	at := ts[0].Quotes[idx].At
	ts[0].Quotes[idx] = C216Quote{At: at}
	r, e := C216Compare(p, ts)
	if e != nil || r.Trials[0].Random.Status != "UNKNOWN" || r.PairedComplete {
		t.Fatal(r, e)
	}
	// A mark after hold entry may be absent: terminal net still known, drawdown not.
	p, ts = c216Fixture()
	ts[0].Quotes[1] = C216Quote{At: 110}
	r, e = C216Compare(p, ts)
	if e != nil || !r.Trials[0].Hold.NetKnown || r.Trials[0].Hold.DrawdownKnown || r.Hold.DrawdownComplete {
		t.Fatal(r, e)
	}
	p, ts = c216Fixture()
	ts[0].Quotes[0].FillAllowed = false
	r, e = C216Compare(p, ts)
	if e != nil || r.Trials[0].Hold.Status != "NO_FILL" || !r.Trials[0].Hold.NetKnown || r.Trials[0].Hold.NetTicks != 0 {
		t.Fatal(r, e)
	}
	p, ts = c216Fixture()
	ts[0].SettlementAvailableAt = p.Cutoff + 1
	r, e = C216Compare(p, ts)
	if e != nil || r.Trials[0].Hold.Status != "OPEN_UNKNOWN" || r.Hold.Complete {
		t.Fatal(r, e)
	}
	p, ts = c216Fixture()
	p.RiskBudget = 1
	r, e = C216Compare(p, ts)
	if e != nil || r.FixedRisk.NoTrade != 2 || r.FixedRisk.NetTicks != 0 || !r.FixedRisk.Complete {
		t.Fatal(r, e)
	}
}
func TestC216ContractValidationAndUnknownVol(t *testing.T) {
	p, ts := c216Fixture()
	ts[0].Quotes[0].VolRiskKnown = false
	ts[0].Quotes[0].VolRiskTicks = 0
	r, e := C216Compare(p, ts)
	if e != nil || r.Trials[0].FixedRisk.Status != "UNKNOWN" || !r.Trials[0].Hold.NetKnown {
		t.Fatal(r, e)
	}
	for _, mut := range []func(*C216Plan, []C216Trial){func(p *C216Plan, t []C216Trial) { p.Specs[0].SettlementRule = "PERPETUAL"; t[0].Spec = p.Specs[0] }, func(p *C216Plan, t []C216Trial) { t[0].MoneyUnit = "BTC" }, func(p *C216Plan, t []C216Trial) { t[0].Quotes[0].AvailableAt = 99 }, func(p *C216Plan, t []C216Trial) { t[0].SettlementAt-- }, func(p *C216Plan, t []C216Trial) { p.Partition = "SEALED" }, func(p *C216Plan, t []C216Trial) { t[1] = t[0] }} {
		p, t2 := c216Fixture()
		mut(&p, t2)
		if _, e := C216Compare(p, t2); e == nil {
			t.Fatal("invalid option comparison accepted")
		}
	}
}

func TestC216ReviewerDuplicateContractIdentity(t *testing.T) {
	p, ts := c216Fixture()
	// Distinct trial IDs cannot count the same contract as independent opportunities.
	second := p.Specs[0]
	second.ID = "repeated"
	p.Specs[1] = second
	ts[1] = ts[0]
	ts[1].Spec = second
	ts[1].Quotes = append([]C216Quote(nil), ts[0].Quotes...)
	ts[1].Quotes[0].PremiumTicks++
	if r, e := C216Compare(p, ts); e == nil {
		t.Error("duplicate contract accepted", r)
	}
}
func c216SameExpiry() (C216Plan, []C216Trial) {
	p, ts := c216Fixture()
	p.Specs[1].Start = p.Specs[0].Start
	p.Specs[1].Expiry = p.Specs[0].Expiry
	ts[1].Spec = p.Specs[1]
	for i := range ts[1].Quotes {
		ts[1].Quotes[i].At = ts[0].Quotes[i].At
		ts[1].Quotes[i].AvailableAt = ts[0].Quotes[i].AvailableAt
	}
	ts[1].SettlementAt = ts[0].SettlementAt
	ts[1].SettlementAvailableAt = ts[0].SettlementAvailableAt
	return p, ts
}
func TestC216ReviewerSameUnderlyingExpiry(t *testing.T) {
	p, ts := c216SameExpiry()
	if r, e := C216Compare(p, ts); e == nil {
		t.Error("conflicting same underlying settlement accepted", r)
	}
	ts[1].UnderlyingSettlementTicks = ts[0].UnderlyingSettlementTicks
	if r, e := C216Compare(p, ts); e != nil || !r.PairedComplete {
		t.Fatal("consistent call/put not accepted", r, e)
	}
	ts[1].SettlementAvailableAt++
	if r, e := C216Compare(p, ts); e == nil {
		t.Error("conflicting same source settlement availability accepted", r)
	}
	ts[1].SettlementKnown = false
	ts[1].SettlementAt = 0
	ts[1].SettlementAvailableAt = 0
	ts[1].UnderlyingSettlementTicks = 0
	if r, e := C216Compare(p, ts); e != nil || r.PairedComplete || r.Trials[1].Hold.NetKnown {
		t.Fatal("missing settlement filled from unrelated option", r, e)
	}
}
