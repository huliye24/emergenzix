package historical

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"
)

func pullbackFixture(t *testing.T) (TrendPullbackPlan, []TrendPullbackDriverReceipt, []TrendPullbackReceipt) {
	t.Helper()
	now := time.Date(2025, 1, 1, 1, 0, 0, 0, time.UTC)
	digest := func(n int) string { return fmt.Sprintf("%064x", n) }
	p := TrendPullbackPlan{PreregistrationID: "T324.3-fixture", EvidenceClass: "SYNTHETIC", WorldSHA256: digest(1), PreregisteredAt: now.Add(-time.Hour),
		Proposition: TrendProposition{ID: "hyp", Version: "v1", Instrument: "SYNTH", Direction: TrendUp, Horizon: time.Hour, DecisionAt: now,
			Drivers:       []TrendDriverSpec{{ID: "d1", Hypothesis: "synthetic driver one", Evidence: []TrendEvidenceRequirement{{ID: "driver-1", Kind: TrendDriverEvidence}}}, {ID: "d2", Hypothesis: "synthetic driver two", Evidence: []TrendEvidenceRequirement{{ID: "driver-2", Kind: TrendDriverEvidence}}}},
			Invalidations: []TrendInvalidationCondition{{ID: "falsifier", EvidenceID: "driver-1", Predicate: "registered causal evidence opposes", TriggerWhen: TrendEvidenceOpposes}},
			Rivals:        []TrendRivalExplanation{{ID: "rival", Explanation: "alternative synthetic cause"}}}}
	roles := []struct {
		id   string
		role TrendPullbackRole
	}{
		{"driver-1", TrendPullbackThesis}, {"driver-2", TrendPullbackThesis}, {"price", TrendPullbackPrice}, {"participation", TrendPullbackParticipation},
		{"liquidity", TrendPullbackLiquidity}, {"clock", TrendPullbackTime}, {"margin", TrendPullbackMarginRisk}, {"execution-liquidity", TrendPullbackLiquidityRisk}, {"account", TrendPullbackAccountRisk}}
	for i, x := range roles {
		p.Requirements = append(p.Requirements, TrendPullbackRequirement{x.id, x.role, digest(20 + i), 10 * time.Minute})
	}
	key, e := p.Digest()
	if e != nil {
		t.Fatal(e)
	}
	var ds []TrendPullbackDriverReceipt
	for i, d := range p.Proposition.Drivers {
		o := TrendEvidenceObservation{ID: d.Evidence[0].ID, Kind: TrendDriverEvidence, PropositionID: p.Proposition.ID, PropositionVersion: p.Proposition.Version, DriverID: d.ID, DriverHypothesis: d.Hypothesis, Instrument: p.Proposition.Instrument, Direction: p.Proposition.Direction, Horizon: p.Proposition.Horizon, EventAt: now.Add(-2 * time.Minute), ObservedAt: now.Add(-time.Minute), AvailableAt: now.Add(-30 * time.Second), ValidUntil: now.Add(time.Minute), Status: TrendEvidenceSupports}
		ds = append(ds, TrendPullbackDriverReceipt{key, p.Requirements[i].AssessmentSpecSHA256, digest(100 + i), o})
	}
	var rs []TrendPullbackReceipt
	for i, r := range p.Requirements[2:] {
		o := TrendPullbackReceipt{PlanSHA256: key, ID: r.ID, Role: r.Role, AssessmentSpecSHA256: r.AssessmentSpecSHA256, SourceSHA256: digest(200 + i), EventAt: now.Add(-2 * time.Minute), ObservedAt: now.Add(-time.Minute), AvailableAt: now.Add(-30 * time.Second), ValidUntil: now.Add(time.Minute), Value: TrendPullbackSupport}
		if pullbackRiskRole(r.Role) {
			o.Value = TrendPullbackClear
		}
		if r.Role == TrendPullbackPrice {
			o.Value = TrendPullbackPriceContinuation
			o.HasAdverseExcursion = true
			o.AdverseExcursionFraction = .01
		}
		rs = append(rs, o)
	}
	return p, ds, rs
}
func pullbackTestEval(t *testing.T, p TrendPullbackPlan, ds []TrendPullbackDriverReceipt, rs []TrendPullbackReceipt) TrendPullbackReport {
	t.Helper()
	r, e := EvaluateTrendPullbackIntegrity(p, ds, rs)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func pullbackTestFind(t *testing.T, rs []TrendPullbackReceipt, id string) *TrendPullbackReceipt {
	t.Helper()
	for i := range rs {
		if rs[i].ID == id {
			return &rs[i]
		}
	}
	t.Fatal("missing fixture", id)
	return nil
}
func pullbackTestRebind(t *testing.T, p TrendPullbackPlan, ds []TrendPullbackDriverReceipt, rs []TrendPullbackReceipt) {
	t.Helper()
	d, e := p.Digest()
	if e != nil {
		t.Fatal(e)
	}
	for i := range ds {
		ds[i].PlanSHA256 = d
	}
	for i := range rs {
		rs[i].PlanSHA256 = d
	}
}

func TestTrendPullbackStatesPriceAndCausalPriority(t *testing.T) {
	for _, tc := range []struct {
		name, price string
		depth       float64
		mutate      func([]TrendPullbackDriverReceipt, []TrendPullbackReceipt)
		want        TrendPullbackState
		thesis      TrendHypothesisStatus
		tolerance   string
	}{
		{"continuation", TrendPullbackPriceContinuation, .02, nil, TrendContinuation, TrendHypothesisSupported, "NOT_APPLICABLE"},
		{"ordinary", TrendPullbackPriceWithin, .08, nil, TrendOrdinaryPullback, TrendHypothesisSupported, "WITHIN"},
		{"deep-within-caller-tolerance", TrendPullbackPriceWithin, .62, nil, TrendOrdinaryPullback, TrendHypothesisSupported, "WITHIN"},
		{"small-outside-caller-tolerance", TrendPullbackPriceOutside, .001, nil, TrendStress, TrendHypothesisSupported, "OUTSIDE"},
		{"deep-outside-thesis-still-supported", TrendPullbackPriceOutside, .97, nil, TrendStress, TrendHypothesisSupported, "OUTSIDE"},
		{"shallow-but-falsified", TrendPullbackPriceWithin, .001, func(ds []TrendPullbackDriverReceipt, _ []TrendPullbackReceipt) {
			ds[0].Observation.Status = TrendEvidenceOpposes
		}, TrendThesisInvalidated, TrendHypothesisInvalidated, "WITHIN"},
		{"driver-deterioration-without-falsifier", TrendPullbackPriceContinuation, .001, func(ds []TrendPullbackDriverReceipt, _ []TrendPullbackReceipt) {
			ds[1].Observation.Status = TrendEvidenceOpposes
		}, TrendDriverDeterioration, TrendHypothesisUnknown, "NOT_APPLICABLE"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, ds, rs := pullbackFixture(t)
			o := pullbackTestFind(t, rs, "price")
			o.Value = tc.price
			o.AdverseExcursionFraction = tc.depth
			if tc.mutate != nil {
				tc.mutate(ds, rs)
			}
			r := pullbackTestEval(t, p, ds, rs)
			if r.State != tc.want || r.ThesisStatus != tc.thesis || r.PriceTolerance != tc.tolerance || r.ThesisCoverage.Known != 2 || r.ContextCoverage.Known != 4 || r.SurvivalStatus != TrendPullbackClear {
				t.Fatalf("%+v", r)
			}
			if tc.want == TrendThesisInvalidated && (!slices.Contains(r.TriggeredFalsifierIDs, "falsifier") || !slices.Contains(r.CounterevidenceIDs, "driver-1")) {
				t.Fatalf("lost falsifier %+v", r)
			}
			if tc.want == TrendDriverDeterioration && !slices.Contains(r.CounterevidenceIDs, "driver-2") {
				t.Fatalf("lost opposition %+v", r)
			}
		})
	}
}

