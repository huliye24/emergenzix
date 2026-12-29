package historical

import (
	"fmt"
	"math"
	"reflect"
	"testing"
	"time"
)

func jlm03Fixture() (JLM03Plan, []JLM03Observation) {
	end := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	start := end.Add(-10 * time.Second)
	identity := JLM01Identity{Symbol: "BTCUSDT", Timeframe: "synthetic", BarCloseAt: end, DataID: "data", FeatureSetID: "features", FeatureVersion: "v1"}
	metrics := []JLM03MetricSpec{
		{Metric: JLM03PriorVelocity, Unit: "log/s", SourceID: "price-stream", SourceVersion: "v1", DefinitionID: "speed", IndependenceGroup: "price", Comparison: "GE", Trigger: 1},
		{Metric: JLM03Velocity, Unit: "log/s", SourceID: "price-stream", SourceVersion: "v1", DefinitionID: "speed", IndependenceGroup: "price", Required: true, Comparison: "GE", Trigger: 1},
		{Metric: JLM03Acceleration, Unit: "log/s2", SourceID: "price-stream", SourceVersion: "v1", DefinitionID: "accel", IndependenceGroup: "price", Required: true, Comparison: "GE", Trigger: 2},
		{Metric: JLM03Volume, Unit: "ratio_change", SourceID: "flow-stream", SourceVersion: "v1", DefinitionID: "volume", IndependenceGroup: "flow", Comparison: "GE", Trigger: 2},
		{Metric: JLM03Sell, Unit: "ratio_change", SourceID: "flow-stream", SourceVersion: "v1", DefinitionID: "sell", IndependenceGroup: "flow", Required: true, Comparison: "GE", Trigger: 2},
		{Metric: JLM03Spread, Unit: "ratio_change", SourceID: "book-stream", SourceVersion: "v1", DefinitionID: "spread", IndependenceGroup: "liquidity", Required: true, Comparison: "GE", Trigger: 2},
		{Metric: JLM03Depth, Unit: "ratio_change", SourceID: "book-stream", SourceVersion: "v1", DefinitionID: "depth", IndependenceGroup: "liquidity", Required: true, Comparison: "GE", Trigger: 2},
		{Metric: JLM03OI, Unit: "ratio_change", SourceID: "deriv-stream", SourceVersion: "v1", DefinitionID: "oi", IndependenceGroup: "derivatives", Comparison: "LE", Trigger: -2},
		{Metric: JLM03Liquidation, Unit: "quantity", SourceID: "deriv-stream", SourceVersion: "v1", DefinitionID: "liquidation", IndependenceGroup: "derivatives", Comparison: "GE", Trigger: 2},
	}
	p := JLM03Plan{Schema: JLM03Schema, ID: "registered", Identity: identity, FrozenAt: start.Add(-time.Second), WindowStart: start, WindowEnd: end, DecisionAt: end.Add(2 * time.Second), MaxAge: 10 * time.Second, ExhaustionVelocityMax: 0, ExhaustionAccelerationMax: -1, Metrics: metrics}
	rows := make([]JLM03Observation, 0, len(metrics))
	for i, s := range metrics {
		at := end
		if s.Metric == JLM03PriorVelocity {
			at = end.Add(-3 * time.Second)
		}
		value := 0.0
		rows = append(rows, JLM03Observation{PlanID: p.ID, Identity: identity, WindowStart: start, WindowEnd: end, Metric: s.Metric, Unit: s.Unit, SourceID: s.SourceID, SourceVersion: s.SourceVersion, DefinitionID: s.DefinitionID, IndependenceGroup: s.IndependenceGroup, EvidenceSHA256: fmt.Sprintf("%064x", i+1), EventAt: at, ObservedAt: at, AvailableAt: at.Add(time.Second), Status: "KNOWN", Value: &value})
	}
	return p, rows
}
func jlm03Set(rows []JLM03Observation, metric string, v float64) {
	for i := range rows {
		if rows[i].Metric == metric {
			rows[i].Value = &v
			return
		}
	}
}
func jlm03Omit(rows []JLM03Observation, metrics ...string) []JLM03Observation {
	out := []JLM03Observation{}
	for _, r := range rows {
		omit := false
		for _, m := range metrics {
			if r.Metric == m {
				omit = true
			}
		}
		if !omit {
			out = append(out, r)
		}
	}
	return out
}
func jlm03Run(t *testing.T, p JLM03Plan, rows []JLM03Observation) JLM03Report {
	t.Helper()
	sha, err := JLM03PlanSHA(p)
	if err != nil {
		t.Fatal(err)
	}
	r, err := JLM03Audit(p, sha, rows)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func jlm03Evidence(t *testing.T, r JLM03Report, metric string) JLM03Evidence {
	t.Helper()
	for _, e := range r.Evidence {
		if e.Spec.Metric == metric {
			return e
		}
	}
	t.Fatal("missing evidence slot")
	return JLM03Evidence{}
}

func TestJLM03Stages(t *testing.T) {
	for _, c := range []struct {
		name, stage string
		values      map[string]float64
	}{
		{"slow", "ORDERED_DOWNSIDE", map[string]float64{JLM03Velocity: 1.5, JLM03Acceleration: .1}},
		{"fast normal liquidity", "ACCELERATED_SELLING", map[string]float64{JLM03Velocity: 8, JLM03Acceleration: 3, JLM03Sell: 3}},
		{"fast without sell confirmation", "ACCELERATED_DOWNSIDE", map[string]float64{JLM03Velocity: 8, JLM03Acceleration: 3}},
		{"depth-spread joint", "LIQUIDITY_PRESSURE", map[string]float64{JLM03Spread: 3, JLM03Depth: 4}},
		{"cascade all axes", "CASCADE_PRESSURE", map[string]float64{JLM03Velocity: 8, JLM03Acceleration: 3, JLM03Sell: 3, JLM03Spread: 3, JLM03Depth: 3}},
		{"large isolated downside", "ORDERED_DOWNSIDE", map[string]float64{JLM03Velocity: math.MaxFloat64}},
		{"isolated volume", "DOWNSIDE_NOT_CONFIRMED", map[string]float64{JLM03Volume: 100}},
		{"single spread", "DOWNSIDE_NOT_CONFIRMED", map[string]float64{JLM03Spread: 100}},
		{"derivatives alone", "DOWNSIDE_NOT_CONFIRMED", map[string]float64{JLM03OI: -20, JLM03Liquidation: 100}},
		{"exhaustion observe", "EXHAUSTION_OBSERVE", map[string]float64{JLM03PriorVelocity: 8, JLM03Velocity: -1, JLM03Acceleration: -2}},
		{"rebound without prior", "DOWNSIDE_NOT_CONFIRMED", map[string]float64{JLM03Velocity: -1, JLM03Acceleration: -2}},
		{"exhaustion blocked by sell flow", "DOWNSIDE_NOT_CONFIRMED", map[string]float64{JLM03PriorVelocity: 8, JLM03Velocity: -1, JLM03Acceleration: -2, JLM03Sell: 3}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, rows := jlm03Fixture()
			for m, v := range c.values {
				jlm03Set(rows, m, v)
			}
			r := jlm03Run(t, p, rows)
			if r.Stage != c.stage || r.Status != "DESCRIPTIVE" || r.Coverage.Observed != 9 || r.RequiredCoverage.Observed != 5 {
				t.Fatalf("unexpected stage: %+v", r)
			}
		})
	}
}

