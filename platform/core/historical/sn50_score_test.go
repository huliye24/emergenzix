package historical

import (
	"math"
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
