package strategy

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func kRASP03TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func kRASP03Fixture() (KRASP03Plan, []KRASP03Observation, KRASP03ScoreReceipt) {
	p := KRASP03Plan{Scope: "SYNTHETIC_DEVELOPMENT", Market: "PERPETUAL", Instrument: "BTC-PERP", Venue: "SIM", DatasetSHA: kRASP03TestSHA("data"), SplitSHA: kRASP03TestSHA("dev"), ModelSHA: kRASP03TestSHA("model"), FitSHA: kRASP03TestSHA("fit"), NormalizationSHA: kRASP03TestSHA("norm"), FitDatasetSHA: kRASP03TestSHA("train-data"), FitSplitSHA: kRASP03TestSHA("train"), FitScope: "TRAIN_ONLY", Target: "NEXT_UP", Semantics: "PROBABILITY", ScoreUnit: "PROBABILITY_0_1", TimeUnit: "UTC_UNIX_MS", FrozenAt: 50, TrainStart: 10, TrainEnd: 40, FitAvailableAt: 45, ObservationAt: 100, InputCutoff: 99, DecisionAt: 110, HorizonMillis: 60, MaxScoreAgeMillis: 10, Factors: []KRASP03FactorSpec{{"f", "SCHEMA", "v1", "RETURN", true}, {"g", "SCHEMA", "v1", "RANK", false}}}
	rows := []KRASP03Observation{}
	for _, f := range p.Factors {
		rows = append(rows, KRASP03Observation{ID: f.ID, Schema: f.Schema, Version: f.Version, Unit: f.Unit, Instrument: p.Instrument, Venue: p.Venue, DatasetSHA: p.DatasetSHA, SplitSHA: p.SplitSHA, Target: p.Target, TimeUnit: p.TimeUnit, At: p.ObservationAt, InputCutoff: p.InputCutoff, AvailableAt: 103, HorizonMillis: p.HorizonMillis, Known: true, Value: .5})
	}
	s := KRASP03ScoreReceipt{PlanSHA: KRASP03PlanDigest(p), VectorSHA: KRASP03VectorDigest(p, rows), ModelSHA: p.ModelSHA, FitSHA: p.FitSHA, NormalizationSHA: p.NormalizationSHA, Instrument: p.Instrument, Venue: p.Venue, Target: p.Target, Semantics: p.Semantics, Unit: p.ScoreUnit, TimeUnit: p.TimeUnit, HorizonMillis: p.HorizonMillis, ScoredAt: 104, AvailableAt: 105, Known: true, Value: .7}
	s.ReceiptSHA = KRASP03ScoreDigest(s)
	return p, rows, s
}
func TestKRASP03OrderedReceipt(t *testing.T) {
	p, r, s := kRASP03Fixture()
	before := append([]KRASP03Observation(nil), r...)
	q, e := KRASP03Audit(p, r, &s)
	if e != nil || !q.ScoreKnown || q.Score != .7 || q.ActualVerified || q.TradingPermitted || q.Known != 2 || !reflect.DeepEqual(r, before) {
		t.Fatal(q, e)
	}
	r[0], r[1] = r[1], r[0]
	if q, e = KRASP03Audit(p, r, &s); e == nil || q.ScoreKnown {
		t.Fatal(q, e)
	}
}
func TestKRASP03MaskAndMissing(t *testing.T) {
	p, r, s := kRASP03Fixture()
	r[1].Known = false
	r[1].Value = 0
	r[1].AvailableAt = 0
	s.VectorSHA = KRASP03VectorDigest(p, r)
	s.ReceiptSHA = KRASP03ScoreDigest(s)
	q, e := KRASP03Audit(p, r, &s)
	if e != nil || !q.ScoreKnown || q.Unknown != 1 || q.Mask[1] {
		t.Fatal(q, e)
	}
	r[0].Known = false
	r[0].Value = 0
	r[0].AvailableAt = 0
	s.VectorSHA = KRASP03VectorDigest(p, r)
	s.ReceiptSHA = KRASP03ScoreDigest(s)
	if q, e = KRASP03Audit(p, r, nil); e != nil || q.ScoreKnown || q.RequiredMissing != 1 || q.Status != "UNKNOWN" {
		t.Fatal(q, e)
	}
	if q, e = KRASP03Audit(p, r, &s); e == nil || q.ScoreKnown {
		t.Fatal(q, e)
	}
	if q, e = KRASP03Audit(p, nil, nil); e != nil || q.RequiredMissing != 1 || q.Unknown != 2 {
		t.Fatal(q, e)
	}
}
func TestKRASP03InvalidEvidence(t *testing.T) {
	for _, mut := range []func(*KRASP03Plan, []KRASP03Observation, *KRASP03ScoreReceipt){
		func(p *KRASP03Plan, r []KRASP03Observation, s *KRASP03ScoreReceipt) { r[0].AvailableAt = 111 },
		func(p *KRASP03Plan, r []KRASP03Observation, s *KRASP03ScoreReceipt) { r[0].HorizonMillis++ },
		func(p *KRASP03Plan, r []KRASP03Observation, s *KRASP03ScoreReceipt) { r[0].Unit = "PRICE" },
		func(p *KRASP03Plan, r []KRASP03Observation, s *KRASP03ScoreReceipt) { r[0].Value = math.NaN() },
		func(p *KRASP03Plan, r []KRASP03Observation, s *KRASP03ScoreReceipt) { r[0].Instrument = "ETH-PERP" },
		func(p *KRASP03Plan, r []KRASP03Observation, s *KRASP03ScoreReceipt) {
			s.ScoredAt = 102
			s.ReceiptSHA = KRASP03ScoreDigest(*s)
		},
		func(p *KRASP03Plan, r []KRASP03Observation, s *KRASP03ScoreReceipt) {
			s.Value = 1.01
			s.ReceiptSHA = KRASP03ScoreDigest(*s)
		},
		func(p *KRASP03Plan, r []KRASP03Observation, s *KRASP03ScoreReceipt) {
			s.Semantics = "RANK"
			s.Unit = "PERCENTILE_0_1"
			s.ReceiptSHA = KRASP03ScoreDigest(*s)
		},
		func(p *KRASP03Plan, r []KRASP03Observation, s *KRASP03ScoreReceipt) { p.MaxScoreAgeMillis = 5 },
		func(p *KRASP03Plan, r []KRASP03Observation, s *KRASP03ScoreReceipt) { p.FitScope = "HELDOUT" },
		func(p *KRASP03Plan, r []KRASP03Observation, s *KRASP03ScoreReceipt) { p.FitSplitSHA = p.SplitSHA },
	} {
		p, r, s := kRASP03Fixture()
		mut(&p, r, &s)
		if q, e := KRASP03Audit(p, r, &s); e == nil || q.ScoreKnown {
			t.Fatal(q, e)
		}
	}
}
func TestKRASP03SemanticBounds(t *testing.T) {
	for _, tc := range []struct {
		s, u  string
		v     float64
		valid bool
	}{{"RANK", "PERCENTILE_0_1", 1, true}, {"PROBABILITY", "PROBABILITY_0_1", 0, true}, {"STANDARDIZED", "Z_SCORE", -100, true}, {"RETURN_FORECAST", "DECIMAL_SIMPLE_RETURN", -.2, true}, {"RETURN_FORECAST", "DECIMAL_SIMPLE_RETURN", -1.1, false}, {"RANK", "PERCENTILE_0_1", -.1, false}, {"RANK", "DECIMAL_SIMPLE_RETURN", .5, false}, {"STANDARDIZED", "Z_SCORE", math.Inf(1), false}} {
		p, r, s := kRASP03Fixture()
		p.Semantics = tc.s
		p.ScoreUnit = tc.u
		s.Semantics = tc.s
		s.Unit = tc.u
		s.Value = tc.v
		s.PlanSHA = KRASP03PlanDigest(p)
		s.VectorSHA = KRASP03VectorDigest(p, r)
		s.ReceiptSHA = KRASP03ScoreDigest(s)
		q, e := KRASP03Audit(p, r, &s)
		if (e == nil && q.ScoreKnown) != tc.valid {
			t.Fatal(tc, q, e)
		}
	}
}
