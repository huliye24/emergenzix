package historical

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const materialEpoch int64 = 1735689600

func materialTestDigest(i int) string { return fmt.Sprintf("%064x", i) }
func materialTestPlan() TrendMaterialityPlan {
	p := TrendMaterialityPlan{PreregistrationID: "research-1458", EvaluatorSHA256: materialTestDigest(1), FeatureVersion: "v1", PreregisteredAtUTC: materialEpoch - 1, FrozenAtUTC: materialEpoch, EvidenceClass: "SYNTHETIC",
		Features: []TrendMaterialityFeature{{"flow", false, 60}, {"noise", false, 60}, {"tail", true, 60}},
		Groups:   []TrendMaterialityGroup{{"drop-noise", []string{"noise"}}, {"drop-flow-tail", []string{"flow", "tail"}}, {"drop-tail", []string{"tail"}}}}
	for i := 0; i < 3; i++ {
		t := materialEpoch + int64(100+i*100)
		s := TrendMaterialitySample{ID: fmt.Sprintf("sample-%d", i), Condition: []string{"bull", "bear", "bear"}[i], RareRisk: i == 2, WorldID: fmt.Sprintf("world-%d", i), WorldSHA256: materialTestDigest(10 + i), Instrument: "SYNTH", Direction: TrendUp, DecisionAtUTC: t, PropositionID: "thesis", PropositionVersion: "v1"}
		for j, f := range p.Features {
			s.Inputs = append(s.Inputs, TrendMaterialityInput{f.ID, materialTestDigest(20 + i*3 + j), t - 2, t - 1, t - 1})
		}
		p.Samples = append(p.Samples, s)
	}
	return p
}
func materialTestReceipts(t *testing.T, p TrendMaterialityPlan) []TrendMaterialityReceipt {
	t.Helper()
	d, e := p.Digest()
	if e != nil {
		t.Fatal(e)
	}
	groups := append([]TrendMaterialityGroup{{ID: TrendMaterialityBaseline}}, p.Groups...)
	var rs []TrendMaterialityReceipt
	for _, s := range p.Samples {
		for _, g := range groups {
			r := TrendMaterialityReceipt{PlanSHA256: d, ReceiptSHA256: materialTestDigest(100 + len(rs)), SampleID: s.ID, ArmID: g.ID, WorldSHA256: s.WorldSHA256, EvaluatorSHA256: p.EvaluatorSHA256, PropositionID: s.PropositionID, PropositionVersion: s.PropositionVersion, DecisionAtUTC: s.DecisionAtUTC, AvailableAtUTC: s.DecisionAtUTC + 1, Status: "COMPLETE", Decision: "HOLD", Thesis: TrendHypothesisSupported, Risk: "CLEAR"}
			for _, f := range s.Inputs {
				if !slices.Contains(g.Removed, f.FeatureID) {
					r.Inputs = append(r.Inputs, f)
				}
			}
			rs = append(rs, r)
		}
	}
	return rs
}
func materialTestReport(t *testing.T, p TrendMaterialityPlan, rs []TrendMaterialityReceipt) TrendMaterialityReport {
	t.Helper()
	r, e := EvaluateTrendFeatureMateriality(p, materialEpoch+1000, rs)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func materialTestGroup(t *testing.T, r TrendMaterialityReport, id string) TrendMaterialityGroupReport {
	t.Helper()
	for _, g := range r.Groups {
		if g.ID == id {
			return g
		}
	}
	t.Fatal("missing group", id)
	return TrendMaterialityGroupReport{}
}
func materialTestIndex(t *testing.T, rs []TrendMaterialityReceipt, s, g string) int {
	t.Helper()
	for i, r := range rs {
		if r.SampleID == s && r.ArmID == g {
			return i
		}
	}
	t.Fatal("missing receipt", s, g)
	return -1
}
func TestTrendMaterialityObservedGroupsAndRareTail(t *testing.T) {
	p := materialTestPlan()
	rs := materialTestReceipts(t, p)
	// Singleton noise has no state effect; grouped ablation changes all contexts;
	// tail feature only matters in a rare, predeclared risk condition.
	for i := range rs {
		if rs[i].ArmID == "drop-flow-tail" {
			rs[i].Thesis = TrendHypothesisInvalidated
			rs[i].Decision = "EXIT"
		}
		if rs[i].ArmID == "drop-tail" && rs[i].SampleID == "sample-2" {
			rs[i].Risk = "BREACH"
		}
	}
	r := materialTestReport(t, p, rs)
	n := materialTestGroup(t, r, "drop-noise")
	if n.Class != TrendRedundant || n.Counts.Matched != 3 || n.Counts.Unchanged != 3 || !strings.Contains(n.Reason, "not_information_value") {
		t.Fatalf("noise %+v", n)
	}
	g := materialTestGroup(t, r, "drop-flow-tail")
	if g.Class != TrendMaterial || g.Counts.Changed != 3 || g.Counts.ThesisChanged != 3 || g.Counts.DecisionChanged != 3 || !g.Protected {
		t.Fatalf("group %+v", g)
	}
	tail := materialTestGroup(t, r, "drop-tail")
	if tail.Class != TrendConditional || tail.Counts.RiskChanged != 1 || tail.RareRiskCounts.Changed != 1 || tail.RareRiskCounts.Expected != 1 || !tail.Protected || len(tail.Strata) != 3 {
		t.Fatalf("tail %+v", tail)
	}
	// No rare-risk observations: daily no-change cannot establish redundancy
	// for a protected feature, even though ordinary coverage is complete.
	p.Samples = p.Samples[:2]
	rs = materialTestReceipts(t, p)
	r = materialTestReport(t, p, rs)
	tail = materialTestGroup(t, r, "drop-tail")
	if tail.Class != TrendMaterialityUnknown || tail.Counts.Matched != 2 || tail.Reason != "protected_feature_without_rare_risk_coverage" {
		t.Fatalf("protected %+v", tail)
	}
}
func TestTrendMaterialityMissingFailedConflictInvalidDenominator(t *testing.T) {
	p := materialTestPlan()
	rs := materialTestReceipts(t, p)
	i := materialTestIndex(t, rs, "sample-0", TrendMaterialityBaseline)
	rs[i].Status = "FAILED"
	rs[i].Decision = ""
	rs[i].Thesis = ""
	rs[i].Risk = ""
	i = materialTestIndex(t, rs, "sample-1", "drop-noise")
	rs[i].Thesis = TrendHypothesisConflict
	i = materialTestIndex(t, rs, "sample-2", "drop-noise")
	rs = append(rs[:i], rs[i+1:]...)
	i = materialTestIndex(t, rs, "sample-1", "drop-flow-tail")
	rs[i].WorldSHA256 = materialTestDigest(999)
	r := materialTestReport(t, p, rs)
	n := materialTestGroup(t, r, "drop-noise")
	if n.Class != TrendMaterialityUnknown || n.Counts.Expected != 3 || n.Counts.Matched != 0 || n.Counts.Failed != 1 || n.Counts.Unknown != 1 || n.Counts.Missing != 1 {
		t.Fatalf("denominator %+v", n)
	}
	g := materialTestGroup(t, r, "drop-flow-tail")
	if g.Counts.Expected != 3 || g.Counts.Failed != 1 || g.Counts.Invalid != 1 || g.Counts.Matched != 1 || g.Class != TrendMaterialityUnknown {
		t.Fatalf("invalid %+v", g)
	}
}
func TestTrendMaterialityPITFutureAppendAndPending(t *testing.T) {
	p := materialTestPlan()
	rs := materialTestReceipts(t, p)
	review := materialEpoch + 150
	a, e := EvaluateTrendFeatureMateriality(p, review, rs[:4])
	if e != nil {
		t.Fatal(e)
	}
	future := rs[0]
	future.AvailableAtUTC = review + 1
	future.Status = "garbage"
	future.Inputs = nil
	unknown := future
	unknown.SampleID = "not-registered"
	unknown.ArmID = "bad"
	b, e := EvaluateTrendFeatureMateriality(p, review, append(append([]TrendMaterialityReceipt{}, rs...), future, unknown))
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("future append changed review\n%+v\n%+v", a, b)
	}
	g := materialTestGroup(t, b, "drop-noise")
	if g.Counts.Expected != 3 || g.Counts.Matched != 1 || g.Counts.Unknown != 2 || g.Class != TrendMaterialityUnknown {
		t.Fatalf("pending %+v", g)
	}
}
func TestTrendMaterialityDuplicateOwnershipOrderIndependence(t *testing.T) {
	p := materialTestPlan()
	rs := materialTestReceipts(t, p)
	ia := materialTestIndex(t, rs, "sample-0", "drop-noise")
	ib := materialTestIndex(t, rs, "sample-1", "drop-noise")
	duplicate := rs[ia]
	duplicate.ReceiptSHA256 = rs[ib].ReceiptSHA256
	x := append(append([]TrendMaterialityReceipt{}, rs...), duplicate)
	a := materialTestReport(t, p, x)
	slices.Reverse(x)
	b := materialTestReport(t, p, x)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("transport reordering changed duplicate result")
	}
	g := materialTestGroup(t, a, "drop-noise")
	if g.Counts.Invalid != 2 || g.Counts.Matched != 1 || g.Class != TrendMaterialityUnknown {
		t.Fatalf("duplicate laundering %+v", g)
	}
	// A bad action doesn't erase the identity of an otherwise bound receipt.
	rs[ia].Decision = "BAD"
	rs[ia].ReceiptSHA256 = rs[ib].ReceiptSHA256
	g = materialTestGroup(t, materialTestReport(t, p, rs), "drop-noise")
	if g.Counts.Invalid != 2 {
		t.Fatalf("bound malformed owner %+v", g)
	}
}
func TestTrendMaterialityExactInputAndVisibleBadReceipt(t *testing.T) {
	p := materialTestPlan()
	for _, tc := range []struct {
		name   string
		mutate func(*TrendMaterialityReceipt)
	}{
		{"substitute-value", func(r *TrendMaterialityReceipt) { r.Inputs[0].ContentSHA256 = materialTestDigest(900) }},
		{"late-feature", func(r *TrendMaterialityReceipt) { r.Inputs[0].AvailableAtUTC = r.DecisionAtUTC + 1 }},
		{"wrong-evaluator", func(r *TrendMaterialityReceipt) { r.EvaluatorSHA256 = materialTestDigest(901) }},
		{"wrong-thesis", func(r *TrendMaterialityReceipt) { r.PropositionVersion = "v2" }},
		{"duplicate-feature", func(r *TrendMaterialityReceipt) { r.Inputs = append(r.Inputs, r.Inputs[0]) }},
		{"bad-available", func(r *TrendMaterialityReceipt) { r.AvailableAtUTC = 0 }},
		{"wrong-plan", func(r *TrendMaterialityReceipt) { r.PlanSHA256 = materialTestDigest(999) }},
		{"bad-risk", func(r *TrendMaterialityReceipt) { r.Risk = "SAFE" }},
		{"future-result-before-decision", func(r *TrendMaterialityReceipt) { r.AvailableAtUTC = r.DecisionAtUTC - 1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rs := materialTestReceipts(t, p)
			i := materialTestIndex(t, rs, "sample-0", "drop-noise")
			tc.mutate(&rs[i])
			g := materialTestGroup(t, materialTestReport(t, p, rs), "drop-noise")
			if g.Counts.Invalid != 1 || g.Counts.Expected != 3 || g.Class != TrendMaterialityUnknown {
				t.Fatalf("invalid %+v", g)
			}
		})
	}
	rs := materialTestReceipts(t, p)
	rogue := rs[0]
	rogue.SampleID = "unregistered"
	rs = append(rs, rogue)
	r := materialTestReport(t, p, rs)
	if r.RejectedVisibleReceipts != 1 || materialTestGroup(t, r, "drop-noise").Class != TrendMaterialityUnknown {
		t.Fatalf("unexpected visible %+v", r)
	}
}
func TestTrendMaterialityFrozenIdentityAndValidation(t *testing.T) {
	p := materialTestPlan()
	rs := materialTestReceipts(t, p)
	a := materialTestReport(t, p, rs)
	slices.Reverse(p.Samples)
	slices.Reverse(p.Groups)
	slices.Reverse(p.Features)
	for i := range p.Groups {
		slices.Reverse(p.Groups[i].Removed)
	}
	for i := range p.Samples {
		slices.Reverse(p.Samples[i].Inputs)
	}
	slices.Reverse(rs)
	b := materialTestReport(t, p, rs)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("canonical plan changed")
	}
	before := append([]TrendMaterialityFeature{}, p.Features...)
	_, _ = p.Digest()
	if !reflect.DeepEqual(before, p.Features) {
		t.Fatal("mutated caller")
	}
	d, _ := p.Digest()
	p.Samples[0].Condition = "different"
	d2, _ := p.Digest()
	if d == d2 {
		t.Fatal("condition not bound")
	}
	for _, tc := range []struct {
		name   string
		mutate func(*TrendMaterialityPlan)
	}{
		{"duplicate-group", func(p *TrendMaterialityPlan) { p.Groups[1].Removed = p.Groups[0].Removed }},
		{"duplicate-sample", func(p *TrendMaterialityPlan) {
			p.Samples[1].WorldID = p.Samples[0].WorldID
			p.Samples[1].WorldSHA256 = p.Samples[0].WorldSHA256
			p.Samples[1].DecisionAtUTC = p.Samples[0].DecisionAtUTC
			for i := range p.Samples[1].Inputs {
				p.Samples[1].Inputs[i].AvailableAtUTC = p.Samples[0].DecisionAtUTC - 1
				p.Samples[1].Inputs[i].EventAtUTC = p.Samples[0].DecisionAtUTC - 2
			}
		}},

		{"missed-preregistration", func(p *TrendMaterialityPlan) { p.PreregisteredAtUTC = p.Samples[0].DecisionAtUTC + 1 }},
		{"removed-feature-unknown", func(p *TrendMaterialityPlan) { p.Groups[0].Removed = []string{"other"} }},
		{"feature-duplicate", func(p *TrendMaterialityPlan) { p.Features[1].ID = p.Features[0].ID }},
		{"unknown-direction", func(p *TrendMaterialityPlan) { p.Samples[0].Direction = "FLAT" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := materialTestPlan()
			tc.mutate(&p)
			if _, e := p.Digest(); e == nil {
				t.Fatal("invalid plan passed")
			}
		})
	}
}

