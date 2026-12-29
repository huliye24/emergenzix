package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/huliye24/emergenzix/platform/core/strategy"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func sn50TestNum(v float64) *float64 { return &v }
func sn50TestText(v string) *string  { return &v }
func sn50TestHash(c string) string   { return strings.Repeat(c, 64) }
func sn50TestMetric(kind string) SN50MetricSpec {
	d := SN50Lower
	if kind == SN50DirectionAccuracy || kind == SN50StateAccuracy {
		d = SN50Higher
	}
	m := SN50MetricSpec{Kind: kind, Direction: d, Version: "score.v2", HorizonSeconds: 3600}
	if kind == SN50StateAccuracy {
		m.StateLabels = []string{"BULL", "BEAR", "NEUTRAL"}
	}
	return m
}
func sn50TestPoint() (SN50Prediction, SN50Label, int64) {
	decision := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC).Unix()
	k := SN50Key{SampleID: "one", Asset: "BTC", WindowID: "window", DirectionStratum: "bull", StateStratum: "calm", DataSHA: sn50TestHash("a"), PathSHA: sn50TestHash("b"), DecisionAt: decision, TargetAt: decision + 3600, HorizonSeconds: 3600}
	p := SN50Prediction{Key: k, SourceID: "source", ModelVersion: "model.v1", FeatureVersion: "feature.v1", EvidenceSHA: sn50TestHash("c"),
		FeatureEventAt: decision - 10, FeatureObservedAt: decision - 5, FeatureAvailableAt: decision, IssuedAt: decision,
		Price: sn50TestNum(100.01), Return: sn50TestNum(.0001), State: sn50TestText("BULL")}
	l := SN50Label{Key: k, EvidenceSHA: sn50TestHash("d"), Status: SN50Complete, AvailableAt: k.TargetAt + 1,
		Price: sn50TestNum(99.99), Return: sn50TestNum(-.0001), State: sn50TestText("BEAR")}
	return p, l, l.AvailableAt + 1
}
func TestScoreSynthCrypto_ZeroScore(t *testing.T) {
	s := ScoreSynthCrypto{}
	r, e := s.Score([]float64{100, 101, 102}, []float64{100, 101, 102}, time.Unix(1000, 0).UTC())
	if e != nil || r.TotalPctError != 0 {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestScoreSynthCrypto_NonZeroScore(t *testing.T) {
	r, e := (ScoreSynthCrypto{}).Score([]float64{100, 100}, []float64{100, 200}, time.Unix(1000, 0).UTC())
	if e != nil || r.TotalPctError != 25 {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestScoreSynthCrypto_InvalidPath(t *testing.T) {
	for _, x := range []struct {
		name      string
		sim, real []float64
	}{
		{"length", []float64{1, 2}, []float64{1}},
		{"zero denominator", []float64{1}, []float64{0}},
		{"empty", nil, nil},
		{"negative sentinel", []float64{-1}, []float64{1}},
		{"negative settled", []float64{1}, []float64{-1}},
		{"NaN", []float64{math.NaN()}, []float64{1}},
		{"infinite", []float64{1}, []float64{math.Inf(1)}},
	} {
		t.Run(x.name, func(t *testing.T) {
			if _, e := (ScoreSynthCrypto{}).Score(x.sim, x.real, time.Unix(1000, 0).UTC()); e == nil {
				t.Fatal("invalid price path")
			}
		})
	}
}
func TestSN50SeparateForecastMetricsAndHorizon(t *testing.T) {
	p, l, review := sn50TestPoint()
	price := SN50ScoreForecast(sn50TestMetric(SN50PriceMAPE), p, l, review)
	direction := SN50ScoreForecast(sn50TestMetric(SN50DirectionAccuracy), p, l, review)
	ret := SN50ScoreForecast(sn50TestMetric(SN50ReturnMAE), p, l, review)
	state := SN50ScoreForecast(sn50TestMetric(SN50StateAccuracy), p, l, review)
	if !price.Known || price.Value >= 0.03 || !direction.Known || direction.Value != 0 ||
		!ret.Known || math.Abs(ret.Value-.0002) > 1e-12 || !state.Known || state.Value != 0 {
		t.Fatalf("different metric semantics conflated: %+v %+v %+v %+v", price, direction, ret, state)
	}
	p.Return = sn50TestNum(0)
	l.Return = sn50TestNum(0)
	if r := SN50ScoreForecast(sn50TestMetric(SN50DirectionAccuracy), p, l, review); !r.Known || r.Value != 1 {
		t.Fatal("explicit neutral direction not scored")
	}
	p.Return = nil
	if r := SN50ScoreForecast(sn50TestMetric(SN50DirectionAccuracy), p, l, review); r.Known || r.Status != SN50Unknown {
		t.Fatal("missing return imputed as zero")
	}
	m := sn50TestMetric(SN50PriceMAPE)
	m.HorizonSeconds++
	if r := SN50ScoreForecast(m, p, l, review); r.Known || r.Status != SN50Invalid {
		t.Fatal("wrong horizon")
	}
}
func TestSN50PITMaturityAndInvalidSentinels(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mut    func(*SN50Prediction, *SN50Label, *int64)
		status string
	}{
		{"late feature", func(p *SN50Prediction, l *SN50Label, r *int64) { p.FeatureAvailableAt = p.IssuedAt + 1 }, SN50Invalid},
		{"observed rollback", func(p *SN50Prediction, l *SN50Label, r *int64) { p.FeatureObservedAt = p.FeatureEventAt - 1 }, SN50Invalid},
		{"future issuance", func(p *SN50Prediction, l *SN50Label, r *int64) { p.IssuedAt++ }, SN50Invalid},
		{"premature label", func(p *SN50Prediction, l *SN50Label, r *int64) { l.AvailableAt = l.Key.TargetAt - 1 }, SN50Invalid},
		{"pending horizon", func(p *SN50Prediction, l *SN50Label, r *int64) {
			*r = l.Key.TargetAt - 1
			l.Return = sn50TestNum(math.NaN())
		}, SN50Pending},
		{"late label", func(p *SN50Prediction, l *SN50Label, r *int64) {
			l.AvailableAt = *r + 1
			l.Return = sn50TestNum(math.NaN())
		}, SN50Unknown},
		{"unknown label", func(p *SN50Prediction, l *SN50Label, r *int64) { l.AvailableAt = 0 }, SN50Unknown},
		{"negative sentinel", func(p *SN50Prediction, l *SN50Label, r *int64) { p.Return = sn50TestNum(-999) }, SN50Invalid},
		{"nonfinite forecast", func(p *SN50Prediction, l *SN50Label, r *int64) { p.Return = sn50TestNum(math.Inf(1)) }, SN50Invalid},
		{"nonfinite mature label", func(p *SN50Prediction, l *SN50Label, r *int64) { l.Return = sn50TestNum(math.NaN()) }, SN50Invalid},
		{"explicit failure", func(p *SN50Prediction, l *SN50Label, r *int64) {
			l.Status = SN50Failed
			l.Reason = "fixture_failure"
			l.Price = nil
			l.Return = nil
			l.State = nil
		}, SN50Failed},
		{"different key", func(p *SN50Prediction, l *SN50Label, r *int64) { l.Key.PathSHA = sn50TestHash("f") }, SN50Invalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, l, review := sn50TestPoint()
			tc.mut(&p, &l, &review)
			x := SN50ScoreForecast(sn50TestMetric(SN50ReturnMAE), p, l, review)
			if x.Known || x.Status != tc.status || x.Reason == "" {
				t.Fatalf("unexpected score %+v", x)
			}
		})
	}
}
func TestSN50MetricDirectionAndZeroDenominator(t *testing.T) {
	low := sn50TestMetric(SN50PriceMAPE)
	r, e := SN50PairedDifference(low, 10, 8)
	if e != nil || r.Delta != 2 || !r.RelativeKnown || r.RelativePct != 20 {
		t.Fatalf("%+v %v", r, e)
	}
	r, e = SN50PairedDifference(low, 0, 1)
	if e != nil || r.Delta != -1 || r.RelativeKnown {
		t.Fatalf("zero loss denominator imputed: %+v %v", r, e)
	}
	high := sn50TestMetric(SN50DirectionAccuracy)
	r, e = SN50PairedDifference(high, .5, 1)
	if e != nil || r.Delta != .5 || r.RelativePct != 100 {
		t.Fatalf("higher direction %+v %v", r, e)
	}
	r, e = SN50PairedDifference(high, 0, 0)
	if e != nil || r.Delta != 0 || r.RelativeKnown {
		t.Fatal("no gain at zero baseline is not unknown delta")
	}
	low.Direction = SN50Higher
	if _, e = SN50PairedDifference(low, 10, 8); e == nil {
		t.Fatal("wrong metric direction accepted")
	}
	if _, e = SN50PairedDifference(high, -1, 1); e == nil {
		t.Fatal("negative sentinel accepted")
	}
	if _, e = SN50PairedDifference(high, math.NaN(), 1); e == nil {
		t.Fatal("nonfinite accepted")
	}
}
func TestSN50FrozenPermutedControl(t *testing.T) {
	p, l, review := sn50TestPoint()
	donor := l
	donor.Key.SampleID = "two"
	donor.Key.PathSHA = sn50TestHash("e")
	donor.EvidenceSHA = sn50TestHash("f")
	donor.Return = sn50TestNum(.0001)
	m := sn50TestMetric(SN50DirectionAccuracy)
	x := SN50ScorePermutedLabel(m, p, l, donor, review)
	if !x.Known || x.Value != 1 {
		t.Fatalf("permutation diagnostic %+v", x)
	}
	donor.AvailableAt = review + 1
	if x = SN50ScorePermutedLabel(m, p, l, donor, review); x.Known || x.Status != SN50Unknown {
		t.Fatal("late donor used")
	}
	donor = l
	if x = SN50ScorePermutedLabel(m, p, l, donor, review); x.Known || x.Status != SN50Invalid {
		t.Fatal("self permutation accepted")
	}
}

func TestSN50UnresolvedStateIsNotAnAccurateForecast(t *testing.T) {
	p, l, review := sn50TestPoint()
	m := sn50TestMetric(SN50StateAccuracy)
	p.State = sn50TestText("UNKNOWN")
	l.State = sn50TestText("UNKNOWN")
	if r := SN50ScoreForecast(m, p, l, review); r.Known || r.Status != SN50Unknown {
		t.Fatalf("unknown state treated as accurate %+v", r)
	}
	m.StateLabels = append(m.StateLabels, "UNKNOWN")
	if _, e := SN50MetricSHA(m); e == nil {
		t.Fatal("unresolved state admitted as scored category")
	}
}

func sn50TH(v string) string    { h := sha256.Sum256([]byte(v)); return hex.EncodeToString(h[:]) }
func sn50TF(v float64) *float64 { return &v }
func sn50TS(v string) *string   { return &v }

func sn50TestPlan(t *testing.T, kind string, assets []string, externalN int) SN50CohortPlan {
	t.Helper()
	if assets == nil {
		assets = []string{"BTCUSDT", "BTCUSDT", "BTCUSDT", "BTCUSDT"}
	}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cut := start.Add(time.Hour).Unix()
	metric := SN50MetricSpec{Kind: kind, Direction: SN50Lower, Version: "metric.v2", HorizonSeconds: 3600}
	if kind == SN50DirectionAccuracy || kind == SN50StateAccuracy {
		metric.Direction = SN50Higher
	}
	if kind == SN50StateAccuracy {
		metric.StateLabels = []string{"BULL", "BEAR", "NEUTRAL"}
	}
	mh, e := SN50MetricSHA(metric)
	if e != nil {
		t.Fatal(e)
	}
	hr := HistRequestV1{RequestID: "dispatch.1", Source: "synthetic.owner", Purpose: "frozen.research", Contract: assets[0], Start: start, End: start.Add(24 * time.Hour), DataCutoff: cut,
		StrategyVersion: "model.v1", EngineVersion: "engine.v1", Fee: .001, Risk: .01, Seed: "seed.7", Budget: 100,
		InputSummaries: map[string]string{"market": "synthetic", "policy": sn50TH("policy"), "costs": sn50TH("cost")}}
	m := JLM1471Manifest{Request: hr, Spec: JLM1471Spec{Schema: JLM1471Schema, ExperimentID: "sn50.fixture", Version: "v1", HypothesisID: "H0", PreregistrationID: "pre.1", Market: "SYNTHETIC", TimeframeSeconds: 900, HorizonSeconds: 3600, DecisionAt: cut, DataAvailableAt: cut - 1,
		DataSnapshotSHA256: sn50TH("data"), CodeRevision: strings.Repeat("1", 40), ParameterSHA256: sn50TH("param"), FeatureVersion: "features.v1", FeatureSetSHA256: sn50TH("features"),
		CostModelSHA256: sn50TH("cost"), MetricSchemaSHA256: mh, SourceRefSHA256: sn50TH("source"), RightsRefSHA256: sn50TH("rights"), EvidenceClass: "SYNTHETIC", Split: "DEVELOPMENT",
		Features: []JLM1471Feature{{ID: "price", ContentSHA256: sn50TH("feature.price"), EventAt: cut - 60, AvailableAt: cut - 1}}, BaselineIDs: []string{"mask.0"}}}
	p := SN50CohortPlan{Manifest: m, Metric: metric, WindowID: "window", PreregisteredAt: cut - 1, ReviewAt: start.Add(25 * time.Hour).Unix(), BootstrapSeed: 11, BlockLength: 1, Replicates: 16, ControlArmID: "control", MinExternalSources: 20}
	group := map[string][]string{}
	var fix []string
	for i, asset := range assets {
		id := fmt.Sprintf("sample.%d", i)
		fix = append(fix, id)
		group[asset] = append(group[asset], id)
		dir, state := "BULL", "CALM"
		at := cut + int64(i)*900
		p.Keys = append(p.Keys, SN50Key{SampleID: id, Asset: asset, WindowID: p.WindowID, DirectionStratum: dir, StateStratum: state,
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
		p.Manifest.Spec.Arms = append(p.Manifest.Spec.Arms, JLM1471Arm{ID: id, Role: role, SpecSHA256: d, CompareTo: cmp})
		matrixArms = append(matrixArms, strategy.KRAEX07ArmSpec{ArmID: id, Role: mrole})
	}
	p.Manifest.Spec.Arms = append(p.Manifest.Spec.Arms, JLM1471Arm{ID: p.ControlArmID, Role: "NEGATIVE_CONTROL", SpecSHA256: ctrl, CompareTo: "mask.0"})
	matrixArms = append(matrixArms, strategy.KRAEX07ArmSpec{ArmID: p.ControlArmID, Role: strategy.KRAEX07RoleCandidate})
	p.Manifest.Spec.PairedMatrix = strategy.KRAEX07Manifest{ExperimentID: m.Spec.ExperimentID, CompletenessEvidenceID: "h57.fixture", WorldID: "world", WorldManifestSHA256: sn50TH("world"),
		DataSnapshotID: m.Spec.DataSnapshotSHA256, WindowStartUTC: hr.Start, WindowEndUTC: hr.End, CostModelID: m.Spec.CostModelSHA256, EvaluationSchemaID: mh,
		Arms: matrixArms, Seeds: []uint64{7}, FixtureIDs: fix, Attempt: 1, Source: hr.Source, AvailableAtUTC: time.Unix(cut-1, 0).UTC()}
	p.Manifest.Spec.PairedMatrixSHA256, e = JLM1471PairedMatrixDigest(p.Manifest.Spec.PairedMatrix)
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
func sn50TestLabel(k SN50Key, up bool) SN50Label {
	r, state := -.1, "BEAR"
	if up {
		r, state = .1, "BULL"
	}
	return SN50Label{Key: k, EvidenceSHA: sn50TH("label." + k.SampleID), Status: SN50Complete, AvailableAt: k.TargetAt + 1,
		Price: sn50TF(100), Return: sn50TF(r), State: sn50TS(state)}
}
func sn50TestPrediction(k SN50Key, source, model, features, ev string, up bool, price float64) *SN50Prediction {
	r, state := -.1, "BEAR"
	if up {
		r, state = .1, "BULL"
	}
	return &SN50Prediction{Key: k, SourceID: source, ModelVersion: model, FeatureVersion: features, EvidenceSHA: ev,
		FeatureEventAt: k.DecisionAt - 10, FeatureObservedAt: k.DecisionAt - 5, FeatureAvailableAt: k.DecisionAt, IssuedAt: k.DecisionAt,
		Price: sn50TF(price), Return: sn50TF(r), State: sn50TS(state)}
}

type sn50TestReceipts struct {
	sha      string
	labels   []SN50Label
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
			out.arms = append(out.arms, SN50ArmReceipt{Key: k, PlanSHA: h, ArmID: p.MaskArmIDs[mask], ArmSpecSHA: d, EvidenceSHA: ev, Status: SN50Complete, Mask: mask, Prediction: pred})
			out.economic = append(out.economic, SN50EconomicReceipt{Key: k, PlanSHA: h, ArmID: p.MaskArmIDs[mask], ArmSpecSHA: d, CostModelSHA: p.Manifest.Spec.CostModelSHA256,
				EvidenceSHA: sn50TH(fmt.Sprintf("economic.%s.%d", k.SampleID, mask)), Status: SN50Complete, Mask: mask, AvailableAt: k.TargetAt + 1, NetReturn: sn50TF(net)})
		}
		for _, s := range p.ExternalSources {
			ev := sn50TH("external." + s.SourceID + "." + k.SampleID)
			out.external = append(out.external, SN50ExternalReceipt{Key: k, PlanSHA: h, SourceID: s.SourceID, EvidenceSHA: ev, Status: SN50Complete,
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
func TestSN50EightMaskDirectionControlAndEconomicSeparation(t *testing.T) {
	p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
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
	p := sn50TestPlan(t, SN50PriceMAPE, nil, 0)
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
			x.arms[7].Status = SN50Failed
			x.arms[7].Reason = "fixture_failure"
			x.arms[7].Prediction = nil
		}},
		{"wrong version", func(x *sn50TestReceipts) { x.arms[7].Prediction.ModelVersion = "wrong" }},
		{"negative sentinel", func(x *sn50TestReceipts) { x.arms[7].Prediction.Return = sn50TF(-999) }},
		{"nonfinite", func(x *sn50TestReceipts) { x.arms[7].Prediction.Return = sn50TF(math.NaN()) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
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
			p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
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
		func(p *SN50CohortPlan) { p.Metric.Direction = SN50Lower },
		func(p *SN50CohortPlan) { p.Permutation[0].DonorID = p.Permutation[0].SampleID },
		func(p *SN50CohortPlan) { p.Manifest.Spec.Split = "SEALED_OOS" },
		func(p *SN50CohortPlan) { p.PreregisteredAt = p.Keys[0].DecisionAt + 1 },
	} {
		p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
		mut(&p)
		if _, e := SN50CohortSHA(p); e == nil {
			t.Fatal("invalid frozen plan accepted")
		}
	}
}
func TestSN50ExternalIndependentCoverageAndMetricRanking(t *testing.T) {
	p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 20)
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
	p = sn50TestPlan(t, SN50PriceMAPE, nil, 19)
	s = sn50Compare(t, p, sn50TestInputs(t, p)).Strata[0].External
	if s.Status != SN50Unavailable || len(s.Ranking) != 0 {
		t.Fatal("insufficient distinct sources ranked")
	}
	p = sn50TestPlan(t, SN50PriceMAPE, nil, 20)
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
	p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
	for _, i := range []int{1, 3} {
		p.Keys[i].DirectionStratum = "BEAR"
		p.Keys[i].StateStratum = "STRESSED"
	}
	x := sn50TestInputs(t, p)
	r := sn50Compare(t, p, x)
	if len(r.Strata) != 2 || r.Strata[0].Stratum.Asset != "BTCUSDT" || r.Strata[0].Stratum.MarketState != "STRESSED" ||
		r.Strata[1].Stratum.Asset != "BTCUSDT" || r.Strata[1].Stratum.Direction != "BULL" || r.Strata[0].Expected != 2 || r.Strata[1].Matched != 2 {
		t.Fatalf("strata lost %+v", r)
	}
	before := append([]SN50Key(nil), p.Keys...)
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
	p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
	x := sn50TestInputs(t, p)
	r := x.arms[15].Prediction // sample.1 mask 7; its own decision is later
	r.FeatureAvailableAt = p.Manifest.Request.DataCutoff + 1
	got := sn50Compare(t, p, x)
	if got.Status != SN50Hold || got.Matched != 3 || got.Strata[0].Masks[7].Cells[1].Reason != "FROZEN_FEATURE_CUTOFF" {
		t.Fatalf("later revision admitted under earlier frozen manifest: %+v", got)
	}
}

func TestSN50InsufficientBootstrapIsExplicit(t *testing.T) {
	p := sn50TestPlan(t, SN50PriceMAPE, nil, 0)
	p.BlockLength = 5
	x := sn50TestInputs(t, p)
	a := sn50Compare(t, p, x).Strata[0].Masks[1]
	if !a.MeanKnown || a.UncertaintyKnown || a.UncertaintyReason == "" {
		t.Fatalf("uncertainty manufactured %+v", a)
	}
}

func TestSN50ManifestContractAssetBinding(t *testing.T) {
	p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
	for i := range p.Keys {
		p.Keys[i].Asset = "ETHUSDT"
	}
	if _, err := SN50CohortSHA(p); err == nil {
		t.Fatal("relabelled cohort exceeded manifest contract")
	}
}
func TestSN50FutureLabelAppendInvariance(t *testing.T) {
	p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
	// Mature all forecasts at this review but keep one label unavailable.
	p.ReviewAt = p.Keys[len(p.Keys)-1].TargetAt + 1
	x := sn50TestInputs(t, p)
	future := x.labels[0]
	x.labels = x.labels[1:]
	before := sn50Compare(t, p, x)
	if before.Status != SN50Hold || before.Matched != 3 || before.Strata[0].Masks[0].Cells[0].LabelEvidenceSHA != "" {
		t.Fatalf("missing label leaked evidence %+v", before)
	}
	// A late, conflicting and even malformed row is not visible at this
	// review. It may duplicate a valid arm receipt digest without changing
	// the historical evidence set or exposing its hash to score cells.
	future.AvailableAt = p.ReviewAt + 1
	future.EvidenceSHA = x.arms[0].EvidenceSHA
	future.Return = sn50TestNum(math.NaN())
	future.Key.WindowID = "wrong-future-window"
	x.labels = append(x.labels, future, future, future)
	after := sn50Compare(t, p, x)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("future label altered as-of result before=%+v after=%+v", before, after)
	}
	p2 := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
	p2.ReviewAt = p2.Keys[len(p2.Keys)-1].DecisionAt
	y := sn50TestInputs(t, p2)
	r := sn50Compare(t, p2, y)
	for _, c := range r.Strata[0].Masks[0].Cells {
		if c.Status != SN50Pending || c.LabelEvidenceSHA != "" || c.Known {
			t.Fatalf("immature label exposed %+v", c)
		}
	}
}

func TestSN50PairAuditWireAndBoundedRows(t *testing.T) {
	p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
	r := sn50Compare(t, p, sn50TestInputs(t, p))
	raw, h, e := SN50PairAuditJSON(r)
	if e != nil || !SN50Digest(h) || sn50TH(string(raw)) != h {
		t.Fatalf("invalid wire receipt %s %v", h, e)
	}
	var a SN50PairAudit
	if e = json.Unmarshal(raw, &a); e != nil || a.Expected != 4 || a.Matched != 4 || len(a.Strata) != 1 || len(a.Strata[0].Rows) != 4 ||
		a.Strata[0].Rows[0].Primary[1].Delta != 1 || a.Strata[0].Rows[0].Control[1].Delta != -1 {
		t.Fatalf("wire lost paired semantics %+v %v", a, e)
	}
	r.Strata[0].Masks[1].Pairs[0].Candidate++
	if _, _, e = SN50PairAuditJSON(r); e == nil {
		t.Fatal("inconsistent pair/cell exported")
	}
}

func TestSN50PairWireGoldenCrossPackageDigest(t *testing.T) {
	// The independent KTB package constructs this same wire without importing
	// historical or strategy; exact bytes must agree across the architecture boundary.
	r := SN50Comparison{Status: SN50FixtureOnly, PlanSHA: strings.Repeat("a", 64), LogicalExperimentKey: strings.Repeat("b", 64), MetricKind: SN50DirectionAccuracy, MetricDirection: SN50Higher, Expected: 2, Matched: 2}
	s := SN50StratumResult{Stratum: SN50Stratum{"BTCUSDT", "window", "BULL", "CALM", 3600}, Expected: 2, Matched: 2, ControlMatched: 2, Status: SN50FixtureOnly, ControlStatus: SN50FixtureOnly}
	for mask := 0; mask < 8; mask++ {
		pd, cd := 0., 0.
		pv, cv := 0., 1.
		if mask > 0 {
			pd, cd = 1, -1
			pv, cv = 1, 0
		}
		x := SN50MaskResult{Mask: mask, Expected: 2, Scored: 2, Matched: 2, MeanKnown: true, MeanDelta: pd}
		y := SN50MaskResult{Mask: mask, Expected: 2, Scored: 2, Matched: 2, MeanKnown: true, MeanDelta: cd}
		for i := 0; i < 2; i++ {
			path := "d"
			if i == 1 {
				path = "e"
			}
			k := SN50Key{SampleID: fmt.Sprintf("sample.%d", i), Asset: "BTCUSDT", WindowID: "window", DirectionStratum: "BULL", StateStratum: "CALM", DataSHA: strings.Repeat("c", 64), PathSHA: strings.Repeat(path, 64), DecisionAt: 1000 + int64(i)*3600, TargetAt: 4600 + int64(i)*3600, HorizonSeconds: 3600}
			x.Cells = append(x.Cells, SN50Cell{Key: k, Status: SN50Complete, Known: true, Score: pv})
			y.Cells = append(y.Cells, SN50Cell{Key: k, Status: SN50Complete, Known: true, Score: cv})
			x.Pairs = append(x.Pairs, SN50Pair{k, 0, pv, SN50Difference{Delta: pd}})
			y.Pairs = append(y.Pairs, SN50Pair{k, 1, cv, SN50Difference{Delta: cd}})
		}
		s.Masks[mask] = x
		s.ControlMasks[mask] = y
	}
	r.Strata = []SN50StratumResult{s}
	raw, sha, e := SN50PairAuditJSON(r)
	if e != nil || sha != "b0b32071346793a9eaa276cf85419fc66987be3433c966f58025324a431541d4" {
		t.Fatalf("cross-package wire digest mismatch %s %v raw=%s", sha, e, raw)
	}
}

func TestSN50UnavailableEconomicAppendInvariance(t *testing.T) {
	p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
	x := sn50TestInputs(t, p)
	// Remove one legitimately expected economic cell; its future replacement
	// may be malformed or share a valid forecast digest, but is not as-of data.
	late := x.economic[0]
	x.economic = x.economic[1:]
	before := sn50Compare(t, p, x)
	if before.Status != SN50FixtureOnly || before.Strata[0].EconomicStatus != SN50Unavailable || before.Strata[0].Economic[0].Cells[0].EvidenceSHA != "" {
		t.Fatalf("absent economic receipt mishandled %+v", before)
	}
	late.AvailableAt = p.ReviewAt + 1
	late.EvidenceSHA = x.arms[0].EvidenceSHA
	late.CostModelSHA = "invalid-later-cost"
	late.NetReturn = sn50TF(math.NaN())
	unavailable := late
	unavailable.AvailableAt = 0
	unavailable.Key.WindowID = "invalid-unavailable-window"
	x.economic = append(x.economic, late, unavailable, late)
	after := sn50Compare(t, p, x)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("unavailable economic evidence contaminated as-of prediction/ledger")
	}
	// Visible collision is confined to the economic panel, never a
	// synthetic authorization of a forecast evidence digest as net return.
	colliding := sn50TestInputs(t, p).economic[0]
	colliding.EvidenceSHA = x.arms[0].EvidenceSHA
	x.economic = append(x.economic, colliding)
	after = sn50Compare(t, p, x)
	if after.Status != SN50FixtureOnly || !reflect.DeepEqual(after.Strata[0].Masks, before.Strata[0].Masks) ||
		after.Strata[0].EconomicStatus != SN50Unavailable || after.Strata[0].Economic[0].Cells[0].Reason != "ECONOMIC_EVIDENCE_IDENTITY" ||
		after.Strata[0].Economic[0].Cells[0].Known {
		t.Fatalf("visible economic collision poisoned forecast %+v", after)
	}
	p2 := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
	p2.ReviewAt = p2.Keys[len(p2.Keys)-1].DecisionAt
	y := sn50TestInputs(t, p2)
	early := sn50Compare(t, p2, y)
	for _, c := range early.Strata[0].Economic[0].Cells {
		if c.Status != SN50Pending || c.EvidenceSHA != "" || c.Known {
			t.Fatalf("immature economic receipt exposed %+v", c)
		}
	}
}
func TestSN50MalformedForecastPrecedesUnavailableLabel(t *testing.T) {
	p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
	p.ReviewAt = p.Keys[len(p.Keys)-1].DecisionAt
	x := sn50TestInputs(t, p)
	x.arms[0].Prediction.Return = sn50TF(math.NaN())
	x.arms[1].Prediction.FeatureObservedAt = x.arms[1].Prediction.FeatureEventAt - 1
	r := sn50Compare(t, p, x)
	for _, m := range []int{0, 1} {
		c := r.Strata[0].Masks[m].Cells[0]
		if c.Status != SN50Invalid || c.Known || c.LabelEvidenceSHA != "" {
			t.Fatalf("invalid forecast hidden as pending or label leakage %+v", c)
		}
	}
}

func TestSN50EconomicTransportBoundIsSeparate(t *testing.T) {
	p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
	x := sn50TestInputs(t, p)
	before := sn50Compare(t, p, x)
	x.economic = make([]SN50EconomicReceipt, SN50MaxEconomicRows+1)
	after := sn50Compare(t, p, x)
	if after.Status != before.Status || !reflect.DeepEqual(after.Strata[0].Masks, before.Strata[0].Masks) ||
		after.Strata[0].EconomicStatus != SN50Unavailable || after.EconomicEnvelopeReasons["ECONOMIC_TRANSPORT_BOUND"] != SN50MaxEconomicRows+1 {
		t.Fatal("economic transport failure contaminated predictive ledger")
	}
}

func TestSN50EconomicEvidenceDedupOrderInvariant(t *testing.T) {
	p := sn50TestPlan(t, SN50DirectionAccuracy, nil, 0)
	x := sn50TestInputs(t, p)
	baseline := sn50Compare(t, p, x)
	a, b := x.economic[0], x.economic[1]
	secondA := a
	secondA.EvidenceSHA = b.EvidenceSHA
	firstOrder := x
	firstOrder.economic = append([]SN50EconomicReceipt{a, secondA, b}, x.economic[2:]...)
	secondOrder := x
	secondOrder.economic = append([]SN50EconomicReceipt{secondA, a, b}, x.economic[2:]...)
	r1 := sn50Compare(t, p, firstOrder)
	r2 := sn50Compare(t, p, secondOrder)
	if !reflect.DeepEqual(r1, r2) {
		t.Fatalf("identical visible economic receipts depend on arrival order: B first=%+v reversed=%+v", r1.Strata[0].Economic[1].Cells[0], r2.Strata[0].Economic[1].Cells[0])
	}
	s := r1.Strata[0]
	if r1.Status != SN50FixtureOnly || !reflect.DeepEqual(s.Masks, baseline.Strata[0].Masks) ||
		s.EconomicStatus != SN50Unavailable || s.EconomicMatched != 3 ||
		s.Economic[0].Cells[0].Known || s.Economic[0].Cells[0].Reason != "DUPLICATE_ECONOMIC_RECEIPT" ||
		s.Economic[1].Cells[0].Known || s.Economic[1].Cells[0].Reason != "DUPLICATE_ECONOMIC_EVIDENCE" {
		t.Fatal("implicated economic identities were not deterministically quarantined")
	}
}
