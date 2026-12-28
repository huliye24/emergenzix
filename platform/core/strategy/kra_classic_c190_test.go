package strategy

import (
	"reflect"
	"testing"
)

func c190Fixture() (C190Plan, []C190Mark) {
	id := C190Identity{"v1", "SYNTHETIC", "BTC", "sim", "marksrc", "fixed-receipt", "atoms"}
	p := C190Plan{Identity: id, FrozenAt: 1, Cutoff: 100, Quantity: 10, PartialQuantity: 4, TakeProfitTicks: 10, TrailDistanceTicks: 5}
	path := C190Path{ID: "p1", Side: 1, EntryAt: 2, EntryPrice: 100, EntryFeePerUnit: 1, EntrySlippagePerUnit: 1, ExpectedAt: []int64{3, 4, 5, 6, 7}}
	p.Paths = []C190Path{path}
	var marks []C190Mark
	for i, price := range []int64{110, 120, 113, 105, 115} {
		at := path.ExpectedAt[i]
		marks = append(marks, C190Mark{Identity: id, PathID: path.ID, At: at, AvailableAt: at, PriceTicks: price, Known: true, FundingKnown: true, FundingPerUnit: 1, ExecutionStatus: C190Filled, FillPrice: price, FeePerUnit: 1, SlippagePerUnit: 1})
	}
	return p, marks
}
func TestC190SamePathExactReference(t *testing.T) {
	p, m := c190Fixture()
	before := append([]C190Mark(nil), m...)
	q, e := C190CompareExits(p, m)
	// Full triggers at 3, fills at 4: gross200, entry20+exit20+fund20 -> 140.
	// Partial4@120, 6@115: gross170, entry20+exit20+fund38 ->92.
	// Trail peak120, drops113 at 5, fills at 6: gross50, costs40+fund40 ->-30.
	if e != nil || q.Results[0].Net != 140 || q.Results[1].Net != 92 || q.Results[2].Net != -30 || q.Results[0].TerminalAt != 4 || q.Results[1].TerminalAt != 7 || q.Results[2].TerminalAt != 6 || q.Results[0].Unexamined != 3 || q.Results[2].MarkToMarketDrawdown <= 0 || q.Pairs[0].MatchedNetDelta != -48 || q.Pairs[1].MatchedNetDelta != -170 || !reflect.DeepEqual(m, before) {
		t.Fatal(q, e)
	}
	m[0], m[4] = m[4], m[0]
	again, e := C190CompareExits(p, m)
	if e != nil || !reflect.DeepEqual(q, again) {
		t.Fatal(q, again, e)
	}
	p, m = c190Fixture()
	p.Paths[0].Side = -1
	for i := range m {
		m[i].PriceTicks = 200 - m[i].PriceTicks
		m[i].FillPrice = 200 - m[i].FillPrice
	}
	rev, e := C190CompareExits(p, m)
	if e != nil || !reflect.DeepEqual(q, rev) {
		t.Fatal(q, rev, e)
	}
}
func TestC190MissingNoFillAndCausalBoundary(t *testing.T) {
	p, m := c190Fixture()
	m = append(m[:2], m[3:]...)
	q, e := C190CompareExits(p, m)
	if e != nil || !q.Results[0].TotalKnown || q.Results[1].TotalKnown || q.Results[2].TotalKnown || q.Pairs[0].Complete || q.Results[1].Missing != 1 {
		t.Fatal(q, e)
	}
	p, m = c190Fixture()
	m[1].ExecutionStatus = C190NoFill
	m[1].FillPrice = 0
	m[1].FeePerUnit = 0
	m[1].SlippagePerUnit = 0
	q, e = C190CompareExits(p, m)
	if e != nil || q.Results[0].TerminalAt != 5 || q.Results[0].NoFills != 1 || q.Results[0].Net != 60 {
		t.Fatal(q, e)
	}
	p, m = c190Fixture()
	m[4].ExecutionStatus = C190NoFill
	m[4].FillPrice = 0
	m[4].FeePerUnit = 0
	m[4].SlippagePerUnit = 0
	q, e = C190CompareExits(p, m)
	if e != nil || q.Results[1].Status != C190Open || q.Results[1].OpenQty != 6 || q.Results[1].TotalKnown || q.Distributions[1].Open != 1 {
		t.Fatal(q, e)
	}
	p, m = c190Fixture()
	m[0].AvailableAt = m[1].At
	q, e = C190CompareExits(p, m)
	if e != nil || q.Results[0].TotalKnown || q.Results[0].Missing != 1 {
		t.Fatal(q, e)
	}
	p, m = c190Fixture()
	m = m[:4]
	q, e = C190CompareExits(p, m)
	if e != nil || q.Results[1].TotalKnown || !q.Results[0].TotalKnown || !q.Results[2].TotalKnown {
		t.Fatal(q, e)
	}
}
func TestC190InvalidAndUnknownFunding(t *testing.T) {
	for name, f := range map[string]func(*C190Plan, []C190Mark){"cross-source": func(p *C190Plan, m []C190Mark) { m[0].Identity.MarkSource = "bad" }, "negative fee": func(p *C190Plan, m []C190Mark) { m[0].FeePerUnit = -1 }, "reverse availability": func(p *C190Plan, m []C190Mark) { m[0].AvailableAt = m[0].At - 1 }, "unknown fill payload": func(p *C190Plan, m []C190Mark) { m[0].ExecutionStatus = C190Unknown }, "duplicate mark": func(p *C190Plan, m []C190Mark) { m[1] = m[0] }, "duplicate expected": func(p *C190Plan, m []C190Mark) { p.Paths[0].ExpectedAt[1] = p.Paths[0].ExpectedAt[0] }, "zero remaining": func(p *C190Plan, m []C190Mark) { p.PartialQuantity = p.Quantity }, "oversize": func(p *C190Plan, m []C190Mark) { m[0].PriceTicks = c190MaxUnit + 1 }, "sealed": func(p *C190Plan, m []C190Mark) { p.Identity.Partition = "SEALED" }} {
		t.Run(name, func(t *testing.T) {
			p, m := c190Fixture()
			f(&p, m)
			q, e := C190CompareExits(p, m)
			if e == nil || q.ExpectedPaths != 0 {
				t.Fatal(q, e)
			}
		})
	}
	p, m := c190Fixture()
	m[0].FundingKnown = false
	m[0].FundingPerUnit = 0
	q, e := C190CompareExits(p, m)
	if e != nil || q.Results[0].TotalKnown || q.Results[0].Missing != 1 {
		t.Fatal(q, e)
	}
}

func TestC190DistributionMissingDenominator(t *testing.T) {
	p, m := c190Fixture()
	v := p.Paths[0]
	v.ID = "p2"
	p.Paths = append(p.Paths, v)
	for _, x := range m {
		y := x
		y.PathID = v.ID
		m = append(m, y)
	}
	q, e := C190CompareExits(p, m)
	if e != nil || q.Distributions[0].Expected != 2 || q.Distributions[0].KnownNetSum != 280 || q.Distributions[2].KnownNetSum != -60 || q.Distributions[2].Negative != 2 || q.Distributions[2].WorstKnownNet != -30 || !q.Distributions[2].Complete {
		t.Fatal(q, e)
	}
	m = m[:len(m)-1]
	q, e = C190CompareExits(p, m)
	if e != nil || q.Distributions[1].Expected != 2 || q.Distributions[1].Closed != 1 || q.Distributions[1].Unknown != 1 || q.Distributions[1].Complete || q.Pairs[0].Matched != 1 || q.Pairs[0].Unmatched != 1 || q.Pairs[0].Complete {
		t.Fatal(q, e)
	}
}