func TestJLM03CoverageAndZero(t *testing.T) {
	p, rows := jlm03Fixture()
	for _, metric := range []string{JLM03Velocity, JLM03Acceleration, JLM03Sell, JLM03Spread, JLM03Depth} {
		jlm03Set(rows, metric, 5)
	}
	rows = jlm03Omit(rows, JLM03Liquidation, JLM03OI)
	r := jlm03Run(t, p, rows)
	if r.Stage != "CASCADE_PRESSURE" || r.Coverage.Observed != 7 || r.Coverage.Expected != 9 || r.RequiredCoverage.Observed != 5 {
		t.Fatal("optional absence not reflected")
	}
	e := jlm03Evidence(t, r, JLM03Liquidation)
	if e.Observed != nil || e.Triggered != nil || e.Status != "MISSING" {
		t.Fatal("missing liquidation imputed")
	}
	e = jlm03Evidence(t, r, JLM03Volume)
	if e.Observed == nil || e.Observed.Value == nil || *e.Observed.Value != 0 || e.Triggered == nil || *e.Triggered {
		t.Fatal("real zero lost")
	}
	r = jlm03Run(t, p, jlm03Omit(rows, JLM03Sell))
	if r.Stage != "UNKNOWN" || r.Axes != nil || r.RequiredCoverage.Observed != 4 {
		t.Fatal("required evidence omission used as valid")
	}
	p, rows = jlm03Fixture()
	for i := range p.Metrics {
		if p.Metrics[i].Metric == JLM03Liquidation {
			p.Metrics[i].Required = true
		}
	}
	r = jlm03Run(t, p, jlm03Omit(rows, JLM03Liquidation))
	if r.Stage != "UNKNOWN" || r.RequiredCoverage.Expected != 6 {
		t.Fatal("registered extra requirement bypassed")
	}
	p, rows = jlm03Fixture()
	p.MaxAge = 2 * time.Second
	r = jlm03Run(t, p, rows)
	if r.Coverage.Observed != 8 || jlm03Evidence(t, r, JLM03PriorVelocity).Status != "STALE" || jlm03Evidence(t, r, JLM03PriorVelocity).Triggered != nil {
		t.Fatal("stale optional evidence treated as known")
	}
}