func TestTrendMaterialityStaleInputUnknown(t *testing.T) {
	p := materialTestPlan()
	p.Samples[0].Inputs[0].EventAtUTC -= 365 * 24 * 3600
	p.Samples[0].Inputs[0].ObservedAtUTC -= 365 * 24 * 3600
	p.Samples[0].Inputs[0].AvailableAtUTC -= 365 * 24 * 3600
	r := materialTestReport(t, p, materialTestReceipts(t, p))
	g := materialTestGroup(t, r, "drop-noise")
	if g.Class != TrendMaterialityUnknown || g.Counts.Unknown != 1 || g.Counts.Expected != 3 || g.Counts.Matched != 2 {
		t.Fatalf("stale input must remain UNKNOWN with full denominator: %+v", g)
	}
}

func TestTrendMaterialityInputFreshnessAndClockBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*TrendMaterialitySample)
		reason string
	}{
		{"stale-even-with-fresh-arrival", func(s *TrendMaterialitySample) { s.Inputs[0].EventAtUTC = s.DecisionAtUTC - 61 }, "stale_frozen_input"},
		{"invalid-observed-rollback", func(s *TrendMaterialitySample) { s.Inputs[0].ObservedAtUTC = s.Inputs[0].EventAtUTC - 1 }, "invalid_input_clock_or_digest"},
		{"observed-after-available", func(s *TrendMaterialitySample) { s.Inputs[0].ObservedAtUTC = s.DecisionAtUTC }, "invalid_input_clock_or_digest"},
		{"late-available", func(s *TrendMaterialitySample) { s.Inputs[0].AvailableAtUTC = s.DecisionAtUTC + 1 }, "input_unavailable_at_decision"},
		{"missing-observed", func(s *TrendMaterialitySample) { s.Inputs[0].ObservedAtUTC = 0 }, "invalid_input_clock_or_digest"},
		{"missing-input", func(s *TrendMaterialitySample) { s.Inputs = s.Inputs[1:] }, "missing_frozen_input"},
		{"bad-content", func(s *TrendMaterialitySample) { s.Inputs[0].ContentSHA256 = "bad" }, "invalid_input_clock_or_digest"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := materialTestPlan()
			tc.mutate(&p.Samples[0])
			rs := materialTestReceipts(t, p)
			g := materialTestGroup(t, materialTestReport(t, p, rs), "drop-flow-tail")
			if g.Class != TrendMaterialityUnknown || g.Counts.Expected != 3 || g.Counts.Unknown != 1 || g.Counts.Matched != 2 || !strings.Contains(g.Cells[0].Reason, tc.reason) {
				t.Fatalf("missing full denominator or reason: %+v", g)
			}
		})
	}
	p := materialTestPlan()
	s := &p.Samples[0]
	s.Inputs[0].EventAtUTC = s.DecisionAtUTC - p.Features[0].MaxAgeSeconds
	s.Inputs[0].AvailableAtUTC = s.DecisionAtUTC
	g := materialTestGroup(t, materialTestReport(t, p, materialTestReceipts(t, p)), "drop-noise")
	if g.Counts.Matched != 3 || g.Class != TrendRedundant {
		t.Fatalf("inclusive boundary rejected %+v", g)
	}
	for _, age := range []int64{0, -1} {
		p := materialTestPlan()
		p.Features[0].MaxAgeSeconds = age
		if _, e := p.Digest(); e == nil {
			t.Fatal("missing/invalid policy accepted")
		}
	}
}

