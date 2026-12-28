package strategy

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func KILSN11hash(c string) string { return strings.Repeat(c, 64) }
func KILSN11fixture(t *testing.T) (KILSN11FrozenProtocol, KILSN11Evidence) {
	t.Helper()
	p, e := KILSN11Freeze(KILSN11Protocol{
		SearchFamilySHA: KILSN11hash("a"), NullProtocolSHA: KILSN11hash("b"), DevelopmentSHA: KILSN11hash("c"), SealedOOSSHA: KILSN11hash("d"), CostEvaluatorSHA: KILSN11hash("e"), RiskEvaluatorSHA: KILSN11hash("f"), StabilityProtocolSHA: KILSN11hash("1"),
		MetricID: "paired-lift", ComparatorID: "baseline", TrialBudget: 20, NullBudget: 100, MaxNullP: .05, MinOOSLift: .2, MinOOSLower: .1, MaxCost: .03, MaxRisk: .2, MinStability: .8,
	})
	if e != nil {
		t.Fatal(e)
	}
	x := KILSN11Evidence{ProtocolID: p.ID, TrialsSpent: 20, TrialsComplete: 20, NullComplete: 100, NullPresent: true, NullValid: true, NullProtocolSHA: p.Protocol.NullProtocolSHA, NullP: .01, DevLiftPresent: true, DevLift: 10, OOSPresent: true, OOSIndependent: true, OOSMatched: true, SealedOOSSHA: p.Protocol.SealedOOSSHA, MetricID: p.Protocol.MetricID, ComparatorID: p.Protocol.ComparatorID, OOSLift: .3, OOSLower: .15, OOSUpper: .6, CostPresent: true, RiskPresent: true, StabilityPresent: true, CostEvaluatorSHA: p.Protocol.CostEvaluatorSHA, RiskEvaluatorSHA: p.Protocol.RiskEvaluatorSHA, StabilityProtocolSHA: p.Protocol.StabilityProtocolSHA, Cost: .02, Risk: .1, Stability: .9}
	x.TrialPresent = true
	link := func(dataset, receipt, related string) KILSN11Binding {
		return KILSN11Binding{ProtocolID: p.ID, SearchFamilySHA: p.Protocol.SearchFamilySHA, DatasetSHA: dataset, ReceiptSHA: KILSN11hash(receipt), OOSReceiptSHA: related}
	}
	x.TrialBinding = link(p.Protocol.DevelopmentSHA, "2", "")
	x.NullBinding = link(p.Protocol.DevelopmentSHA, "3", "")
	x.OOSBinding = link(p.Protocol.SealedOOSSHA, "4", "")
	x.CostBinding = link(p.Protocol.SealedOOSSHA, "5", x.OOSBinding.ReceiptSHA)
	x.RiskBinding = link(p.Protocol.SealedOOSSHA, "6", x.OOSBinding.ReceiptSHA)
	x.StabilityBinding = link(p.Protocol.SealedOOSSHA, "7", x.OOSBinding.ReceiptSHA)
	return p, x
}
func TestKILSN11ArchiveNaNAndIncompleteNotAccepted(t *testing.T) {
	f, x := KILSN11fixture(t)
	x.Cost = math.NaN()
	if r, e := KILSN11Decide(f, x); e == nil || r.Status != KILSN11Invalid {
		t.Fatal(r, e)
	}
	_, x = KILSN11fixture(t)
	x.OOSLift = math.NaN()
	if r, e := KILSN11Decide(f, x); e == nil || r.Status != KILSN11Invalid {
		t.Fatal(r, e)
	}
	_, x = KILSN11fixture(t)
	x.TrialsSpent = 1
	x.TrialsComplete = 1
	if r, e := KILSN11Decide(f, x); e != nil || r.Status != KILSN11Unknown || r.CompleteEvidence {
		t.Fatal(r, e)
	}
}
func TestKILSN11NegativeAndExhaustionReceipts(t *testing.T) {
	f, _ := KILSN11fixture(t)
	for _, tc := range []struct {
		name   string
		change func(*KILSN11Evidence)
		status string
	}{
		{"noise_only_false_winner", func(x *KILSN11Evidence) { x.NullP = .5; x.OOSLift = -.1; x.OOSLower = -.2 }, KILSN11NoAdvantage},
		{"strong_dev_weak_oos", func(x *KILSN11Evidence) { x.OOSLift = .01; x.OOSLower = -.02 }, KILSN11NoAdvantage},
		{"uncertainty", func(x *KILSN11Evidence) { x.OOSLower = 0 }, KILSN11NoAdvantage},
		{"valid_null_missing_cost", func(x *KILSN11Evidence) { x.CostPresent = false; x.Cost = math.NaN() }, KILSN11Unknown},
		{"missing_risk", func(x *KILSN11Evidence) { x.RiskPresent = false }, KILSN11Unknown},
		{"missing_stability", func(x *KILSN11Evidence) { x.StabilityPresent = false }, KILSN11Unknown},
		{"null_incomplete", func(x *KILSN11Evidence) { x.NullComplete = 99 }, KILSN11Unknown},
		{"null_invalid", func(x *KILSN11Evidence) { x.NullValid = false }, KILSN11Unknown},
		{"no_independent_oos", func(x *KILSN11Evidence) { x.OOSIndependent = false }, KILSN11Unknown},
		{"not_matched", func(x *KILSN11Evidence) { x.OOSMatched = false }, KILSN11Unknown},
		{"budget_exhausted", func(x *KILSN11Evidence) { x.TrialsComplete = 19 }, KILSN11BudgetExhausted},
		{"cost_failure", func(x *KILSN11Evidence) { x.Cost = .04 }, KILSN11NoAdvantage},
		{"risk_failure", func(x *KILSN11Evidence) { x.Risk = .3 }, KILSN11NoAdvantage},
		{"stability_failure", func(x *KILSN11Evidence) { x.Stability = .79 }, KILSN11NoAdvantage},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, x := KILSN11fixture(t)
			tc.change(&x)
			r, e := KILSN11Decide(f, x)
			if e != nil || r.Status != tc.status || r.SealedRetunePermitted {
				t.Fatal(r, e)
			}
			if tc.status == KILSN11NoAdvantage && (!r.CompleteEvidence || len(r.Failures) == 0 || !reflect.DeepEqual(r.Evidence, x)) {
				t.Fatal("negative evidence not preserved", r)
			}
		})
	}
}
func TestKILSN11ExactFrozenBoundaryAndReceiptRepeat(t *testing.T) {
	f, x := KILSN11fixture(t)
	x.NullP = f.Protocol.MaxNullP
	x.OOSLift = f.Protocol.MinOOSLift
	x.OOSLower = f.Protocol.MinOOSLower
	x.Cost = f.Protocol.MaxCost
	x.Risk = f.Protocol.MaxRisk
	x.Stability = f.Protocol.MinStability
	before := x
	a, e := KILSN11Decide(f, x)
	b, e2 := KILSN11Decide(f, x)
	if e != nil || e2 != nil || a.Status != KILSN11FurtherResearch || !a.CompleteEvidence || a.SealedRetunePermitted || !reflect.DeepEqual(a, b) || x != before {
		t.Fatal(a, e, b, e2)
	}
	again, e := KILSN11Freeze(f.Protocol)
	if e != nil || !reflect.DeepEqual(again, f) {
		t.Fatal(again, e)
	}
	// Frozen identity cannot be reused after altering thresholds.
	f.Protocol.MinOOSLift = .01
	if r, e := KILSN11Decide(f, x); e == nil || r.Status != KILSN11Invalid {
		t.Fatal(r, e)
	}
}
func TestKILSN11InvalidProtocolAndMismatchedEvidence(t *testing.T) {
	f, _ := KILSN11fixture(t)
	for _, change := range []func(*KILSN11Protocol){
		func(p *KILSN11Protocol) { p.TrialBudget = KILSN11MaxTrials + 1 }, func(p *KILSN11Protocol) { p.NullBudget = 0 }, func(p *KILSN11Protocol) { p.SearchFamilySHA = "" }, func(p *KILSN11Protocol) { p.SealedOOSSHA = p.DevelopmentSHA }, func(p *KILSN11Protocol) { p.MaxNullP = math.NaN() }, func(p *KILSN11Protocol) { p.MinOOSLower = 0 }, func(p *KILSN11Protocol) { p.MinStability = 2 },
	} {
		p := f.Protocol
		change(&p)
		if r, e := KILSN11Freeze(p); e == nil || r.ID != "" {
			t.Fatal("invalid protocol", r, e)
		}
	}
	for _, change := range []func(*KILSN11Evidence){
		func(e *KILSN11Evidence) { e.ProtocolID = KILSN11hash("9") }, func(e *KILSN11Evidence) { e.TrialsComplete = e.TrialsSpent + 1 }, func(e *KILSN11Evidence) { e.TrialsSpent = 21 }, func(e *KILSN11Evidence) { e.NullComplete = 101 }, func(e *KILSN11Evidence) { e.NullP = math.Inf(1) }, func(e *KILSN11Evidence) { e.NullProtocolSHA = KILSN11hash("9") }, func(e *KILSN11Evidence) { e.SealedOOSSHA = f.Protocol.DevelopmentSHA }, func(e *KILSN11Evidence) { e.ComparatorID = "other" }, func(e *KILSN11Evidence) { e.OOSLower = e.OOSLift + 1 }, func(e *KILSN11Evidence) { e.CostEvaluatorSHA = "" }, func(e *KILSN11Evidence) { e.Risk = -1 }, func(e *KILSN11Evidence) { e.Stability = 2 },
	} {
		_, x := KILSN11fixture(t)
		change(&x)
		if r, e := KILSN11Decide(f, x); e == nil || r.Status != KILSN11Invalid || r.CompleteEvidence {
			t.Fatal("invalid evidence", r, e)
		}
	}
}