func TestTrendPullbackSurvivalIndependentOfThesisAndMarketLiquidity(t *testing.T) {
	p, ds, rs := pullbackFixture(t)
	pullbackTestFind(t, rs, "price").Value = TrendPullbackPriceWithin
	pullbackTestFind(t, rs, "margin").Value = TrendPullbackBreach
	r := pullbackTestEval(t, p, ds, rs)
	if r.State != TrendOrdinaryPullback || r.ThesisStatus != TrendHypothesisSupported || r.SurvivalStatus != TrendPullbackBreach || !slices.Contains(r.SurvivalReasons, "margin:BREACH") {
		t.Fatalf("risk independence %+v", r)
	}
	pullbackTestFind(t, rs, "liquidity").Value = TrendPullbackPressure
	r = pullbackTestEval(t, p, ds, rs)
	if r.State != TrendStress || r.SurvivalStatus != TrendPullbackBreach || !slices.Contains(r.CounterevidenceIDs, "liquidity") {
		t.Fatalf("market shock %+v", r)
	}
	// Hard liquidity and account constraints remain independent of market liquidity.
	pullbackTestFind(t, rs, "margin").Value = TrendPullbackClear
	pullbackTestFind(t, rs, "execution-liquidity").Value = TrendPullbackBreach
	pullbackTestFind(t, rs, "account").Value = TrendPullbackUnknownValue
	r = pullbackTestEval(t, p, ds, rs)
	if r.SurvivalStatus != TrendPullbackBreach || r.RiskCoverage.Known != 2 || r.RiskCoverage.Unknown != 1 {
		t.Fatalf("risk breach precedence %+v", r)
	}
	pullbackTestFind(t, rs, "execution-liquidity").Value = TrendPullbackClear
	r = pullbackTestEval(t, p, ds, rs)
	if r.SurvivalStatus != "UNKNOWN" || r.State != TrendStress {
		t.Fatalf("unknown risk %+v", r)
	}
}