func TestTrendMaterialityDesignVersusSyntheticBundleIdentity(t *testing.T) {
	p := materialTestPlan()
	a := materialTestReport(t, p, materialTestReceipts(t, p))
	// Later content and freeze changes bind bundle identity but not registered
	// design. A protocol/policy/roster change is a different design.
	p.Samples[0].WorldSHA256 = materialTestDigest(999)
	p.Samples[0].Inputs[0].ContentSHA256 = materialTestDigest(998)
	p.FrozenAtUTC++
	b := materialTestReport(t, p, materialTestReceipts(t, p))
	if a.DesignSHA256 != b.DesignSHA256 || a.PlanSHA256 == b.PlanSHA256 {
		t.Fatalf("wrong identity projection: %+v %+v", a, b)
	}
	p.Features[0].MaxAgeSeconds++
	c := materialTestReport(t, p, materialTestReceipts(t, p))
	if c.DesignSHA256 == b.DesignSHA256 || c.PlanSHA256 == b.PlanSHA256 {
		t.Fatal("freshness policy not preregistered")
	}
	p = materialTestPlan()
	p.EvidenceClass = "REAL"
	if _, e := p.Digest(); e == nil {
		t.Fatal("real evidence incorrectly admitted")
	}
	// A later synthetic freeze is not itself an earlier preregistration claim,
	// and no replay receipt may predate its declared bundle freeze.
	p = materialTestPlan()
	p.FrozenAtUTC = materialEpoch + 250
	r := materialTestReport(t, p, materialTestReceipts(t, p))
	g := materialTestGroup(t, r, "drop-noise")
	if g.Counts.Expected != 3 || g.Counts.Invalid != 2 || g.Counts.Matched != 1 || g.Class != TrendMaterialityUnknown {
		t.Fatalf("pre-freeze receipt accepted %+v", g)
	}
}

func TestTrendMaterialityUnboundDigestClaimCannotPoisonBoundOwner(t *testing.T) {
	p := materialTestPlan()
	rs := materialTestReceipts(t, p)
	a := materialTestIndex(t, rs, "sample-0", "drop-noise")
	b := materialTestIndex(t, rs, "sample-1", "drop-noise")
	rs[b].ReceiptSHA256 = rs[a].ReceiptSHA256
	rs[b].Inputs[0].ContentSHA256 = materialTestDigest(999)
	g := materialTestGroup(t, materialTestReport(t, p, rs), "drop-noise")
	if g.Counts.Expected != 3 || g.Counts.Invalid != 1 || g.Counts.Matched != 2 || g.Cells[0].Status != "COMPLETE" || g.Cells[1].Status != "INVALID" {
		t.Fatalf("unbound claim poisoned unrelated receipt %+v", g)
	}
}