func TestJLM03VisibleValidationAndPlan(t *testing.T) {
	for _, c := range []struct {
		name string
		edit func(*JLM03Plan, *[]JLM03Observation)
	}{
		{"bad source", func(p *JLM03Plan, r *[]JLM03Observation) { (*r)[1].SourceID = "another" }},
		{"bad unit", func(p *JLM03Plan, r *[]JLM03Observation) { (*r)[1].Unit = "wrong" }},
		{"bad hash", func(p *JLM03Plan, r *[]JLM03Observation) { (*r)[1].EvidenceSHA256 = "bad" }},
		{"nonfinite", func(p *JLM03Plan, r *[]JLM03Observation) { v := math.NaN(); (*r)[1].Value = &v }},
		{"infinite", func(p *JLM03Plan, r *[]JLM03Observation) { v := math.Inf(1); (*r)[1].Value = &v }},
		{"unknown filled", func(p *JLM03Plan, r *[]JLM03Observation) { (*r)[1].Status = "UNKNOWN" }},
		{"future visibly impossible", func(p *JLM03Plan, r *[]JLM03Observation) { (*r)[1].EventAt = p.DecisionAt.Add(time.Second) }},
		{"clock regression", func(p *JLM03Plan, r *[]JLM03Observation) { (*r)[0], (*r)[1] = (*r)[1], (*r)[0] }},
		{"duplicate", func(p *JLM03Plan, r *[]JLM03Observation) { *r = append(*r, (*r)[len(*r)-1]) }},
		{"axis alias", func(p *JLM03Plan, r *[]JLM03Observation) { (*r)[4].EvidenceSHA256 = (*r)[1].EvidenceSHA256 }},
		{"negative liquidation", func(p *JLM03Plan, r *[]JLM03Observation) { jlm03Set(*r, JLM03Liquidation, -1) }},
		{"prior same event", func(p *JLM03Plan, r *[]JLM03Observation) {
			(*r)[0].EventAt = (*r)[1].EventAt
			(*r)[0].ObservedAt = (*r)[1].ObservedAt
			(*r)[0].AvailableAt = (*r)[1].AvailableAt
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, r := jlm03Fixture()
			c.edit(&p, &r)
			sha, err := JLM03PlanSHA(p)
			if err != nil {
				t.Fatal(err)
			}
			out, err := JLM03Audit(p, sha, r)
			if err == nil || out.Stage != "UNKNOWN" || out.Axes != nil {
				t.Fatal("invalid visible evidence accepted")
			}
		})
	}
	p, rows := jlm03Fixture()
	sha, err := JLM03PlanSHA(p)
	if err != nil {
		t.Fatal(err)
	}
	p.Metrics[1].Trigger = 2
	if r, err := JLM03Audit(p, sha, rows); err == nil || r.Stage != "UNKNOWN" {
		t.Fatal("post-hoc threshold accepted")
	}
	p, _ = jlm03Fixture()
	p.Metrics[4].IndependenceGroup = p.Metrics[1].IndependenceGroup
	if _, err := JLM03PlanSHA(p); err == nil {
		t.Fatal("cross-axis source group alias accepted")
	}
	p, _ = jlm03Fixture()
	p.Metrics[4].SourceID = p.Metrics[1].SourceID
	if _, err := JLM03PlanSHA(p); err == nil {
		t.Fatal("cross-axis source alias accepted")
	}
	p, _ = jlm03Fixture()
	p.Metrics[1].Required = false
	if _, err := JLM03PlanSHA(p); err == nil {
		t.Fatal("necessary price dimension declared optional")
	}
}