func TestTrendPullbackUnknownCoveragePITAndFiniteBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*TrendPullbackReceipt, time.Time)
		reason string
	}{
		{"stale-event-fresh-arrival", func(r *TrendPullbackReceipt, d time.Time) { r.EventAt = d.Add(-10*time.Minute - time.Nanosecond) }, "stale"},
		{"expiry-equality", func(r *TrendPullbackReceipt, d time.Time) { r.ValidUntil = d }, "stale"},
		{"observed-rollback", func(r *TrendPullbackReceipt, d time.Time) { r.ObservedAt = r.EventAt.Add(-time.Second) }, "invalid_clock"},
		{"observed-after-available", func(r *TrendPullbackReceipt, d time.Time) { r.ObservedAt = d }, "invalid_clock"},
		{"non-utc", func(r *TrendPullbackReceipt, d time.Time) {
			r.AvailableAt = r.AvailableAt.In(time.FixedZone("UTC-copy", 0))
		}, "invalid_clock"},
		{"nan", func(r *TrendPullbackReceipt, _ time.Time) { r.AdverseExcursionFraction = math.NaN() }, "invalid_assessment"},
		{"inf", func(r *TrendPullbackReceipt, _ time.Time) { r.AdverseExcursionFraction = math.Inf(1) }, "invalid_assessment"},
		{"negative", func(r *TrendPullbackReceipt, _ time.Time) { r.AdverseExcursionFraction = -.1 }, "invalid_assessment"},
		{"wrong-spec", func(r *TrendPullbackReceipt, _ time.Time) { r.AssessmentSpecSHA256 = r.SourceSHA256 }, "binding"},
		{"wrong-world-plan", func(r *TrendPullbackReceipt, _ time.Time) { r.PlanSHA256 = r.SourceSHA256 }, "binding"},
		{"unknown", func(r *TrendPullbackReceipt, _ time.Time) { r.Value = TrendPullbackUnknownValue }, "explicit_unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, ds, rs := pullbackFixture(t)
			tc.mutate(pullbackTestFind(t, rs, "price"), p.Proposition.DecisionAt)
			r := pullbackTestEval(t, p, ds, rs)
			if r.State != TrendPullbackUnknown || r.PriceTolerance != "UNKNOWN" || r.ContextCoverage.Expected != 4 || r.ContextCoverage.Known != 3 || r.ContextCoverage.Unknown != 1 || r.ContextCoverage.Fraction != .75 {
				t.Fatalf("coverage %+v", r)
			}
			for _, v := range r.ContextEvidence {
				if v.ID == "price" && v.Reason != tc.reason {
					t.Fatalf("reason %+v", v)
				}
			}
		})
	}
	p, ds, rs := pullbackFixture(t)
	d := p.Proposition.DecisionAt
	o := pullbackTestFind(t, rs, "price")
	o.EventAt = d.Add(-10 * time.Minute)
	o.AvailableAt = d
	r := pullbackTestEval(t, p, ds, rs)
	if r.State != TrendContinuation || r.ContextCoverage.Known != 4 {
		t.Fatalf("inclusive freshness %+v", r)
	}
	// A known registered falsifier is conclusive negative evidence, even if
	// another missing context dimension remains UNKNOWN with its denominator.
	ds[0].Observation.Status = TrendEvidenceOpposes
	rs = rs[1:]
	r = pullbackTestEval(t, p, ds, rs)
	if r.State != TrendThesisInvalidated || r.ContextCoverage.Missing != 1 || r.ContextCoverage.Expected != 4 {
		t.Fatalf("negative evidence lost %+v", r)
	}
}

