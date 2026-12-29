package strategy

import (
	"encoding/json"
	"math"
	"reflect"
	"strings"
	"testing"
)

func c204Fixture() C204Plan {
	return C204Plan{Scope: "SYNTHETIC_HOLDOUT", Dataset: "fixture", Version: "v1", ManifestSHA: strings.Repeat("a", 64), Instrument: "SIM", Venue: "SIM", Source: "caller", CostPolicy: "round-trip-uniform", Unit: "PRICE_TICKS_QUANTITY_ATOMS", FrozenAt: 100, Cutoff: 1000, StepMillis: 10, HorizonSteps: 3, QuickReviewStep: 1, Quantity: 2, StopLossPerUnit: 5, QuickMinNetPerUnit: 0, RiskBudgetAtoms: 20, FeePerUnit: 1, FundingDebitPerUnit: 1, SlippagePerUnit: 1, Cases: []C204Case{
		{"loss", "LONG", 120}, {"rebound", "LONG", 170}, {"short", "SHORT", 220}, {"jump", "LONG", 270}, {"unfilled", "LONG", 320}, {"flat", "FLAT", 370},
	}}
}
func c204Quotes(p C204Plan) []C204Quote {
	h := C204PlanSHA(p)
	bids := [][]int64{{100, 100, 98, 90}, {100, 100, 104, 120}, {100, 95, 93, 89}, {100, 85, 100, 103}}
	out := []C204Quote{}
	for j, bs := range bids {
		for i, b := range bs {
			at := p.Cases[j].EntryAt + int64(i)*p.StepMillis
			out = append(out, C204Quote{PlanSHA: h, CaseID: p.Cases[j].ID, EventAt: at, AvailableAt: at, Known: true, BidTicks: b, AskTicks: b + 1, BidQty: 2, AskQty: 2})
		}
	}
	at := p.Cases[4].EntryAt
	out = append(out, C204Quote{PlanSHA: h, CaseID: "unfilled", EventAt: at, AvailableAt: at, Known: true, BidTicks: 100, AskTicks: 101, BidQty: 2, AskQty: 1})
	return out
}
func TestC204PairedAblation(t *testing.T) {
	p := c204Fixture()
	q := c204Quotes(p)
	before, _ := json.Marshal(q)
	r, e := C204Evaluate(p, q)
	if e != nil {
		t.Fatal(e)
	}
	if !r.AllExpectedKnown || r.Expected != 6 || r.PairedKnown != 6 || r.Unresolved != 0 || r.ActualVerified || r.Execution != "NO_EXECUTION" {
		t.Fatalf("bad denominator/provenance: %+v", r)
	}
	// Independent arithmetic: long enters ask 101, cost 3, quantity 2.
	// Short enters bid 100 and exits ask 90, net (100-90-3)*2.
	want := [][4]int64{{-28, -12, -8, 0}, {32, 32, -8, 0}, {14, 14, 14, 0}, {-2, -38, -38, 0}, {0, 0, 0, 0}, {0, 0, 0, 0}}
	for i, w := range want {
		a := r.Rows[i]
		got := [4]int64{a.Hold.NetAtoms, a.FixedStop.NetAtoms, a.QuickAndStop.NetAtoms, a.Flat.NetAtoms}
		if got != w || a.IncrementalQuickAtoms != w[2]-w[1] {
			t.Fatalf("row %d got %v want %v", i, got, w)
		}
	}
	if !r.Rows[0].QuickAndStop.QuickTriggered || !r.Rows[1].QuickAndStop.QuickTriggered ||
		r.Rows[2].QuickAndStop.QuickTriggered || r.Rows[3].QuickAndStop.QuickTriggered {
		t.Fatal("quick trigger or stop precedence")
	}
	if r.Rows[0].Hold.ExitAt != 150 || r.Rows[0].FixedStop.ExitAt != 140 || r.Rows[0].QuickAndStop.ExitAt != 130 {
		t.Fatal("wrong exit times")
	}
	if !r.Rows[3].Hold.RiskBreach || !r.Rows[3].FixedStop.RiskBreach || r.Rows[3].Hold.WorstMarkAtoms != -38 ||
		r.Rows[3].Hold.MaxMarkDrawdownAtoms != 38 {
		t.Fatal("jump and drawdown must be retained even when terminal mark recovers")
	}
	if r.Hold.PairedNetAtoms != 16 || r.FixedStop.PairedNetAtoms != -4 || r.QuickAndStop.PairedNetAtoms != -40 ||
		r.PairedQuickMinusStopAtoms != -36 || r.QuickAndStop.PairedP05Atoms != -38 ||
		r.QuickAndStop.PairedCaseSequenceDrawdownAtoms != 40 || r.Hold.NoTrade != 2 ||
		r.QuickAndStop.PairedNegative != 3 || !r.QuickAndStop.PairedMetricsKnown {
		t.Fatalf("summary mismatch: %+v", r)
	}
	after, _ := json.Marshal(q)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("input modified")
	}
	r2, e := C204Evaluate(p, q)
	if e != nil || !reflect.DeepEqual(r, r2) {
		t.Fatal("nonrepeatable")
	}
	for i, j := 0, len(q)-1; i < j; i, j = i+1, j-1 {
		q[i], q[j] = q[j], q[i]
	}
	r3, e := C204Evaluate(p, q)
	if e != nil || !reflect.DeepEqual(r, r3) {
		t.Fatal("receipt order changes evidence")
	}
}
func TestC204IncompletePathAndAsOf(t *testing.T) {
	p := c204Fixture()
	q := c204Quotes(p)
	q[2].AvailableAt = q[2].EventAt + 1 // late receipt cannot affect historical decision
	r, e := C204Evaluate(p, q)
	if e != nil {
		t.Fatal(e)
	}
	if r.AllExpectedKnown || r.PairedKnown != 5 || r.Unresolved != 1 ||
		r.Rows[0].Hold.Known || r.Rows[0].FixedStop.Known || !r.Rows[0].QuickAndStop.Known ||
		r.Rows[0].QuickAndStop.NetAtoms != -8 || r.Rows[0].PairedKnown ||
		r.QuickAndStop.Known != 6 || r.QuickAndStop.Paired != 5 || r.QuickAndStop.PairedNetAtoms != -32 {
		t.Fatalf("late path or denominators incorrectly scored: %+v", r)
	}
	// Future records that happen after cutoff must not affect as-of result.
	p.Cutoff = 130
	q = c204Quotes(p)
	ra, e := C204Evaluate(p, q)
	if e != nil {
		t.Fatal(e)
	}
	q = append(q, C204Quote{PlanSHA: "not-yet-visible", CaseID: "future", EventAt: 140, AvailableAt: 140, Known: true, BidTicks: -1})
	q = append(q, C204Quote{PlanSHA: "not-yet-visible", CaseID: "future", EventAt: 140})
	rb, e := C204Evaluate(p, q)
	if e != nil || !reflect.DeepEqual(ra, rb) {
		t.Fatal("future payload affected report")
	}
	if ra.Rows[0].QuickAndStop.Known != true || ra.Rows[0].Hold.Status != c204Pending ||
		ra.PairedKnown != 0 || ra.QuickAndStop.PairedMetricsKnown || ra.Flat.Pending != 5 {
		t.Fatal("pending paths falsely promoted")
	}
	f := c204Fixture()
	if C204PlanSHA(f) != C204PlanSHA(p) {
		t.Fatal("cutoff changed frozen hash")
	}
}
func TestC204InsufficientExitAndMissingEntry(t *testing.T) {
	p := c204Fixture()
	q := c204Quotes(p)
	q[1].BidQty = 1
	r, e := C204Evaluate(p, q)
	if e != nil {
		t.Fatal(e)
	}
	if r.Rows[0].Hold.Status != c204Liquidity || r.Rows[0].QuickAndStop.Known || r.PairedKnown != 5 {
		t.Fatal("insufficient displayed capacity invented full-size mark")
	}
	q = c204Quotes(p)
	q = q[1:]
	r, e = C204Evaluate(p, q)
	if e != nil || r.Rows[0].Hold.Status != c204Missing || r.Rows[0].Hold.NoTrade ||
		r.Hold.Expected != 6 || r.Hold.Unknown != 1 {
		t.Fatal("missing entry imputed as no trade")
	}
}
func TestC204RejectInvalidProtocolAndQuotes(t *testing.T) {
	cases := []func(*C204Plan){
		func(p *C204Plan) { p.Scope = "REAL" },
		func(p *C204Plan) { p.ManifestSHA = "missing" },
		func(p *C204Plan) { p.Quantity = math.MaxInt64 },
		func(p *C204Plan) { p.HorizonSteps = math.MaxInt64 },
		func(p *C204Plan) { p.FeePerUnit = -1 },
		func(p *C204Plan) { p.RiskBudgetAtoms = 1 },
		func(p *C204Plan) { p.QuickReviewStep = p.HorizonSteps },
		func(p *C204Plan) { p.Cases[1].EntryAt = p.Cases[0].EntryAt + 10 },
		func(p *C204Plan) { p.Cases[0].EntryAt = p.FrozenAt },
		func(p *C204Plan) { p.Cases[1].ID = p.Cases[0].ID },
		func(p *C204Plan) { p.Cases[5].EntryAt = math.MaxInt64 },
		func(p *C204Plan) { p.Unit = "USD" },
	}
	for i, mut := range cases {
		p := c204Fixture()
		mut(&p)
		if C204PlanSHA(p) != "" {
			t.Fatalf("invalid plan %d accepted", i)
		}
		if _, e := C204Evaluate(p, nil); e == nil {
			t.Fatalf("invalid plan %d evaluated", i)
		}
	}
	p := c204Fixture()
	for i, mut := range []func(*C204Quote){
		func(q *C204Quote) { q.PlanSHA = "wrong" },
		func(q *C204Quote) { q.AvailableAt = q.EventAt - 1 },
		func(q *C204Quote) { q.AskTicks = q.BidTicks - 1 },
		func(q *C204Quote) { q.BidQty = -1 },
		func(q *C204Quote) { q.BidTicks = math.MaxInt64 },
		func(q *C204Quote) { q.CaseID = "foreign" },
		func(q *C204Quote) { q.EventAt++ },
		func(q *C204Quote) { q.Known = false },
	} {
		q := c204Quotes(p)
		mut(&q[0])
		if _, e := C204Evaluate(p, q); e == nil {
			t.Fatalf("invalid quote %d evaluated", i)
		}
	}
	q := c204Quotes(p)
	q = append(q, q[0])
	if _, e := C204Evaluate(p, q); e == nil {
		t.Fatal("duplicate quote accepted")
	}
	p.QuickMinNetPerUnit = 1
	if _, e := C204Evaluate(p, c204Quotes(c204Fixture())); e == nil {
		t.Fatal("old quotes accepted after change in frozen policy")
	}
}

