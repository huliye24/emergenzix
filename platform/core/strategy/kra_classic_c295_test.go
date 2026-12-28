package strategy

import (
	"math"
	"reflect"
	"testing"
)

func c295Fixture() (C295Plan, []C295Path) {
	id := C295Identity{C295Scope, "fixture", "v1", "BTC", "synthetic", "cost-v1", "rule-v1", "BP_FIXED_SYNTHETIC_NOTIONAL"}
	p := C295Plan{Identity: id, FrozenAt: 1, Cutoff: 40, StepMillis: 1, BaselineID: "base", Rules: []C295Rule{{"base", 10, 5, 3}, {"wide", 20, 10, 3}, {"short-time", 100, 100, 1}}}
	for i := 0; i < 5; i++ {
		start := int64(2 + 5*i)
		p.Opportunities = append(p.Opportunities, C295Opportunity{string(rune('a' + i)), start, start + 3})
	}
	var paths []C295Path
	for i, o := range p.Opportunities {
		x := C295Path{Identity: id, OpportunityID: o.ID, EntryAt: o.EntryAt, EntryAvailableAt: o.EntryAt, EntryStatus: "FILLED", Direction: "LONG"}
		if i == 0 || i == 1 {
			moves := []int64{-6, 22, 2}
			if i == 1 {
				x.Direction = "SHORT"
				moves = []int64{2, -12, -25}
			}
			for j, v := range moves {
				at := o.EntryAt + int64(j+1)
				x.Marks = append(x.Marks, C295Mark{Identity: id, OpportunityID: o.ID, At: at, AvailableAt: at, Known: true, CostKnown: true, PriceMoveBP: v, FeeBP: 1, SpreadBP: 1, SlippageBP: 1, FundingBP: -1})
			}
		} else {
			x.Direction = ""
			switch i {
			case 2:
				x.EntryStatus = "NO_FILL"
			case 3:
				x.EntryStatus = "FLAT"
			case 4:
				x.EntryStatus = "FAILED"
				x.FailureCostKnown = true
				x.FailureCostBP = 2
			}
		}
		paths = append(paths, x)
	}
	return p, paths
}
func TestC295MatchedFirstTriggerAndCosts(t *testing.T) {
	p, v := c295Fixture()
	before := append([]C295Path(nil), v...)
	r, e := AuditC295(p, v)
	if e != nil || r.Status != "SYNTHETIC_COMPARISON_ONLY" || r.ActualVerified || len(r.Rules) != 3 || len(r.Pairs) != 2 || !reflect.DeepEqual(v, before) {
		t.Fatal(r, e)
	}
	b, w := r.Rules[0], r.Rules[1]
	if b.Outcomes[0].Status != "STOP" || b.Outcomes[0].GrossBP != -6 || b.Outcomes[0].NetBP != -8 ||
		w.Outcomes[0].Status != "TARGET" || w.Outcomes[0].GrossBP != 22 || w.Outcomes[0].NetBP != 20 ||
		b.Outcomes[1].GrossBP != 12 || b.Outcomes[1].ExitAt != p.Opportunities[1].EntryAt+2 ||
		w.Outcomes[1].GrossBP != 25 || b.NetSumBP != 0 || w.NetSumBP != 41 ||
		b.Negative != 2 || b.ClosedWindowDrawdownBP != 8 || b.WorstNetBP != -8 || b.TailCount != 1 || b.TailSumBP != -8 ||
		b.NoFill != 1 || b.Flat != 1 || b.Failed != 1 || r.Pairs[0].MatchedDeltaBP != 41 || !r.Pairs[0].FullKnown {
		t.Fatal(r)
	}
	if r.Rules[2].Outcomes[0].Status != "TIMEOUT" || r.Rules[2].Outcomes[0].AgeBars != 1 {
		t.Fatal(r.Rules[2])
	}
	for i, j := 0, len(v)-1; i < j; i, j = i+1, j-1 {
		v[i], v[j] = v[j], v[i]
	}
	r2, e := AuditC295(p, v)
	if e != nil || !reflect.DeepEqual(r, r2) {
		t.Fatal(r2, e)
	}
}
func TestC295MissingLateAndUnknownCosts(t *testing.T) {
	p, v := c295Fixture()
	v[0].Marks[1].AvailableAt = p.Cutoff + 1
	v[0].Marks[1].PriceMoveBP = math.MaxInt64 // late payload not consumed
	v[1].Marks[1].CostKnown = false
	v[1].Marks[1].FeeBP = 0
	v[1].Marks[1].SpreadBP = 0
	v[1].Marks[1].SlippageBP = 0
	v[1].Marks[1].FundingBP = 0
	r, e := AuditC295(p, v[:4])
	if e != nil || r.Missing != 1 || r.Status != "UNKNOWN_INCOMPLETE_COMPARISON" {
		t.Fatal(r, e)
	}
	if !r.Rules[0].Outcomes[0].NetKnown || r.Rules[0].Outcomes[1].NetKnown || !r.Rules[0].Outcomes[1].GrossKnown || r.Rules[1].Outcomes[0].Status != "UNKNOWN" || r.Rules[0].FullKnown || r.Rules[0].TailCount != 0 || r.Pairs[0].FullKnown {
		t.Fatal(r)
	}
	p, v = c295Fixture()
	v[0].Marks = v[0].Marks[1:]
	r, e = AuditC295(p, v)
	if e != nil || r.Rules[0].Outcomes[0].NetKnown || r.Rules[1].Outcomes[0].NetKnown {
		t.Fatal(r, e)
	}
}
func TestC295FixtureBoundaryAndReference(t *testing.T) {
	for seed := 0; seed < 64; seed++ {
		p, v := c295Fixture()
		for i := 0; i < 2; i++ {
			for j := range v[i].Marks {
				v[i].Marks[j].PriceMoveBP = int64((seed*11+i*13+j*j*17)%41 - 20)
			}
		}
		r, e := AuditC295(p, v)
		if e != nil {
			t.Fatal(seed, e)
		}
		for n, rule := range p.Rules {
			for i := 0; i < 2; i++ {
				stop := rule.MaxBars
				want := "TIMEOUT"
				var gross int64
				for k := 0; k < stop; k++ {
					x := v[i].Marks[k].PriceMoveBP
					if v[i].Direction == "SHORT" {
						x = -x
					}
					gross = x
					if x >= rule.TakeBP {
						want = "TARGET"
						stop = k + 1
						break
					}
					if x <= -rule.StopBP {
						want = "STOP"
						stop = k + 1
						break
					}
				}
				got := r.Rules[n].Outcomes[i]
				if got.Status != want || got.AgeBars != stop || got.GrossBP != gross || got.NetBP != gross-2 {
					t.Fatal(seed, rule, got, want, gross)
				}
			}
		}
	}
}
func TestC295RejectInvalidAndLegacy(t *testing.T) {
	if r := Evaluate([]float64{math.NaN(), .2}, .5); r.LossCount != 0 || r.ProfitCount != 0 || r.UnknownCount != 2 {
		t.Fatal(r)
	}
	for _, edit := range []func(*C295Plan, []C295Path){
		func(p *C295Plan, v []C295Path) { p.Identity.Scope = "REAL" },
		func(p *C295Plan, v []C295Path) { p.Rules[1] = p.Rules[0] },
		func(p *C295Plan, v []C295Path) { p.Opportunities[1].EntryAt = p.Opportunities[0].EntryAt },
		func(p *C295Plan, v []C295Path) { p.StepMillis = math.MaxInt64 },
		func(p *C295Plan, v []C295Path) { v[0].Marks[0].Identity.DatasetVersion = "v2" },
		func(p *C295Plan, v []C295Path) { v[0].Marks[1] = v[0].Marks[0] },
		func(p *C295Plan, v []C295Path) { v[0].Marks[0].FeeBP = -1 },
		func(p *C295Plan, v []C295Path) { v[0].Marks[0].AvailableAt = 0 },
		func(p *C295Plan, v []C295Path) { v[2].Direction = "LONG" },
		func(p *C295Plan, v []C295Path) { v[0].Marks[0].PriceMoveBP = math.MaxInt64 },
	} {
		p, v := c295Fixture()
		edit(&p, v)
		if r, e := AuditC295(p, v); e == nil || r.Status != "INVALID" || r.Rules != nil {
			t.Fatal(r, e)
		}
	}
}

