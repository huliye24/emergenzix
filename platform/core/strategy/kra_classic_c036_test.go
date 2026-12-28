package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"reflect"
	"testing"
)

func c036Fixture() (C036Plan, []C036Event) {
	id := C036Identity{"SYNTHETIC_OFFLINE", "d1", "BTC", "BTCUSDT", "sim-spot", "sim-future", "spot-src", "fut-src", "QUOTE_ATOMS_PER_BASE_UNIT", "USD", "receipt", "LINEAR_DATED_CASH_UNIT_MULTIPLIER_ONE", "FUTURE_MINUS_SPOT_OVER_SPOT"}
	p := C036Plan{Identity: id, FrozenAt: 1, Cutoff: 100, OpenAt: 10, MaxQuoteAgeMS: 1, Quantity: 2, SpotSide: 1, Contracts: []C036Contract{{"F1", 30}, {"F2", 50}}, RollAt: []int64{20}}
	q := func(ins string, at, price int64) C036Quote { return C036Quote{ins, at, at, price, true} }
	l := func(role, ins, status string, at, price int64) C036Leg {
		return C036Leg{role, ins, status, at, at, 2, price, 1, 1}
	}
	r := []C036Event{
		{Identity: id, At: 10, SpotQuote: q(id.SpotInstrument, 10, 100), NewQuote: q("F1", 10, 110), Spot: l("SPOT_OPEN", id.SpotInstrument, C036Filled, 10, 100), OpenFuture: l("FUTURE_OPEN", "F1", C036Filled, 10, 110)},
		{Identity: id, At: 20, SpotQuote: q(id.SpotInstrument, 20, 105), OldQuote: q("F1", 20, 106), NewQuote: q("F2", 20, 115), CloseFuture: l("FUTURE_CLOSE", "F1", C036Filled, 20, 106), OpenFuture: l("FUTURE_OPEN", "F2", C036Filled, 20, 115), Carry: C036Carry{true, 20, 1}},
		{Identity: id, At: 50, SpotQuote: q(id.SpotInstrument, 50, 108), OldQuote: q("F2", 50, 109), Spot: l("SPOT_CLOSE", id.SpotInstrument, C036Filled, 50, 108), CloseFuture: l("FUTURE_SETTLEMENT", "F2", C036Settled, 50, 109), Carry: C036Carry{true, 50, 1}},
	}
	return p, r
}
func TestC036RollSettlementReference(t *testing.T) {
	p, r := c036Fixture()
	before := append([]C036Event(nil), r...)
	q, e := C036BasisStudy(p, r)
	// gross 16 spot +8 first futures +12 final futures =36; 6 legs*2 units*2 costs=24, carry4 ->8.
	if e != nil || !q.Complete || q.Net != 8 || q.Gross != 36 || q.Fees != 12 || q.Slippage != 12 || q.Carry != 4 || q.SpotOpenQty != 0 || len(q.Futures) != 0 || q.Events[0].NewBasis.FutureMinusSpotTicks != 10 || q.Events[0].NewBasis.RelativeDenominator != 100 || q.Events[1].OldBasis.FutureMinusSpotTicks != 1 || q.Events[2].OldBasis.FutureMinusSpotTicks != 1 || !q.MarkDrawdownKnown || !reflect.DeepEqual(before, r) {
		t.Fatal(q, e)
	}
	r[0], r[2] = r[2], r[0]
	again, e := C036BasisStudy(p, r)
	if e != nil || !reflect.DeepEqual(q, again) {
		t.Fatal(q, again, e)
	}
	p, r = c036Fixture()
	p.SpotSide = -1
	q, e = C036BasisStudy(p, r)
	if e != nil || q.Net != -64 || !q.Complete {
		t.Fatal(q, e)
	}
}
func TestC036PartialUnknownNoRiskFree(t *testing.T) {
	p, r := c036Fixture()
	r[1].OpenFuture = C036Leg{Role: "FUTURE_OPEN", Instrument: "F2", Status: C036NoFill, At: 20, AvailableAt: 20}
	q, e := C036BasisStudy(p, r)
	if e != nil || q.Complete || q.NoFillLegs != 1 || q.SpotOpenQty != 2 || len(q.Futures) != 0 || q.Unexamined != 1 || !q.ExposureAtPrefixKnown {
		t.Fatal(q, e)
	}
	p, r = c036Fixture()
	r[0].OpenFuture = C036Leg{}
	q, e = C036BasisStudy(p, r)
	if e != nil || q.Complete || q.UnknownLegs != 1 || q.ExposureAtPrefixKnown || q.SpotOpenQty != 2 {
		t.Fatal(q, e)
	}
	p, r = c036Fixture()
	r[1].CloseFuture.Quantity = 1
	q, e = C036BasisStudy(p, r)
	if e != nil || q.Complete || q.PartialLegs != 1 || len(q.Futures) != 2 || q.Futures[0].Quantity != 1 || q.Futures[1].Quantity != 2 {
		t.Fatal(q, e)
	}
	p, r = c036Fixture()
	r[0].Spot = C036Leg{Role: "SPOT_OPEN", Instrument: p.Identity.SpotInstrument, Status: C036NoFill, At: 10, AvailableAt: 10}
	r[0].OpenFuture = C036Leg{Role: "FUTURE_OPEN", Instrument: "F1", Status: C036NoFill, At: 10, AvailableAt: 10}
	q, e = C036BasisStudy(p, r[:1])
	if e != nil || !q.FlatNoEntry || !q.Complete || q.Net != 0 {
		t.Fatal(q, e)
	}
	p, r = c036Fixture()
	r[1].Carry = C036Carry{}
	q, e = C036BasisStudy(p, r)
	if e != nil || q.Complete || q.MissingCarry != 1 {
		t.Fatal(q, e)
	}
	p, r = c036Fixture()
	r[1].NewQuote.AvailableAt = 21
	r[1].NewQuote.Price = -1
	q, e = C036BasisStudy(p, r)
	if e != nil || !q.Complete || q.MarkDrawdownKnown || q.Events[1].NewBasis.Known {
		t.Fatal(q, e)
	}
	p, r = c036Fixture()
	r[1].NewQuote.ObservedAt = 19
	q, e = C036BasisStudy(p, r)
	if e != nil || !q.Complete || q.MarkDrawdownKnown || q.Events[1].NewBasis.Known {
		t.Fatal(q, e)
	}
}
func TestC036InvalidAndLegacy(t *testing.T) {
	if s := (&T900x348KRAClassicC036{}); s.ID() != "C036" || s.Version() != 1 || len(s.OnBar(Context{}, domain.Bar{})) != 0 {
		t.Fatal("legacy registry boundary")
	}
	for name, f := range map[string]func(*C036Plan, []C036Event){"roll at expiry": func(p *C036Plan, r []C036Event) { p.RollAt[0] = p.Contracts[0].ExpiryAt }, "wrong settlement": func(p *C036Plan, r []C036Event) { r[2].CloseFuture.Status = C036Filled }, "bad cost": func(p *C036Plan, r []C036Event) { r[0].Spot.FeePerUnit = -1 }, "wrong contract": func(p *C036Plan, r []C036Event) { r[1].OpenFuture.Instrument = "F1" }, "wrong venue": func(p *C036Plan, r []C036Event) { r[0].Identity.SpotVenue = "other" }, "early fill receipt": func(p *C036Plan, r []C036Event) { r[0].Spot.AvailableAt-- }, "duplicate": func(p *C036Plan, r []C036Event) { r[1] = r[0] }, "overqty": func(p *C036Plan, r []C036Event) { r[1].CloseFuture.Quantity = 3 }, "perpetual": func(p *C036Plan, r []C036Event) { p.Identity.SettlementModel = "PERPETUAL" }} {
		t.Run(name, func(t *testing.T) {
			p, r := c036Fixture()
			f(&p, r)
			q, e := C036BasisStudy(p, r)
			if e == nil || q.ExpectedEvents != 0 {
				t.Fatal(q, e)
			}
		})
	}
}

