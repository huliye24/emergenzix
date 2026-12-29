package ktb

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/huliye24/emergenzix/platform/core/historical"
	"github.com/huliye24/emergenzix/platform/core/strategy"
)

func sn50TH(v string) string    { h := sha256.Sum256([]byte(v)); return hex.EncodeToString(h[:]) }
func sn50TF(v float64) *float64 { return &v }
func sn50TS(v string) *string   { return &v }

func sn50TestPlan(t *testing.T, kind string, assets []string, externalN int) SN50CohortPlan {
	t.Helper()
	if assets == nil {
		assets = []string{"BTC", "BTC", "BTC", "BTC"}
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cut := start.Add(time.Hour).Unix()
	metric := historical.SN50MetricSpec{Kind: kind, Direction: historical.SN50Lower, Version: "metric.v2", HorizonSeconds: 3600}
	if kind == historical.SN50DirectionAccuracy || kind == historical.SN50StateAccuracy {
		metric.Direction = historical.SN50Higher
	}
	if kind == historical.SN50StateAccuracy {
		metric.StateLabels = []string{"BULL", "BEAR", "NEUTRAL"}
	}
	mh, e := historical.SN50MetricSHA(metric)
	if e != nil {
		t.Fatal(e)
	}
	hr := historical.HistRequestV1{RequestID: "dispatch.1", Source: "synthetic.owner", Purpose: "frozen.research", Contract: "BTCUSDT", Start: start, End: start.Add(24 * time.Hour), DataCutoff: cut,
		StrategyVersion: "model.v1", EngineVersion: "engine.v1", Fee: .001, Risk: .01, Seed: "seed.7", Budget: 100,
		InputSummaries: map[string]string{"market": "synthetic", "policy": sn50TH("policy"), "costs": sn50TH("cost")}}
	m := historical.JLM1471Manifest{Request: hr, Spec: historical.JLM1471Spec{Schema: historical.JLM1471Schema, ExperimentID: "sn50.fixture", Version: "v1", HypothesisID: "H0", PreregistrationID: "pre.1", Market: "SYNTHETIC", TimeframeSeconds: 900, HorizonSeconds: 3600, DecisionAt: cut, DataAvailableAt: cut - 1,
		DataSnapshotSHA256: sn50TH("data"), CodeRevision: strings.Repeat("1", 40), ParameterSHA256: sn50TH("param"), FeatureVersion: "features.v1", FeatureSetSHA256: sn50TH("features"),
		CostModelSHA256: sn50TH("cost"), MetricSchemaSHA256: mh, SourceRefSHA256: sn50TH("source"), RightsRefSHA256: sn50TH("rights"), EvidenceClass: "SYNTHETIC", Split: "DEVELOPMENT",
		Features: []historical.JLM1471Feature{{ID: "price", ContentSHA256: sn50TH("feature.price"), EventAt: cut - 60, AvailableAt: cut - 1}}, BaselineIDs: []string{"mask.0"}}}
	p := SN50CohortPlan{Manifest: m, Metric: metric, WindowID: "window", PreregisteredAt: cut - 1, ReviewAt: start.Add(25 * time.Hour).Unix(), BootstrapSeed: 11, BlockLength: 1, Replicates: 16, ControlArmID: "control", MinExternalSources: 20}
	group := map[string][]string{}
	var fix []string
	for i, asset := range assets {
		id := fmt.Sprintf("sample.%d", i)
		fix = append(fix, id)
		group[asset] = append(group[asset], id)
		dir, state := "BULL", "CALM"
		if asset == "ETH" {
			dir, state = "BEAR", "STRESSED"
		}
		at := cut + int64(i)*900
		p.Keys = append(p.Keys, historical.SN50Key{SampleID: id, Asset: asset, WindowID: p.WindowID, DirectionStratum: dir, StateStratum: state,
			DataSHA: m.Spec.DataSnapshotSHA256, PathSHA: sn50TH("path." + id), DecisionAt: at, TargetAt: at + 3600, HorizonSeconds: 3600})
	}
	for _, ids := range group {
		if len(ids) < 2 {
			t.Fatal("fixture needs two samples per asset")
		}
		for i, id := range ids {
			p.Permutation = append(p.Permutation, SN50Permutation{id, ids[(i+1)%len(ids)]})
		}
	}
	ctrl, e := SN50PermutationSHA(p.Permutation)
	if e != nil {
		t.Fatal(e)
	}
	matrixArms := []strategy.KRAEX07ArmSpec{}
	for mask := 0; mask < 8; mask++ {
		id := fmt.Sprintf("mask.%d", mask)
		p.MaskArmIDs[mask] = id
		d, e := SN50MaskSpecSHA(mask, m.Spec.FeatureSetSHA256)
		if e != nil {
			t.Fatal(e)
		}
		role, cmp, mrole := "CANDIDATE", "mask.0", strategy.KRAEX07RoleCandidate
		if mask == 0 {
			role, cmp, mrole = "BASELINE", "", strategy.KRAEX07RoleBaseline
		}
		p.Manifest.Spec.Arms = append(p.Manifest.Spec.Arms, historical.JLM1471Arm{ID: id, Role: role, SpecSHA256: d, CompareTo: cmp})
		matrixArms = append(matrixArms, strategy.KRAEX07ArmSpec{ArmID: id, Role: mrole})
	}
	p.Manifest.Spec.Arms = append(p.Manifest.Spec.Arms, historical.JLM1471Arm{ID: p.ControlArmID, Role: "NEGATIVE_CONTROL", SpecSHA256: ctrl, CompareTo: "mask.0"})
	matrixArms = append(matrixArms, strategy.KRAEX07ArmSpec{ArmID: p.ControlArmID, Role: strategy.KRAEX07RoleCandidate})
	p.Manifest.Spec.PairedMatrix = strategy.KRAEX07Manifest{ExperimentID: m.Spec.ExperimentID, CompletenessEvidenceID: "h57.fixture", WorldID: "world", WorldManifestSHA256: sn50TH("world"),
		DataSnapshotID: m.Spec.DataSnapshotSHA256, WindowStartUTC: hr.Start, WindowEndUTC: hr.End, CostModelID: m.Spec.CostModelSHA256, EvaluationSchemaID: mh,
		Arms: matrixArms, Seeds: []uint64{7}, FixtureIDs: fix, Attempt: 1, Source: hr.Source, AvailableAtUTC: time.Unix(cut-1, 0).UTC()}
	p.Manifest.Spec.PairedMatrixSHA256, e = historical.JLM1471PairedMatrixDigest(p.Manifest.Spec.PairedMatrix)
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < externalN; i++ {
		s := fmt.Sprintf("ext.%d", i)
		p.ExternalSources = append(p.ExternalSources, SN50ExternalSource{SourceID: s, IndependenceID: "group." + s, SourceRefSHA: sn50TH("ref." + s), ModelVersion: "external.model", FeatureVersion: "external.features"})
	}
	if _, e := SN50CohortSHA(p); e != nil {
		t.Fatal("test plan invalid", e)
	}
	return p
}
func sn50TestLabel(k historical.SN50Key, up bool) historical.SN50Label {
	r, state := -.1, "BEAR"
	if up {
		r, state = .1, "BULL"
	}
	return historical.SN50Label{Key: k, EvidenceSHA: sn50TH("label." + k.SampleID), Status: historical.SN50Complete, AvailableAt: k.TargetAt + 1,
		Price: sn50TF(100), Return: sn50TF(r), State: sn50TS(state)}
}
func sn50TestPrediction(k historical.SN50Key, source, model, features, ev string, up bool, price float64) *historical.SN50Prediction {
	r, state := -.1, "BEAR"
	if up {
		r, state = .1, "BULL"
	}
	return &historical.SN50Prediction{Key: k, SourceID: source, ModelVersion: model, FeatureVersion: features, EvidenceSHA: ev,
		FeatureEventAt: k.DecisionAt - 10, FeatureObservedAt: k.DecisionAt - 5, FeatureAvailableAt: k.DecisionAt, IssuedAt: k.DecisionAt,
		Price: sn50TF(price), Return: sn50TF(r), State: sn50TS(state)}
}

type sn50TestReceipts struct {
	sha      string
	labels   []historical.SN50Label
	arms     []SN50ArmReceipt
	external []SN50ExternalReceipt
	economic []SN50EconomicReceipt
}

func sn50TestInputs(t *testing.T, p SN50CohortPlan) sn50TestReceipts {
	t.Helper()
	h, e := SN50CohortSHA(p)
	if e != nil {
		t.Fatal(e)
	}
	out := sn50TestReceipts{sha: h}
	for i, k := range p.Keys {
		up := i%2 == 0
		out.labels = append(out.labels, sn50TestLabel(k, up))
		for mask := 0; mask < 8; mask++ {
			d, e := SN50MaskSpecSHA(mask, p.Manifest.Spec.FeatureSetSHA256)
			if e != nil {
				t.Fatal(e)
			}
			ev := sn50TH(fmt.Sprintf("arm.%s.%d", k.SampleID, mask))
			guess, price, net := up, 105., -.01
			if mask == 0 {
				guess, price, net = !up, 110, .01
			}
			pred := sn50TestPrediction(k, p.Manifest.Request.Source, p.Manifest.Request.StrategyVersion, p.Manifest.Spec.FeatureVersion, ev, guess, price)
			pred.FeatureEventAt = p.Manifest.Request.DataCutoff - 10
			pred.FeatureObservedAt = p.Manifest.Request.DataCutoff - 5
			pred.FeatureAvailableAt = p.Manifest.Request.DataCutoff
			out.arms = append(out.arms, SN50ArmReceipt{Key: k, PlanSHA: h, ArmID: p.MaskArmIDs[mask], ArmSpecSHA: d, EvidenceSHA: ev, Status: historical.SN50Complete, Mask: mask, Prediction: pred})
			out.economic = append(out.economic, SN50EconomicReceipt{Key: k, PlanSHA: h, ArmID: p.MaskArmIDs[mask], ArmSpecSHA: d, CostModelSHA: p.Manifest.Spec.CostModelSHA256,
				EvidenceSHA: sn50TH(fmt.Sprintf("economic.%s.%d", k.SampleID, mask)), Status: historical.SN50Complete, Mask: mask, AvailableAt: k.TargetAt + 1, NetReturn: sn50TF(net)})
		}
		for _, s := range p.ExternalSources {
			ev := sn50TH("external." + s.SourceID + "." + k.SampleID)
			out.external = append(out.external, SN50ExternalReceipt{Key: k, PlanSHA: h, SourceID: s.SourceID, EvidenceSHA: ev, Status: historical.SN50Complete,
				Prediction: sn50TestPrediction(k, s.SourceID, s.ModelVersion, s.FeatureVersion, ev, up, 100)})
		}
	}
	return out
}
func sn50Compare(t *testing.T, p SN50CohortPlan, x sn50TestReceipts) SN50Comparison {
	t.Helper()
	r, e := CompareSynthScoresV2(p, x.sha, x.labels, x.arms, x.external, x.economic)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestCompareSynthScoresLegacyFailClosed(t *testing.T) {
	res, e := CompareSynthScores([]Sample{{Scores: map[int]float64{0: 10, 1: 2}}}, nil, nil)
	if e == nil || res.DiscardReasons["explicit_metric_and_cohort_required"] != 1 || len(res.DailyWinRate) != 0 {
		t.Fatal("legacy implicit direction accepted")
	}
}
func TestSN50EightMaskDirectionControlAndEconomicSeparation(t *testing.T) {
	p := sn50TestPlan(t, historical.SN50DirectionAccuracy, nil, 0)
	x := sn50TestInputs(t, p)
	r := sn50Compare(t, p, x)
	if r.Status != SN50FixtureOnly || r.Matched != 4 || r.MetricClass != "PREDICTION" || len(r.Strata) != 1 {
		t.Fatalf("%+v", r)
	}
	s := r.Strata[0]
	for i := 0; i < 8; i++ {
		a, c, e := s.Masks[i], s.ControlMasks[i], s.Economic[i]
		if a.Expected != 4 || a.Scored != 4 || a.Matched != 4 || !a.MeanKnown || !a.UncertaintyKnown ||
			c.Matched != 4 || !c.MeanKnown || !e.MeanKnown || e.Matched != 4 {
			t.Fatalf("arm %d incomplete", i)
		}
		if i > 0 && (a.MeanDelta != 1 || a.P025 != 1 || a.P975 != 1 || c.MeanDelta != -1 || math.Abs(e.MeanNetDelta+.02) > 1e-12) {
			t.Fatalf("direction/control/economic conflated: %d %+v %+v %+v", i, a, c, e)
		}
		if i > 0 && a.Pairs[0].Difference.RelativeKnown {
			t.Fatal("zero baseline became percent gain")
		}
	}
	if s.External.Status != SN50Unavailable || len(s.External.Ranking) != 0 {
		t.Fatal("missing external sources ranked")
	}
	// No cost ledger changes the prediction score.
	x.economic = x.economic[:len(x.economic)-1]
	y := sn50Compare(t, p, x).Strata[0]
	if y.Masks[7].MeanDelta != 1 || y.EconomicStatus != SN50Unavailable || y.EconomicMatched != 3 {
		t.Fatal("economic missingness contaminated prediction")
	}
}
func TestSN50LowerBetterAndNoGain(t *testing.T) {
	p := sn50TestPlan(t, historical.SN50PriceMAPE, nil, 0)
	x := sn50TestInputs(t, p)
	r := sn50Compare(t, p, x).Strata[0]
	if !r.Masks[1].MeanKnown || r.Masks[1].MeanDelta != 5 || r.Masks[1].Pairs[0].Difference.RelativePct != 50 {
		t.Fatalf("low-better direction wrong %+v", r.Masks[1])
	}
	for i := range x.arms {
		x.arms[i].Prediction.Price = sn50TF(110)
	}
	r = sn50Compare(t, p, x).Strata[0]
	if !r.Masks[1].MeanKnown || r.Masks[1].MeanDelta != 0 || r.Masks[1].P025 != 0 || r.Masks[1].P975 != 0 {
		t.Fatalf("zero improvement lost %+v", r.Masks[1])
	}
}
func TestSN50MissingMaskFailedAndWrongVersion(t *testing.T) {
	for _, tc := range []struct {
		name string
		mut  func(*sn50TestReceipts)
	}{
		{"absent mask", func(x *sn50TestReceipts) { x.arms = append(x.arms[:7], x.arms[8:]...) }},
		{"failed mask", func(x *sn50TestReceipts) {
			x.arms[7].Status = historical.SN50Failed
			x.arms[7].Reason = "fixture_failure"
			x.arms[7].Prediction = nil
		}},
		{"wrong version", func(x *sn50TestReceipts) { x.arms[7].Prediction.ModelVersion = "wrong" }},
		{"negative sentinel", func(x *sn50TestReceipts) { x.arms[7].Prediction.Return = sn50TF(-999) }},
		{"nonfinite", func(x *sn50TestReceipts) { x.arms[7].Prediction.Return = sn50TF(math.NaN()) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := sn50TestPlan(t, historical.SN50DirectionAccuracy, nil, 0)
			x := sn50TestInputs(t, p)
			tc.mut(&x)
			r := sn50Compare(t, p, x)
			s := r.Strata[0]
			if r.Status != SN50Hold || r.Expected != 4 || r.Matched != 3 || s.Masks[7].Scored != 3 {
				t.Fatalf("missing group silently mixed: %+v", r)
			}
			for i, a := range s.Masks {
				if len(a.Cells) != 4 || len(a.Pairs) != 3 || a.Matched != 3 || a.Pairs[0].Key.SampleID == "sample.0" || len(a.DiscardReasons) == 0 {
					t.Fatalf("arm %d incomplete denominator %+v", i, a)
				}
			}
		})
	}
}
func TestSN50InvalidBindingsAndPlan(t *testing.T) {
	for _, tc := range []struct {
		name string
		mut  func(*sn50TestReceipts)
	}{
		{"duplicate key-mask", func(x *sn50TestReceipts) { x.arms[1] = x.arms[0] }},
		{"wrong window", func(x *sn50TestReceipts) { x.arms[1].Key.WindowID = "wrong" }},
		{"wrong plan", func(x *sn50TestReceipts) { x.arms[1].PlanSHA = sn50TH("wrong") }},
		{"wrong feature mask spec", func(x *sn50TestReceipts) { x.arms[1].ArmSpecSHA = x.arms[0].ArmSpecSHA }},
		{"duplicate evidence", func(x *sn50TestReceipts) { x.arms[1].EvidenceSHA = x.arms[0].EvidenceSHA }},
		{"duplicate label key", func(x *sn50TestReceipts) { x.labels[1] = x.labels[0] }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := sn50TestPlan(t, historical.SN50DirectionAccuracy, nil, 0)
			x := sn50TestInputs(t, p)
			tc.mut(&x)
			r, e := CompareSynthScoresV2(p, x.sha, x.labels, x.arms, x.external, x.economic)
			if e == nil || r.Status != "INVALID" || len(r.Strata) != 0 {
				t.Fatalf("invalid evidence yielded comparison %+v", r)
			}
		})
	}
	for _, mut := range []func(*SN50CohortPlan){
		func(p *SN50CohortPlan) { p.Keys[1] = p.Keys[0] },
		func(p *SN50CohortPlan) { p.Keys[1].HorizonSeconds++ },
		func(p *SN50CohortPlan) { p.Metric.Direction = historical.SN50Lower },
		func(p *SN50CohortPlan) { p.Permutation[0].DonorID = p.Permutation[0].SampleID },
		func(p *SN50CohortPlan) { p.Manifest.Spec.Split = "SEALED_OOS" },
		func(p *SN50CohortPlan) { p.PreregisteredAt = p.Keys[0].DecisionAt + 1 },
	} {
		p := sn50TestPlan(t, historical.SN50DirectionAccuracy, nil, 0)
		mut(&p)
		if _, e := SN50CohortSHA(p); e == nil {
			t.Fatal("invalid frozen plan accepted")
		}
	}
}
func TestSN50ExternalIndependentCoverageAndMetricRanking(t *testing.T) {
	p := sn50TestPlan(t, historical.SN50DirectionAccuracy, nil, 20)
	x := sn50TestInputs(t, p)
	s := sn50Compare(t, p, x).Strata[0].External
	if s.Status != SN50FixtureOnly || len(s.Ranking) != 21 || s.Ranking[0].Rank != 1 || !s.Ranking[20].OwnBaseline ||
		s.Ranking[20].Rank != 21 || s.Ranking[20].MeanScore != 0 {
		t.Fatalf("matched external panel %+v", s)
	}
	x.external = x.external[:len(x.external)-1]
	s = sn50Compare(t, p, x).Strata[0].External
	if s.Status != SN50Unavailable || len(s.Ranking) != 0 {
		t.Fatal("partial source coverage ranked")
	}
	p = sn50TestPlan(t, historical.SN50PriceMAPE, nil, 19)
	s = sn50Compare(t, p, sn50TestInputs(t, p)).Strata[0].External
	if s.Status != SN50Unavailable || len(s.Ranking) != 0 {
		t.Fatal("insufficient distinct sources ranked")
	}
	p = sn50TestPlan(t, historical.SN50PriceMAPE, nil, 20)
	s = sn50Compare(t, p, sn50TestInputs(t, p)).Strata[0].External
	if s.Status != SN50FixtureOnly || s.Ranking[0].MeanScore != 0 || !s.Ranking[20].OwnBaseline || s.Ranking[20].MeanScore != 10 {
		t.Fatal("lower external score direction wrong")
	}
	p.ExternalSources[1].IndependenceID = p.ExternalSources[0].IndependenceID
	if _, e := SN50CohortSHA(p); e == nil {
		t.Fatal("multiple aliases counted as independent")
	}
}
func TestSN50StratificationDeterministicNoMutation(t *testing.T) {
	p := sn50TestPlan(t, historical.SN50DirectionAccuracy, []string{"ETH", "BTC", "ETH", "BTC"}, 0)
	x := sn50TestInputs(t, p)
	r := sn50Compare(t, p, x)
	if len(r.Strata) != 2 || r.Strata[0].Stratum.Asset != "BTC" || r.Strata[0].Stratum.MarketState != "CALM" ||
		r.Strata[1].Stratum.Asset != "ETH" || r.Strata[1].Stratum.Direction != "BEAR" || r.Strata[0].Expected != 2 || r.Strata[1].Matched != 2 {
		t.Fatalf("strata lost %+v", r)
	}
	before := append([]historical.SN50Key(nil), p.Keys...)
	for i, j := 0, len(x.arms)-1; i < j; i, j = i+1, j-1 {
		x.arms[i], x.arms[j] = x.arms[j], x.arms[i]
	}
	for i, j := 0, len(p.Keys)-1; i < j; i, j = i+1, j-1 {
		p.Keys[i], p.Keys[j] = p.Keys[j], p.Keys[i]
	}
	h, e := SN50CohortSHA(p)
	if e != nil || h != x.sha || !reflect.DeepEqual(r, sn50Compare(t, p, x)) {
		t.Fatal("order changed frozen output")
	}
	for i := range before {
		if p.Keys[i] != before[len(before)-1-i] {
			t.Fatal("caller roster reordered")
		}
	}
}

func TestSN50FrozenManifestFeatureCutoff(t *testing.T) {
	p := sn50TestPlan(t, historical.SN50DirectionAccuracy, nil, 0)
	x := sn50TestInputs(t, p)
	r := x.arms[15].Prediction // sample.1 mask 7; its own decision is later
	r.FeatureAvailableAt = p.Manifest.Request.DataCutoff + 1
	got := sn50Compare(t, p, x)
	if got.Status != SN50Hold || got.Matched != 3 || got.Strata[0].Masks[7].Cells[1].Reason != "FROZEN_FEATURE_CUTOFF" {
		t.Fatalf("later revision admitted under earlier frozen manifest: %+v", got)
	}
}

func TestSN50InsufficientBootstrapIsExplicit(t *testing.T) {
	p := sn50TestPlan(t, historical.SN50PriceMAPE, nil, 0)
	p.BlockLength = 5
	x := sn50TestInputs(t, p)
	a := sn50Compare(t, p, x).Strata[0].Masks[1]
	if !a.MeanKnown || a.UncertaintyKnown || a.UncertaintyReason == "" {
		t.Fatalf("uncertainty manufactured %+v", a)
	}
}
