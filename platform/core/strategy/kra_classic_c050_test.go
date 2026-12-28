package strategy

import (
	"reflect"
	"testing"
	"time"
)

func TestT900x364KRAClassicC050(t *testing.T) {
	window := 5 * time.Second
	detector := T900x364NewKRAClassicC050(window)

	// 1. Jump without reversal
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	_, seen := detector.Process(start, true, false)
	if seen {
		t.Fatalf("expected no reversal seen after jump only")
	}

	// 2. Reversal within window
	revWithin := start.Add(2 * time.Second)
	rev, seen := detector.Process(revWithin, false, true)
	if !seen || !rev {
		t.Fatalf("expected reversal detected within window: seen=%v rev=%v", seen, rev)
	}

	// 3. Jump, then reversal after window
	start2 := start.Add(20 * time.Second)
	detector.Process(start2, true, false)
	revAfter := start2.Add(10 * time.Second)
	rev, seen = detector.Process(revAfter, false, true)
	if !seen || rev {
		t.Fatalf("expected no reversal after window: seen=%v rev=%v", seen, rev)
	}
}

// End of file

func TestC050LegacyReverseTime(t *testing.T) {
	d := T900x364NewKRAClassicC050(5 * time.Second)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	d.Process(now, true, false)
	if r, s := d.Process(now.Add(-time.Second), false, true); r || s {
		t.Fatalf("reversed timestamp admitted: %v %v", r, s)
	}
	if r, s := d.Process(now.Add(time.Second), true, true); r || s {
		t.Fatal("contradictory flags admitted")
	}
}

func c050Fixture(prices []int64) (C050Plan, []C050Price) {
	id := C050Identity{"SYNTHETIC_OFFLINE", "v1", "src", "venue", "asset", "QUOTE_ATOMS_PER_BASE_UNIT"}
	p := C050Plan{Identity: id, CostUnit: "QUOTE_ATOMS_PER_ONE_BASE_UNIT", FrozenAt: 90, Start: 100, StepMS: 10, DecisionLagMS: 2, Cutoff: 200, ExpectedSlots: len(prices), Horizon: 2, CandidateIndices: []int{1}, JumpThresholdBP: 1000, OutcomeThresholdBP: 500, FeeAtoms: 1, SlippageAtoms: 1, FundingCostAtoms: 1}
	x := []C050Price{}
	for i, v := range prices {
		at := 100 + int64(i)*10
		x = append(x, C050Price{id, at, at, v, true})
	}
	return p, x
}
func TestC050ExclusiveHypothesesAndCosts(t *testing.T) {
	for _, c := range []struct {
		prices    []int64
		status    string
		cont, rev int64
	}{
		{[]int64{100, 110, 110, 121}, "CONTINUATION", 8, -14},
		{[]int64{100, 110, 110, 99}, "REVERSAL", -14, 8},
		{[]int64{100, 110, 110, 110}, "NEITHER_NO_REVERSAL", -3, -3},
		{[]int64{100, 90, 90, 81}, "CONTINUATION", 6, -12},
		{[]int64{100, 90, 90, 99}, "REVERSAL", -12, 6},
	} {
		p, x := c050Fixture(c.prices)
		before := append([]C050Price(nil), x...)
		r, e := C050JumpStudy(p, x)
		if e != nil || r.ActualVerified || r.MatchedMarkPaths != 1 || r.Events[0].Status != c.status || r.ContinuationNetSum != c.cont || r.ReversalNetSum != c.rev || r.Continuation+r.Reversal+r.Neither != 1 || !reflect.DeepEqual(before, x) {
			t.Fatal(r, e)
		}
		if c.status == "REVERSAL" && r.KnownNonReversal != 0 || c.status != "REVERSAL" && r.KnownNonReversal != 1 {
			t.Fatal(r)
		}
	}
	p, x := c050Fixture([]int64{100, 109, 110, 120})
	r, e := C050JumpStudy(p, x)
	if e != nil || r.NoJump != 1 || r.Triggered != 0 || r.MatchedMarkPaths != 0 {
		t.Fatal(r, e)
	}
}
func TestC050MissingAndAvailability(t *testing.T) {
	p, x := c050Fixture([]int64{100, 110, 110, 121})
	x[1].AvailableAt = 113
	r, e := C050JumpStudy(p, x)
	if e != nil || r.UnknownTrigger != 1 || r.Triggered != 0 {
		t.Fatal(r, e)
	}
	x[1].AvailableAt = 110
	x[2].AvailableAt = 121
	r, e = C050JumpStudy(p, x)
	if e != nil || r.UnknownPost != 1 || r.Events[0].LatePost != 1 || r.MatchedMarkPaths != 0 {
		t.Fatal(r, e)
	}
	x[2].AvailableAt = 120
	r, e = C050JumpStudy(p, x[:3])
	if e != nil || r.UnknownPost != 1 || r.Events[0].MissingPost != 1 || r.Events[0].OutcomeKnown {
		t.Fatal(r, e)
	}
}
func TestC050ReferenceAndInvalid(t *testing.T) {
	for k := 1; k <= 128; k++ {
		p, x := c050Fixture([]int64{100, 110, 100, int64(k)})
		r, e := C050JumpStudy(p, x)
		v := int64(k) - 100
		if e != nil || r.Events[0].EndpointSignedMove != v || r.ContinuationNetSum != v-3 || r.ReversalNetSum != -v-3 {
			t.Fatal(r, e)
		}
	}
	for _, f := range []func(*C050Plan, []C050Price){
		func(p *C050Plan, x []C050Price) { p.CandidateIndices = []int{1, 2} },
		func(p *C050Plan, x []C050Price) { p.Horizon = 1 },
		func(p *C050Plan, x []C050Price) { p.JumpThresholdBP = 0 },
		func(p *C050Plan, x []C050Price) { p.DecisionLagMS = p.StepMS },
		func(p *C050Plan, x []C050Price) { x[0].Price = 0 },
		func(p *C050Plan, x []C050Price) { x[0].Identity.PriceUnit = "PERCENT" },
		func(p *C050Plan, x []C050Price) { x[1] = x[0] },
	} {
		p, x := c050Fixture([]int64{100, 110, 110, 121})
		f(&p, x)
		if r, e := C050JumpStudy(p, x); e == nil || r.Status != "INVALID" {
			t.Fatal(r, e)
		}
	}
}