func TestTrendPullbackStaleAndScopeBoundDriverEvidence(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*TrendPullbackDriverReceipt, time.Time)
		reason string
	}{
		{"stale-with-fresh-arrival", func(a *TrendPullbackDriverReceipt, d time.Time) { a.Observation.EventAt = d.Add(-11 * time.Minute) }, "stale"},
		{"wrong-causal-kind", func(a *TrendPullbackDriverReceipt, d time.Time) { a.Observation.Kind = TrendPriceConfirmation }, "malformed"},
		{"wrong-instrument", func(a *TrendPullbackDriverReceipt, d time.Time) { a.Observation.Instrument = "OTHER" }, "malformed"},
		{"wrong-proposition", func(a *TrendPullbackDriverReceipt, d time.Time) { a.Observation.PropositionVersion = "OTHER" }, "malformed"},
		{"wrong-evidence-spec", func(a *TrendPullbackDriverReceipt, d time.Time) { a.AssessmentSpecSHA256 = a.SourceSHA256 }, "binding"},
		{"unavailable", func(a *TrendPullbackDriverReceipt, d time.Time) { a.Observation.AvailableAt = d.Add(time.Nanosecond) }, "missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, ds, rs := pullbackFixture(t)
			ds[0].Observation.Status = TrendEvidenceOpposes
			tc.mutate(&ds[0], p.Proposition.DecisionAt)
			r := pullbackTestEval(t, p, ds, rs)
			if r.State != TrendPullbackUnknown || r.ThesisCoverage.Expected != 2 || r.ThesisCoverage.Known != 1 || len(r.TriggeredFalsifierIDs) != 0 {
				t.Fatalf("invalid falsifier admission %+v", r)
			}
			for _, v := range r.ThesisEvidence {
				if v.ID == "driver-1" && v.Reason != tc.reason {
					t.Fatalf("reason %+v", v)
				}
			}
		})
	}
}

func TestTrendPullbackFutureAppendDuplicateAndDeterministicReorder(t *testing.T) {
	p, ds, rs := pullbackFixture(t)
	original := pullbackTestEval(t, p, ds, rs)
	d := p.Proposition.DecisionAt
	bad := ds[0]
	bad.Observation.AvailableAt = d.Add(time.Nanosecond)
	bad.Observation.Status = TrendEvidenceOpposes
	bad.Observation.Kind = "GARBAGE"
	bad.PlanSHA256 = ""
	bad2 := rs[0]
	bad2.AvailableAt = d.Add(time.Nanosecond)
	bad2.Value = "GARBAGE"
	bad2.AdverseExcursionFraction = math.NaN()
	bad2.PlanSHA256 = ""
	unknown := bad2
	unknown.ID = "unknown"
	future := pullbackTestEval(t, p, append(ds, bad), append(rs, bad2, unknown))
	if !reflect.DeepEqual(original, future) {
		t.Fatal("future append modified as-of result")
	}
	slices.Reverse(p.Requirements)
	slices.Reverse(p.Proposition.Drivers)
	slices.Reverse(ds)
	slices.Reverse(rs)
	if !reflect.DeepEqual(original, pullbackTestEval(t, p, ds, rs)) {
		t.Fatal("canonical reorder changed report")
	}
	// Visible contradictory duplicates: no order-dependent first-wins outcome.
	x := ds[0]
	x.Observation.Status = TrendEvidenceOpposes
	ds = append(ds, x)
	y := rs[0]
	y.Value = TrendPullbackBreach
	rs = append(rs, y)
	a := pullbackTestEval(t, p, ds, rs)
	slices.Reverse(ds)
	slices.Reverse(rs)
	b := pullbackTestEval(t, p, ds, rs)
	if !reflect.DeepEqual(a, b) || a.State != TrendPullbackUnknown || a.SurvivalStatus != "UNKNOWN" || a.ThesisCoverage.Known != 1 || a.RiskCoverage.Known != 2 {
		t.Fatalf("duplicate fail closed %+v", a)
	}
}

