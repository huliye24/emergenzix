package strategy

import (
	"reflect"
	"testing"
)

func c211Fixture() (C211Plan, []C211EventReceipt, []C211Mark) {
	id := C211Identity{DatasetVersion: "ds", Partition: "SYNTHETIC", Underlying: "BTC", Venue: "sim", QuoteSource: "q", OptionType: "CALL", StrikeUnit: "ticks", EventSource: "calendar", EventVersion: "v1", MatchRuleID: "frozen", StrikeTicks: 100}
	p := C211Plan{Identity: id, FrozenAt: 1, Cutoff: 100, HighIVThresholdBP: 3000, Offsets: []int64{-2, -1, 1, 2}}
	var receipts []C211EventReceipt
	var marks []C211Mark
	for i := 0; i < 2; i++ {
		anchor := int64(10 + 20*i)
		e := C211Window{ID: []string{"e1", "e2"}[i], EventRef: []string{"event1", "event2"}[i], AnchorAt: anchor, ExpiryAt: anchor + 100}
		c := C211Window{ID: []string{"c1", "c2"}[i], EventRef: []string{"control1", "control2"}[i], AnchorAt: anchor + 10, ExpiryAt: anchor + 110}
		p.Pairs = append(p.Pairs, C211PairPlan{ID: []string{"p1", "p2"}[i], Event: e, Control: c})
		receipts = append(receipts, C211EventReceipt{id, e, "EVENT_CONFIRMED", e.ID + "proof", e.AnchorAt}, C211EventReceipt{id, c, "NO_EVENT_CONFIRMED", c.ID + "proof", c.AnchorAt + 2})
		vals := [][]int64{{4000, 4000, 1000, 3000}, {3000, 3000, 2000, 3000}}
		if i == 1 {
			vals = [][]int64{{2000, 2000, 3000, 3000}, {1000, 1000, 2000, 1000}}
		}
		for j, w := range []C211Window{e, c} {
			for k, o := range p.Offsets {
				at := w.AnchorAt + o
				marks = append(marks, C211Mark{id, w, at, at, vals[j][k], true})
			}
		}
	}
	return p, receipts, marks
}
func TestC211PairedDifferenceReference(t *testing.T) {
	p, r, m := c211Fixture()
	before := append([]C211Mark(nil), m...)
	pairs := append([]C211PairPlan(nil), p.Pairs...)
	q, e := C211EventStudy(p, r, m)
	if e != nil || !q.Complete || q.MatchedPairs != 2 || q.HighIVEventPairs != 1 || q.MatchedDifferenceNumeratorBP != -4000 || q.MatchedDifferenceDenominator != 8 || q.Pairs[0].DifferenceNumeratorBP != -6000 || q.Pairs[1].DifferenceNumeratorBP != 2000 || q.Pairs[0].Event.DeltaNumeratorBP != -8000 || q.Pairs[0].Control.DeltaNumeratorBP != -2000 || q.EconomicStatus != "UNKNOWN_NO_EXECUTION_OR_PAYOFF_RECEIPTS" || !reflect.DeepEqual(before, m) || !reflect.DeepEqual(pairs, p.Pairs) {
		t.Fatal(q, e)
	}
	m[0], m[7] = m[7], m[0]
	r[0], r[3] = r[3], r[0]
	again, e := C211EventStudy(p, r, m)
	if e != nil || !reflect.DeepEqual(q, again) {
		t.Fatal(q, again, e)
	}
}
func TestC211MissingAndLate(t *testing.T) {
	p, r, m := c211Fixture()
	m = m[1:]
	m[2].AvailableAt = 101
	q, e := C211EventStudy(p, r, m)
	if e != nil || q.Complete || q.MatchedPairs != 1 || q.UnknownPairs != 1 || q.Pairs[0].Event.Missing != 1 || q.Pairs[0].Event.Late != 1 || q.Pairs[0].Matched || q.Pairs[0].Event.DeltaDenominator != 0 || q.MatchedDifferenceNumeratorBP != 2000 || q.MatchedDifferenceDenominator != 4 {
		t.Fatal(q, e)
	}
	p, r, m = c211Fixture()
	r = r[1:]
	q, e = C211EventStudy(p, r, m)
	if e != nil || q.Pairs[0].Event.EventReceiptKnown || q.Pairs[0].Matched || q.MatchedPairs != 1 {
		t.Fatal(q, e)
	}
	p, r, m = c211Fixture()
	r[1].AvailableAt = 101
	q, e = C211EventStudy(p, r, m)
	if e != nil || q.Pairs[0].Control.EventReceiptKnown || q.Pairs[0].Matched {
		t.Fatal(q, e)
	}
	p, r, m = c211Fixture()
	m[0].AvailableAt = m[0].Window.AnchorAt + 1
	q, e = C211EventStudy(p, r, m)
	if e != nil || !q.Pairs[0].Matched || q.Pairs[0].Event.HighIVKnown || q.HighIVEventPairs != 0 || q.HighIVUnknownMatchedPairs != 1 {
		t.Fatal(q, e)
	}
	p, r, m = c211Fixture()
	p.Cutoff = 5
	q, e = C211EventStudy(p, nil, nil)
	if e != nil || q.MatchedPairs != 0 || q.MatchedDifferenceDenominator != 0 || q.UnknownPairs != 2 {
		t.Fatal(q, e)
	}
}
func TestC211InvalidAndBounds(t *testing.T) {
	for name, f := range map[string]func(*C211Plan, []C211EventReceipt, []C211Mark){"overlap": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) {
		p.Pairs[0].Control.AnchorAt = 11
		p.Pairs[0].Control.ExpiryAt = 111
	}, "post expiry": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { p.Pairs[0].Event.ExpiryAt = 12 }, "wrong tenor": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { p.Pairs[0].Control.ExpiryAt++ }, "late registration": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { p.FrozenAt = 8 }, "duplicate offset": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { p.Offsets[1] = p.Offsets[0] }, "control status": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { r[1].Status = "EVENT_CONFIRMED" }, "early no event": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { r[1].AvailableAt = r[1].Window.AnchorAt }, "mixed quote source": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { m[0].Identity.QuoteSource = "another" }, "mixed time": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { m[0].AvailableAt = m[0].At - 1 }, "perpetual": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { p.Identity.OptionType = "PERPETUAL" }, "duplicate": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { m[1] = m[0] }, "missing payload": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { m[0].Known = false }, "invalid IV": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { m[0].IVBP = c211MaxIV + 1 }, "sealed": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { p.Identity.Partition = "SEALED" }, "duplicate evidence": func(p *C211Plan, r []C211EventReceipt, m []C211Mark) { r[1].EvidenceID = r[0].EvidenceID }} {
		t.Run(name, func(t *testing.T) {
			p, r, m := c211Fixture()
			f(&p, r, m)
			q, e := C211EventStudy(p, r, m)
			if e == nil || q.ExpectedPairs != 0 {
				t.Fatal(q, e)
			}
		})
	}
}