func c036CohortFixture() (C036CohortPlan, []C036CohortRow) {
	p, r := c036Fixture()
	cp := C036CohortPlan{Identity: p.Identity, FrozenAt: p.FrozenAt, Cutoff: 200, Quantity: p.Quantity, SpotSide: p.SpotSide, BaselineID: "flat-v1", BaselineMode: "FLAT"}
	var rr []C036CohortRow
	for i := 0; i < 3; i++ {
		plan := p
		plan.Cutoff = cp.Cutoff
		plan.Contracts = append([]C036Contract(nil), p.Contracts...)
		plan.RollAt = append([]int64(nil), p.RollAt...)
		shift := int64(50 * i)
		id := []string{"p1", "p2", "p3"}[i]
		renamed := map[string]string{}
		plan.OpenAt += shift
		for j := range plan.Contracts {
			old := plan.Contracts[j].ID
			plan.Contracts[j].ID = old + "-" + id
			renamed[old] = plan.Contracts[j].ID
			plan.Contracts[j].ExpiryAt += shift
		}
		for j := range plan.RollAt {
			plan.RollAt[j] += shift
		}
		cp.Paths = append(cp.Paths, C036CohortPath{id, plan})
		events := append([]C036Event(nil), r...)
		for j := range events {
			v := &events[j]
			v.At += shift
			for _, q := range []*C036Quote{&v.SpotQuote, &v.OldQuote, &v.NewQuote} {
				if q.Known {
					if value, ok := renamed[q.Instrument]; ok {
						q.Instrument = value
					}
					q.ObservedAt += shift
					q.AvailableAt += shift
				}
			}
			for _, l := range []*C036Leg{&v.Spot, &v.CloseFuture, &v.OpenFuture} {
				if l.Status != "" {
					if value, ok := renamed[l.Instrument]; ok {
						l.Instrument = value
					}
					l.At += shift
					l.AvailableAt += shift
				}
			}
			if v.Carry.Known {
				v.Carry.AvailableAt += shift
			}
		}
		if i == 1 {
			events[2].Spot.Price = 98
		} // -20 vs first path, net -12
		rr = append(rr, C036CohortRow{PathID: id, Events: events})
	}
	return cp, rr
}
func TestC036CohortPairedTailAndCheckpoints(t *testing.T) {
	p, r := c036CohortFixture()
	before := append([]C036CohortRow(nil), r...)
	q, e := C036CompareCohort(p, r)
	if e != nil || !q.FullPaired || q.Paired != 3 || q.Candidate.FullNet != 4 || q.Candidate.KnownWorst != -12 || q.Candidate.KnownTailCount != 1 || q.Candidate.KnownTailSum != -12 || q.Candidate.FullCheckpointDrawdown != 12 || q.Candidate.Negative != 1 || q.Baseline.FullNet != 0 || q.MatchedDelta != 4 || q.MatchedWorstDelta != -12 || q.MatchedTailSum != -12 || !reflect.DeepEqual(before, r) {
		t.Fatal(q, e)
	}
	r[0], r[2] = r[2], r[0]
	again, e := C036CompareCohort(p, r)
	if e != nil || !reflect.DeepEqual(q, again) {
		t.Fatal(q, again, e)
	}
}
func TestC036CohortMissingAndCallerBaseline(t *testing.T) {
	p, r := c036CohortFixture()
	r[1].Events[1].OpenFuture = C036Leg{Role: "FUTURE_OPEN", Instrument: p.Paths[1].Plan.Contracts[1].ID, Status: C036NoFill, At: 70, AvailableAt: 70}
	q, e := C036CompareCohort(p, r[:2])
	if e != nil || q.FullPaired || q.Paired != 1 || q.Unmatched != 2 || q.Candidate.Failed != 1 || q.Candidate.Unknown != 2 || q.Candidate.FullKnown || q.Candidate.KnownTailSum != 8 || !q.Baseline.FullKnown || q.Missing != 1 {
		t.Fatal(q, e)
	}
	p, r = c036CohortFixture()
	p.BaselineMode = "CALLER_CLOSED_SYNTHETIC"
	p.BaselineID = "caller-v1"
	for i := range r {
		v := p.Paths[i].Plan
		r[i].Baseline = C036BaselineReceipt{Identity: p.Identity, PathID: r[i].PathID, ModelID: p.BaselineID, EvidenceID: r[i].PathID + "receipt", Status: "SYNTHETIC_CLOSED", OpenAt: v.OpenAt, EndAt: v.Contracts[len(v.Contracts)-1].ExpiryAt, AvailableAt: v.Contracts[len(v.Contracts)-1].ExpiryAt, Quantity: p.Quantity, Gross: 5, Fee: 1, Slippage: 1, Carry: 1}
	}
	q, e = C036CompareCohort(p, r)
	if e != nil || !q.FullPaired || q.Baseline.FullNet != 6 || q.MatchedDelta != -2 || q.MatchedWorstDelta != -14 {
		t.Fatal(q, e)
	}
	r[1].Baseline.AvailableAt = p.Cutoff + 1
	r[1].Baseline.Status = "malformed future"
	r[1].Baseline.Fee = -9
	q, e = C036CompareCohort(p, r)
	if e != nil || q.FullPaired || q.Paired != 2 || q.MatchedDelta != 12 || q.Baseline.Unknown != 1 {
		t.Fatal(q, e)
	}
	r[1].Baseline.AvailableAt = p.Cutoff
	if q, e = C036CompareCohort(p, r); e == nil {
		t.Fatal("visible malformed baseline", q)
	}
}
func TestC036CohortEnvelope(t *testing.T) {
	for name, f := range map[string]func(*C036CohortPlan, []C036CohortRow){"overlap": func(p *C036CohortPlan, r []C036CohortRow) { p.Paths[1].Plan.OpenAt = 20 }, "duplicate path": func(p *C036CohortPlan, r []C036CohortRow) { p.Paths[1].ID = p.Paths[0].ID }, "wrong units": func(p *C036CohortPlan, r []C036CohortRow) { p.Paths[1].Plan.Quantity++ }, "wrong path": func(p *C036CohortPlan, r []C036CohortRow) { r[0].PathID = "extra" }, "flat hidden baseline": func(p *C036CohortPlan, r []C036CohortRow) { r[0].Baseline.Gross = 10 }, "duplicate row": func(p *C036CohortPlan, r []C036CohortRow) { r[1] = r[0] }} {
		t.Run(name, func(t *testing.T) {
			p, r := c036CohortFixture()
			f(&p, r)
			q, e := C036CompareCohort(p, r)
			if e == nil || q.Expected != 0 {
				t.Fatal(q, e)
			}
		})
	}
}

func TestC036ReviewerContractExpiryAndStrictFreeze(t *testing.T) {
	p, _ := c036CohortFixture()
	p.Paths[1].Plan.Contracts[0].ID = p.Paths[0].Plan.Contracts[0].ID
	if q, e := C036CompareCohort(p, nil); e == nil {
		t.Errorf("same contract ID with different expiry accepted: %+v", q)
	}
	one, _ := c036Fixture()
	one.FrozenAt = one.OpenAt
	if q, e := C036BasisStudy(one, nil); e == nil {
		t.Errorf("freeze at open accepted: %+v", q)
	}
	p, _ = c036CohortFixture()
	p.FrozenAt = p.Paths[0].Plan.OpenAt
	for i := range p.Paths {
		p.Paths[i].Plan.FrozenAt = p.FrozenAt
	}
	if q, e := C036CompareCohort(p, nil); e == nil {
		t.Errorf("cohort freeze at first open accepted: %+v", q)
	}
}