func TestJLM03PITAndDeterminism(t *testing.T) {
	p, rows := jlm03Fixture()
	baseline := jlm03Run(t, p, rows)
	late := rows[1]
	late.AvailableAt = p.DecisionAt.Add(time.Nanosecond)
	late.Metric = "malformed future proxy"
	late.Value = nil
	r := jlm03Run(t, p, append([]JLM03Observation{late}, rows...))
	if !reflect.DeepEqual(baseline, r) {
		t.Fatal("future content changed as-of report")
	}
	late = rows[4]
	late.AvailableAt = p.DecisionAt.Add(time.Nanosecond)
	without := jlm03Omit(rows, JLM03Sell)
	want := jlm03Run(t, p, without)
	r = jlm03Run(t, p, append(without, late))
	if !reflect.DeepEqual(want, r) || r.Stage != "UNKNOWN" {
		t.Fatal("late required row not equivalent to omission")
	}
	// Roster ordering is not evidence ordering. Independent plan ordering,
	// equal-time receipt permutation and repeated calls are invariant.
	p.Metrics[0], p.Metrics[8] = p.Metrics[8], p.Metrics[0]
	rows[1], rows[8] = rows[8], rows[1]
	r = jlm03Run(t, p, rows)
	if !reflect.DeepEqual(baseline, r) {
		t.Fatal("determinism or input mutation")
	}
}

func TestJLM03MatureWindowAndComparableWeakening(t *testing.T) {
	p, rows := jlm03Fixture()
	// Earlier source event is allowed, but the complete current-window
	// observation is not available/observed before that window completes.
	rows[1].EventAt = p.WindowEnd.Add(-time.Second)
	r := jlm03Run(t, p, rows)
	if r.Status != "DESCRIPTIVE" || !jlm03Evidence(t, r, JLM03Velocity).Observed.EventAt.Before(p.WindowEnd) {
		t.Fatal("asynchronous source wrongly excluded")
	}
	rows[1].ObservedAt = p.WindowEnd.Add(-time.Second)
	rows[1].AvailableAt = p.WindowEnd
	sha, err := JLM03PlanSHA(p)
	if err != nil {
		t.Fatal(err)
	}
	r, err = JLM03Audit(p, sha, rows)
	if err == nil || r.Stage != "UNKNOWN" || r.Reason != "UNMATURE_WINDOW_EVIDENCE" {
		t.Fatal("unfinished current summary accepted")
	}

	for _, c := range []struct {
		name       string
		prior, now float64
		want       string
	}{
		{"increased", .2, .8, "DOWNSIDE_NOT_CONFIRMED"},
		{"equal", .2, .2, "DOWNSIDE_NOT_CONFIRMED"},
		{"strict weakening", .8, .2, "EXHAUSTION_OBSERVE"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p, rows := jlm03Fixture()
			// The two trigger thresholds are allowed to differ. They never
			// substitute for measuring actual comparable weakening.
			p.Metrics[0].Trigger = .1
			p.ExhaustionVelocityMax = .9
			jlm03Set(rows, JLM03PriorVelocity, c.prior)
			jlm03Set(rows, JLM03Velocity, c.now)
			jlm03Set(rows, JLM03Acceleration, -2)
			r := jlm03Run(t, p, rows)
			if r.Stage != c.want {
				t.Fatalf("wrong weakening stage: %s", r.Stage)
			}
		})
	}
	p, _ = jlm03Fixture()
	p.Metrics[0].DefinitionID = "different-velocity"
	if _, err := JLM03PlanSHA(p); err == nil {
		t.Fatal("incomparable prior definition accepted")
	}
	p, _ = jlm03Fixture()
	p.Metrics[0].SourceVersion = "v2"
	if _, err := JLM03PlanSHA(p); err == nil {
		t.Fatal("incomparable prior version accepted")
	}
	p, rows = jlm03Fixture()
	rows[0].EvidenceSHA256 = rows[1].EvidenceSHA256
	sha, err = JLM03PlanSHA(p)
	if err != nil {
		t.Fatal(err)
	}
	r, err = JLM03Audit(p, sha, rows)
	if err == nil || r.Stage != "UNKNOWN" {
		t.Fatal("prior/current aliased receipt accepted")
	}
}