func TestKILSN11UnboundInvalidCountsNotEchoed(t *testing.T) {
	f, x := KILSN11fixture(t)
	x.ProtocolID = ""
	x.TrialsSpent = -1
	r, e := KILSN11Decide(f, x)
	if e == nil || r.Status != KILSN11Invalid || r.TrialsSpent != 0 || r.TrialsComplete != 0 || r.NullComplete != 0 {
		t.Fatal("invalid unbound count echoed", r, e)
	}
}
func TestKILSN11KnownNegativeOOSRetainedWithMissingCost(t *testing.T) {
	f, x := KILSN11fixture(t)
	x.OOSLift = -.1
	x.OOSLower = -.2
	x.OOSUpper = .1
	x.CostPresent = false
	x.Cost = math.NaN()
	r, e := KILSN11Decide(f, x)
	if e != nil || r.Status != KILSN11Unknown || r.CompleteEvidence || !r.Evidence.OOSPresent || r.Evidence.OOSLift != -.1 || len(r.Failures) == 0 || r.Evidence.CostPresent {
		t.Fatal("known negative lost or invented cost", r, e)
	}
}
func TestKILSN11NullCountsWithoutReceiptNotAccepted(t *testing.T) {
	f, x := KILSN11fixture(t)
	x.NullPresent = false
	r, e := KILSN11Decide(f, x)
	if e == nil || r.Status != KILSN11Invalid || r.NullComplete != 0 {
		t.Fatal("unbound null counts accepted", r, e)
	}
}