func TestC050FreezeAsOfAndOutcomeAvailability(t *testing.T) {
	p, x := c050Fixture([]int64{100, 110, 110, 121})
	p.FrozenAt = p.Start
	if r, e := C050JumpStudy(p, x); e == nil || r.Status != "INVALID" {
		t.Errorf("freeze at first mark admitted: %+v %v", r, e)
	}
	p, x = c050Fixture([]int64{100, 110, 110, 121})
	p.Cutoff = 130
	x[3].AvailableAt = 131
	late, e := C050JumpStudy(p, x)
	if e != nil {
		t.Fatal(e)
	}
	absent, e := C050JumpStudy(p, x[:3])
	if e != nil || !reflect.DeepEqual(late, absent) {
		t.Errorf("future unseen outcome changes as-of report: %+v vs %+v %v", late, absent, e)
	}
	p, x = c050Fixture([]int64{100, 110, 110, 121})
	x[3].AvailableAt = 135
	r, e := C050JumpStudy(p, x)
	if e != nil || !r.Events[0].OutcomeKnown {
		t.Fatal(r, e)
	}
	field := reflect.ValueOf(r.Events[0]).FieldByName("OutcomeKnownAt")
	if !field.IsValid() || field.Int() != 135 {
		t.Errorf("outcome arrival not disclosed: %+v", r.Events[0])
	}
	cost := reflect.ValueOf(r).FieldByName("CostUnit")
	if !cost.IsValid() || cost.String() != "QUOTE_ATOMS_PER_ONE_BASE_UNIT" {
		t.Errorf("ambiguous mark cost unit: %+v", r)
	}
}

func TestC050NotDueIsNotMissing(t *testing.T) {
	p, x := c050Fixture([]int64{100, 110, 110, 121})
	p.Cutoff = 125
	r, e := C050JumpStudy(p, x)
	absent, ae := C050JumpStudy(p, x[:3])
	if e != nil || ae != nil || !reflect.DeepEqual(r, absent) || r.UnknownPost != 1 || r.ExpectedCandidates != 1 {
		t.Fatal(r, e)
	}
	z := r.Events[0]
	if z.ExpectedPost != 2 || z.ObservedPost != 1 || z.MissingPost != 0 || z.LatePost != 0 || z.OutcomeKnown {
		t.Fatalf("future post mark counted as failure: %+v", z)
	}
	n := reflect.ValueOf(z).FieldByName("NotDuePost")
	if !n.IsValid() || n.Int() != 1 {
		t.Fatalf("missing not-due count: %+v", z)
	}
	p.Cutoff = 130
	r, e = C050JumpStudy(p, x[:3])
	if e != nil || r.Events[0].MissingPost != 1 || r.Events[0].LatePost != 0 {
		t.Fatal(r, e)
	}
	p.Cutoff = 105
	r, e = C050JumpStudy(p, x)
	if e != nil || r.UnknownTrigger != 1 || r.ExpectedCandidates != 1 {
		t.Fatal(r, e)
	}
	nt := reflect.ValueOf(r).FieldByName("NotDueTrigger")
	if !nt.IsValid() || nt.Int() != 1 {
		t.Fatalf("missing not-due trigger count: %+v", r)
	}
}