func TestC295RawSimpleFloorAndEntryReceiptChronology(t *testing.T) {
	p, r := c295Fixture()
	r[0].Marks[0].PriceMoveBP = -10001
	if got, e := AuditC295(p, r); e == nil || got.Status != "INVALID" {
		t.Fatal(got, e)
	}
	p, r = c295Fixture()
	r[0].Marks[0].PriceMoveBP = -10000
	got, e := AuditC295(p, r)
	if e != nil || got.Rules[0].Outcomes[0].GrossBP != -10000 || got.Rules[0].Outcomes[0].Status != "STOP" {
		t.Fatal(got, e)
	}
	p, r = c295Fixture()
	r[1].Marks[0].PriceMoveBP = -10000
	got, e = AuditC295(p, r)
	if e != nil || got.Rules[0].Outcomes[1].GrossBP != 10000 || got.Rules[0].Outcomes[1].Status != "TARGET" {
		t.Fatal(got, e)
	}
	p, r = c295Fixture()
	r[0].EntryAvailableAt = r[0].EntryAt - 1
	if got, e := AuditC295(p, r); e == nil || got.Status != "INVALID" {
		t.Fatal(got, e)
	}
	p, r = c295Fixture()
	r[0].EntryAvailableAt = r[0].EntryAt + 1
	got, e = AuditC295(p, r)
	if e != nil || got.Status != "UNKNOWN_INCOMPLETE_COMPARISON" {
		t.Fatal(got, e)
	}
	for _, arm := range got.Rules {
		if arm.Outcomes[0].Status != "UNKNOWN_LATE_ENTRY" || arm.Outcomes[0].NetKnown || arm.Outcomes[0].GrossKnown || arm.FullKnown {
			t.Fatal(arm)
		}
	}
}