func TestKILSN11AllReceiptBindingsAndUnknownProjection(t *testing.T) {
	f, _ := KILSN11fixture(t)
	for _, change := range []func(*KILSN11Evidence){
		func(x *KILSN11Evidence) { x.TrialPresent = false },
		func(x *KILSN11Evidence) { x.TrialBinding.ProtocolID = KILSN11hash("9") },
		func(x *KILSN11Evidence) { x.TrialBinding.DatasetSHA = f.Protocol.SealedOOSSHA },
		func(x *KILSN11Evidence) { x.TrialBinding.ReceiptSHA = "" },
		func(x *KILSN11Evidence) { x.NullBinding.SearchFamilySHA = KILSN11hash("9") },
		func(x *KILSN11Evidence) { x.NullBinding.ReceiptSHA = x.TrialBinding.ReceiptSHA },
		func(x *KILSN11Evidence) { x.NullBinding.DatasetSHA = f.Protocol.SealedOOSSHA },
		func(x *KILSN11Evidence) { x.OOSBinding.DatasetSHA = f.Protocol.DevelopmentSHA },
		func(x *KILSN11Evidence) { x.CostBinding.ProtocolID = KILSN11hash("9") },
		func(x *KILSN11Evidence) { x.CostBinding.SearchFamilySHA = KILSN11hash("9") },
		func(x *KILSN11Evidence) { x.CostBinding.DatasetSHA = f.Protocol.DevelopmentSHA },
		func(x *KILSN11Evidence) { x.CostBinding.OOSReceiptSHA = KILSN11hash("9") },
		func(x *KILSN11Evidence) { x.RiskBinding.ReceiptSHA = x.CostBinding.ReceiptSHA },
		func(x *KILSN11Evidence) { x.RiskBinding.OOSReceiptSHA = KILSN11hash("9") },
		func(x *KILSN11Evidence) { x.StabilityBinding.DatasetSHA = f.Protocol.DevelopmentSHA },
		func(x *KILSN11Evidence) { x.StabilityBinding.ReceiptSHA = "" },
	} {
		_, x := KILSN11fixture(t)
		change(&x)
		r, e := KILSN11Decide(f, x)
		if e == nil || r.Status != KILSN11Invalid || r.TrialsKnown || r.NullCountKnown || r.CompleteEvidence {
			t.Fatal("invalid binding", r, e)
		}
	}
	_, x := KILSN11fixture(t)
	x.ProtocolID = ""
	r, e := KILSN11Decide(f, x)
	if e != nil || r.Status != KILSN11Unknown || r.TrialsKnown || r.NullCountKnown || r.TrialsSpent != 0 || r.TrialsComplete != 0 || r.NullComplete != 0 {
		t.Fatal("unbound count exposed", r, e)
	}
	_, x = KILSN11fixture(t)
	x.TrialPresent = false
	x.TrialsSpent = 0
	x.TrialsComplete = 0
	x.DevLiftPresent = false
	r, e = KILSN11Decide(f, x)
	if e != nil || r.Status != KILSN11Unknown || r.TrialsKnown || r.Evidence.TrialPresent || !r.NullCountKnown {
		t.Fatal("missing count not explicit", r, e)
	}
	_, x = KILSN11fixture(t)
	x.OOSLift = -.1
	x.OOSLower = -.2
	x.OOSUpper = .1
	x.NullPresent = false
	x.NullComplete = 0
	r, e = KILSN11Decide(f, x)
	if e != nil || r.Status != KILSN11Unknown || r.NullCountKnown || r.Evidence.NullPresent || !r.Evidence.OOSPresent || len(r.Failures) != 2 {
		t.Fatal("partial negative not retained", r, e)
	}
}