func TestTrendPullbackConflictAndFalsifierPolicy(t *testing.T) {
	p, ds, rs := pullbackFixture(t)
	// Price evidence cannot be promoted to a sole thesis-invalidating condition.
	p.Proposition.Drivers[0].Evidence[0].Kind = TrendPriceConfirmation
	if _, e := p.Digest(); e == nil {
		t.Fatal("price falsifier permitted")
	}
	p, ds, rs = pullbackFixture(t)
	p.Requirements[0].MaxAge = 0
	if _, e := p.Digest(); e == nil {
		t.Fatal("implicit freshness permitted")
	}
	p, ds, rs = pullbackFixture(t)
	p.EvidenceClass = "REAL"
	if _, e := p.Digest(); e == nil {
		t.Fatal("real world claim permitted")
	}
	p, ds, rs = pullbackFixture(t)
	// Different registered price observations disagree. They are retained
	// jointly as context stress, not collapsed into a causal invalidation.
	extra := p.Requirements[2]
	extra.ID = "price-alt"
	p.Requirements = append(p.Requirements, extra)
	pullbackTestRebind(t, p, ds, rs)
	o := *pullbackTestFind(t, rs, "price")
	o.ID = extra.ID
	o.Value = TrendPullbackPriceOutside
	rs = append(rs, o)
	r := pullbackTestEval(t, p, ds, rs)
	if r.State != TrendStress || r.ThesisStatus != TrendHypothesisSupported || r.PriceTolerance != "UNKNOWN" || r.ContextCoverage.Known != 5 || !slices.Contains(r.ConflictContextRoles, string(TrendPullbackPrice)) {
		t.Fatalf("lost context conflict %+v", r)
	}
	// A competing proxy assessment is not a causal driver falsifier; retain
	// T324.1 conflict and oppose but fail closed on the composite description.
	p, ds, rs = pullbackFixture(t)
	p.Proposition.Drivers[1].Evidence = append(p.Proposition.Drivers[1].Evidence, TrendEvidenceRequirement{ID: "proxy-2", Kind: TrendObservableProxy})
	extra = p.Requirements[1]
	extra.ID = "proxy-2"
	p.Requirements = append(p.Requirements, extra)
	pullbackTestRebind(t, p, ds, rs)
	a := ds[1]
	a.Observation.ID = "proxy-2"
	a.Observation.Kind = TrendObservableProxy
	a.Observation.Status = TrendEvidenceOpposes
	ds = append(ds, a)
	r = pullbackTestEval(t, p, ds, rs)
	if r.State != TrendPullbackUnknown || r.ThesisStatus != TrendHypothesisUnknown || !slices.Contains(r.ConflictDrivers, "d2") || !slices.Contains(r.CounterevidenceIDs, "proxy-2") || r.ThesisCoverage.Known != 3 {
		t.Fatalf("lost driver conflict %+v", r)
	}
}

func TestTrendPullbackAdmittedClockEvidenceAndNoInputMutation(t *testing.T) {
	p, ds, rs := pullbackFixture(t)
	originalDriver := ds[0].Observation
	originalContext := rs[0]
	d0, _ := p.Digest()
	r := pullbackTestEval(t, p, ds, rs)
	d1, _ := p.Digest()
	if d0 != d1 || ds[0].Observation != originalDriver || rs[0] != originalContext {
		t.Fatal("caller inputs mutated")
	}
	for _, v := range r.ContextEvidence {
		if v.ID == "price" && (!v.EventAt.Equal(originalContext.EventAt) || !v.ObservedAt.Equal(originalContext.ObservedAt) || !v.AvailableAt.Equal(originalContext.AvailableAt) || !v.ValidUntil.Equal(originalContext.ValidUntil)) {
			t.Fatalf("missing admitted clock evidence %+v", v)
		}
	}
	for _, v := range r.ThesisEvidence {
		if v.ID == "driver-1" && (!v.EventAt.Equal(originalDriver.EventAt) || !v.ObservedAt.Equal(originalDriver.ObservedAt) || !v.AvailableAt.Equal(originalDriver.AvailableAt) || !v.ValidUntil.Equal(originalDriver.ValidUntil)) {
			t.Fatalf("missing admitted thesis clocks %+v", v)
		}
	}
	rs[0].AvailableAt = p.Proposition.DecisionAt.Add(time.Second)
	r = pullbackTestEval(t, p, ds, rs)
	for _, v := range r.ContextEvidence {
		if v.ID == "price" && (!v.EventAt.IsZero() || v.SourceSHA256 != "" || v.HasAdverseExcursion) {
			t.Fatalf("invisible row leaked %+v", v)
		}
	}
}