// A later unavailable snapshot cannot erase a risk breach already known at
// an earlier timely full-size mark. Terminal economics remain unknown.
func TestC204ObservedRiskSurvivesUnresolvedTail(t *testing.T) {
	for _, kind := range []string{"missing", "late", "liquidity", "pending"} {
		t.Run(kind, func(t *testing.T) {
			p := c204Fixture()
			q := c204Quotes(p)
			switch kind {
			case "missing":
				q = append(q[:14], q[15:]...)
			case "late":
				q[14].AvailableAt++
			case "liquidity":
				q[14].BidQty = 1
			case "pending":
				p.Cutoff = p.Cases[3].EntryAt + p.StepMillis
			}
			r, err := C204Evaluate(p, q)
			if err != nil {
				t.Fatal(err)
			}
			a := r.Rows[3].Hold
			if a.Known || a.NetAtoms != 0 || r.Rows[3].PairedKnown ||
				!a.RiskBreach || a.ObservedMarks != 2 || a.WorstMarkAtoms != -38 || a.MaxMarkDrawdownAtoms != 38 ||
				r.Hold.RiskBreaches != 2 || r.Hold.RiskObserved != 4 {
				t.Fatalf("observed prefix risk disappeared: arm=%+v summary=%+v", a, r.Hold)
			}
		})
	}
}

// Invalid UTF-8 and the replacement character must not alias when the
// protocol is JSON-hashed; refuse whitespace/control identity ambiguity.
func TestC204FrozenIdentityValidation(t *testing.T) {
	valid := c204Fixture()
	valid.Dataset = "\uFFFD"
	if C204PlanSHA(valid) == "" {
		t.Fatal("valid replacement character rejected")
	}
	for _, bad := range []string{string([]byte{0xff}), " ", " leading", "trailing ", "embedded\ncontrol", "\x00"} {
		p := c204Fixture()
		p.Dataset = bad
		if C204PlanSHA(p) != "" {
			t.Fatalf("invalid frozen identity accepted %q", bad)
		}
		p = c204Fixture()
		p.Cases[0].ID = bad
		if C204PlanSHA(p) != "" {
			t.Fatalf("invalid case identity accepted %q", bad)
		}
	}
	p := c204Fixture()
	q := c204Quotes(p)
	q[0].CaseID = string([]byte{0xff})
	if _, err := C204Evaluate(p, q); err == nil {
		t.Fatal("invalid receipt ID accepted")
	}
}
