package strategy

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"testing"
)

func kRASP01TestSHA(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func kRASP01Fixture() KRASP01Spec {
	h := kRASP01TestSHA
	return KRASP01Spec{Scope: "SYNTHETIC_DEVELOPMENT", Card: "C028", Family: "trend", Version: "v1", Source: "src", SourceSHA: h("source"), Universe: "u", DatasetSHA: h("data"), SplitSHA: h("dev"), TimeUnit: "UTC_UNIX_MS", FrozenAt: 50, FirstObservationAt: 100, StepMillis: 10, LookbackMillis: 20, ForecastHorizonMillis: 30,
		Instruments: []KRASP01Instrument{{"BTC-PERP", "SIM", "BTC", "USD", "PERPETUAL"}, {"ETH-PERP", "SIM", "ETH", "USD", "PERPETUAL"}},
		Features:    []KRASP01Feature{{"x1", "BTC-PERP", "s", "v1", "PRICE", "ACTUAL_RECEIPT_AS_OF", 10}, {"x2", "BTC-PERP", "s", "v1", "RETURN", "ACTUAL_RECEIPT_AS_OF", 10}, {"x3", "ETH-PERP", "s", "v1", "RETURN", "ACTUAL_RECEIPT_AS_OF", 10}},
		Factors:     []KRASP01Factor{{"f1", "BTC-PERP", "s", "v1", "RETURN", []string{"x1", "x2"}}, {"f2", "ETH-PERP", "s", "v1", "RETURN", []string{"x3"}}},
		Target:      "NEXT_RETURN", ScoreSemantics: "RETURN_FORECAST", ScoreUnit: "DECIMAL_SIMPLE_RETURN", Recipe: "LINEAR", RecipeSHA: h("recipe"), FitSHA: h("fit"), FitScope: "TRAIN_ONLY", TrainDatasetSHA: h("train-data"), TrainSplitSHA: h("train"), NormalizationSHA: h("norm"), TrainStart: 10, TrainEnd: 40, FitAvailableAt: 45,
		Parameters: []KRASP01Parameter{{"a", 1}, {"b", 2}}, DecisionLifecycleSHA: h("decision"), CostSHA: h("cost"), MarginSHA: h("margin"), RiskSHA: h("risk"), EvaluationSHA: h("eval"), Abstain: true}
}
func TestKRASP01CanonicalIdentity(t *testing.T) {
	p := kRASP01Fixture()
	before := kRASP01Fixture()
	a, e := KRASP01Build(p)
	if e != nil || !kRASP01SHA(a.KRASP01Hash()) || !reflect.DeepEqual(p, before) {
		t.Fatal(a, e)
	}
	p.Instruments[0], p.Instruments[1] = p.Instruments[1], p.Instruments[0]
	p.Features[0], p.Features[2] = p.Features[2], p.Features[0]
	p.Parameters[0], p.Parameters[1] = p.Parameters[1], p.Parameters[0]
	b, e := KRASP01Build(p)
	if e != nil || a != b {
		t.Fatal(a, b, e)
	}
	p.Factors[0], p.Factors[1] = p.Factors[1], p.Factors[0]
	b, e = KRASP01Build(p)
	if e != nil || a.KRASP01Hash() == b.KRASP01Hash() {
		t.Fatal(a, b, e)
	}
	p = kRASP01Fixture()
	p.Factors[0].Inputs[0], p.Factors[0].Inputs[1] = p.Factors[0].Inputs[1], p.Factors[0].Inputs[0]
	b, e = KRASP01Build(p)
	if e != nil || a.KRASP01Hash() == b.KRASP01Hash() {
		t.Fatal(a, b, e)
	}
	if a.KRASP01CanonicalJSON() == "" {
		t.Fatal("empty immutable bytes")
	}
}
func TestKRASP01DistinctLayers(t *testing.T) {
	a, e := KRASP01Build(kRASP01Fixture())
	if e != nil {
		t.Fatal(e)
	}
	for _, mut := range []func(*KRASP01Spec){
		func(p *KRASP01Spec) { p.ForecastHorizonMillis = 40 },
		func(p *KRASP01Spec) { p.DecisionLifecycleSHA = kRASP01TestSHA("decision2") },
		func(p *KRASP01Spec) { p.SourceSHA = kRASP01TestSHA("other source") },
		func(p *KRASP01Spec) { p.CostSHA = kRASP01TestSHA("cost2") },
		func(p *KRASP01Spec) { p.FitSHA = kRASP01TestSHA("fit2") },
	} {
		p := kRASP01Fixture()
		mut(&p)
		b, e := KRASP01Build(p)
		if e != nil || a.KRASP01Hash() == b.KRASP01Hash() {
			t.Fatal(a, b, e)
		}
	}
}
func TestKRASP01RejectIncompleteAndUnsupported(t *testing.T) {
	for _, mut := range []func(*KRASP01Spec){
		func(p *KRASP01Spec) { p.DecisionLifecycleSHA = "" },
		func(p *KRASP01Spec) { p.CostSHA = "" },
		func(p *KRASP01Spec) { p.Recipe = "exec('trade')" },
		func(p *KRASP01Spec) { p.Factors[0].Instrument = "OTHER" },
		func(p *KRASP01Spec) { p.Factors[0].Inputs[0] = "x3" },
		func(p *KRASP01Spec) { p.Features[1].ID = p.Features[0].ID },
		func(p *KRASP01Spec) { p.Factors[1].ID = p.Factors[0].ID },
		func(p *KRASP01Spec) { p.Instruments[1].ID = p.Instruments[0].ID },
		func(p *KRASP01Spec) { p.Parameters[0].Value = math.NaN() },
		func(p *KRASP01Spec) { p.Parameters[0].Value = 1e13 },
		func(p *KRASP01Spec) { p.Abstain = false },
		func(p *KRASP01Spec) { p.FitScope = "SEALED" },
		func(p *KRASP01Spec) { p.Source = "run;trade" },
		func(p *KRASP01Spec) { p.TimeUnit = "seconds" },
		func(p *KRASP01Spec) { p.FrozenAt = p.FirstObservationAt },
		func(p *KRASP01Spec) { p.TrainSplitSHA = p.SplitSHA },
		func(p *KRASP01Spec) { p.Factors[0].Inputs = []string{"x1", "x1"} },
	} {
		p := kRASP01Fixture()
		mut(&p)
		if a, e := KRASP01Build(p); e == nil || a.KRASP01Hash() != "" {
			t.Fatal(a, e)
		}
	}
}
