package historical

import (
	"fmt"
	"math"
	"reflect"
	"testing"
	"time"
)

func jlm10TestDigest(n int) string { return fmt.Sprintf("%064x", n) }

type jlm10TestPressure struct{ sell, spread, depth float64 }

func jlm10Fixture(t *testing.T, prices []float64, steps []time.Duration, pressure []jlm10TestPressure, onset, endStatus string, endIndex int, maxGap time.Duration) (JLM10Plan, string, []JLM10Price, []JLM03Observation, []JLM10End) {
	t.Helper()
	n := len(prices)
	start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	w := JLM07WindowPlan{Schema: JLM07Schema, WindowID: "price-window", Symbol: "SYNTH", DataID: "data-v1", Scale: JLM07WallClock, InstantUnit: JLM07UTCInstant, DurationUnit: JLM07Nanoseconds, StartAt: start, MaxAge: time.Hour}
	pts := []time.Time{start}
	for _, d := range steps {
		pts = append(pts, pts[len(pts)-1].Add(d))
	}
	w.EndAt = pts[n-1].Add(time.Nanosecond)
	w.DecisionAt = pts[n-1].Add(2 * time.Second)
	for i, at := range pts {
		w.Expected = append(w.Expected, JLM07ExpectedSample{ID: fmt.Sprintf("p%d", i), EventTime: at})
	}
	wh, e := JLM07PlanSHA(w)
	if e != nil {
		t.Fatal(e)
	}
	p := JLM10Plan{Schema: JLM10Schema, ID: "bear-episode", EvidenceClass: "SYNTHETIC", Timeframe: "irregular", Onset: onset, FrozenAt: start.Add(-time.Second), Window: w, WindowSHA256: wh, MaxGap: maxGap, ComputeJerk: true}
	metric := func(id, unit, axis, def string, required bool) JLM03MetricSpec {
		return JLM03MetricSpec{Metric: id, Unit: unit, SourceID: axis + "-stream", SourceVersion: "v1", DefinitionID: def, IndependenceGroup: axis, Required: required, Comparison: "GE", Trigger: .1}
	}
	specs := []JLM03MetricSpec{
		metric(JLM03PriorVelocity, JLM10VelocityUnit, "price", "velocity", false),
		metric(JLM03Velocity, JLM10VelocityUnit, "price", "velocity", true),
		metric(JLM03Acceleration, JLM10AccelerationUnit, "price", "acceleration", true),
		metric(JLM03Sell, "fraction", "flow", "sell-flow", true),
		metric(JLM03Volume, "fraction", "flow", "volume", false),
		metric(JLM03Spread, "fraction", "liquidity", "spread", true),
		metric(JLM03Depth, "fraction", "liquidity", "depth", true),
		metric(JLM03OI, "fraction", "derivative", "oi", false),
		metric(JLM03Liquidation, "fraction", "derivative", "liquidation", false),
	}
	for i := 2; i < n; i++ {
		q := JLM03Plan{Schema: JLM03Schema, ID: fmt.Sprintf("phase-%d", i), Identity: JLM01Identity{Symbol: w.Symbol, Timeframe: p.Timeframe, BarCloseAt: pts[i], DataID: w.DataID, FeatureSetID: "feature-set", FeatureVersion: "v1"}, FrozenAt: p.FrozenAt, WindowStart: pts[i-1], WindowEnd: pts[i], DecisionAt: pts[i].Add(500 * time.Millisecond), MaxAge: time.Hour, ExhaustionVelocityMax: .05, ExhaustionAccelerationMax: -.05, Metrics: append([]JLM03MetricSpec(nil), specs...)}
		h, e := JLM03PlanSHA(q)
		if e != nil {
			t.Fatal(e)
		}
		p.Phases = append(p.Phases, JLM10PhaseSpec{q, h})
	}
	key, e := JLM10PlanSHA(p)
	if e != nil {
		t.Fatal(e)
	}
	var rows []JLM10Price
	for i, at := range pts {
		v := prices[i]
		c := JLM07Clocks{Unit: JLM07UTCInstant, EventTime: at, ObservedAt: at.Add(100 * time.Millisecond), AvailableAt: at.Add(200 * time.Millisecond), DecisionAt: w.DecisionAt}
		rows = append(rows, JLM10Price{PlanSHA256: key, SourceSHA256: jlm10TestDigest(100 + i), Timing: JLM07Observation{WindowID: w.WindowID, DataID: w.DataID, SampleID: w.Expected[i].ID, Clocks: c}, Status: "KNOWN", Price: &v})
	}
	// Receipts use the exact documented JLM04 stable log-ratio and midpoint
	// normalization; independent expected rates below are checked numerically.
	var profiles []JLM03Observation
	for i, s := range p.Phases {
		k := i + 2
		q := s.Plan
		prior := jlm04LogRatio(prices[k-2], prices[k-1]) / steps[k-2].Seconds()
		current := jlm04LogRatio(prices[k-1], prices[k]) / steps[k-1].Seconds()
		acceleration := (current - prior) / (steps[k-2].Seconds()/2 + steps[k-1].Seconds()/2)
		press := pressure[i]
		values := map[string]float64{JLM03PriorVelocity: prior, JLM03Velocity: current, JLM03Acceleration: acceleration, JLM03Sell: press.sell, JLM03Spread: press.spread, JLM03Depth: press.depth}
		for j, m := range q.Metrics {
			at := pts[k]
			if m.Metric == JLM03PriorVelocity {
				at = pts[k-1]
			}
			r := JLM03Observation{PlanID: q.ID, Identity: q.Identity, WindowStart: q.WindowStart, WindowEnd: q.WindowEnd, Metric: m.Metric, Unit: m.Unit, SourceID: m.SourceID, SourceVersion: m.SourceVersion, DefinitionID: m.DefinitionID, IndependenceGroup: m.IndependenceGroup, EvidenceSHA256: jlm10TestDigest(1000 + 100*i + j), EventAt: at, ObservedAt: at.Add(300 * time.Millisecond), AvailableAt: at.Add(400 * time.Millisecond), Status: "KNOWN"}
			value := values[m.Metric]
			r.Value = &value
			profiles = append(profiles, r)
		}
	}
	var ends []JLM10End
	if endStatus != "" {
		at := pts[endIndex]
		ends = append(ends, JLM10End{PlanSHA256: key, SourceSHA256: jlm10TestDigest(200), SampleID: w.Expected[endIndex].ID, Status: endStatus, Clocks: JLM07Clocks{Unit: JLM07UTCInstant, EventTime: at, ObservedAt: at.Add(100 * time.Millisecond), AvailableAt: at.Add(200 * time.Millisecond), DecisionAt: w.DecisionAt}})
	}
	return p, key, rows, profiles, ends
}
func jlm10RatesToPrices(rates []float64, steps []time.Duration) []float64 {
	p := []float64{100}
	for i, r := range rates {
		p = append(p, p[len(p)-1]*math.Exp(-r*steps[i].Seconds()))
	}
	return p
}
func jlm10Eval(t *testing.T, p JLM10Plan, k string, v []JLM10Price, s []JLM03Observation, e []JLM10End) JLM10Report {
	t.Helper()
	r, err := JLM10Audit(p, k, v, s, e)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func jlm10Near(t *testing.T, v JLM04Value, want float64) {
	t.Helper()
	if !v.Known || !jlm10Finite(v.Value) || !jlm10Finite(want) || math.Abs(v.Value-want) > 1e-11*math.Max(1, math.Abs(want)) {
		t.Fatalf("value %+v != %g", v, want)
	}
}
func jlm10ProfileMetric(t *testing.T, s []JLM03Observation, phase, metric string) *JLM03Observation {
	t.Helper()
	for i := range s {
		if s[i].PlanID == phase && s[i].Metric == metric {
			return &s[i]
		}
	}
	t.Fatal("missing metric", phase, metric)
	return nil
}

func TestJLM10IrregularNormalizedPriceRatesAndIndependentLiquidity(t *testing.T) {
	steps := []time.Duration{time.Second, 2 * time.Second, time.Second, 3 * time.Second, 2 * time.Second}
	rates := []float64{.12, .12, .45, .8, .8}
	pressure := []jlm10TestPressure{{}, {sell: .2}, {sell: .2, spread: .2, depth: .2}, {spread: .2, depth: .2}}
	p, k, v, s, e := jlm10Fixture(t, jlm10RatesToPrices(rates, steps), steps, pressure, JLM10OnsetObserved, JLM10EndObserved, 5, 4*time.Second)
	r := jlm10Eval(t, p, k, v, s, e)
	if r.Status != "COMPLETE_SYNTHETIC_EPISODE" || r.PointCoverage.Known != 6 || r.VelocityCoverage.Known != 5 || r.AccelerationCoverage.Known != 4 || r.JerkCoverage.Known != 3 || r.PhaseCoverage.Known != 4 || r.LiquidityCoverage.Known != 4 || r.TransitionCoverage.Known != 3 {
		t.Fatalf("coverage %+v", r)
	}
	for i, v := range r.Intervals {
		jlm10Near(t, v.Velocity, rates[i])
		if v.Elapsed != steps[i] {
			t.Fatal("elapsed mismatch")
		}
		if i >= 1 {
			a := (rates[i] - rates[i-1]) / ((steps[i].Seconds() + steps[i-1].Seconds()) / 2)
			jlm10Near(t, v.Acceleration, a)
			if i >= 2 {
				prev := (rates[i-1] - rates[i-2]) / ((steps[i-1].Seconds() + steps[i-2].Seconds()) / 2)
				j := (a - prev) / ((steps[i-2].Seconds() + 2*steps[i-1].Seconds() + steps[i].Seconds()) / 4)
				jlm10Near(t, v.Jerk, j)
			}
		}
	}
	want := []string{"ORDERED_DOWNSIDE", "ACCELERATED_SELLING", "CASCADE_PRESSURE", "LIQUIDITY_PRESSURE"}
	for i, phase := range r.Phases {
		if phase.Stage != want[i] || !phase.LiquidityKnown || phase.JointLiquidity != (i >= 2) {
			t.Fatalf("phase %d %+v", i, phase)
		}
	}
	if r.Transitions[0].SincePreviousObservedChangeSeconds.Known || !r.Transitions[0].Changed {
		t.Fatalf("first transition %+v", r.Transitions[0])
	}
	jlm10Near(t, r.Transitions[1].SincePreviousObservedChangeSeconds, 3)
	jlm10Near(t, r.Transitions[2].SincePreviousObservedChangeSeconds, 2)
	jlm10Near(t, r.DownsideDurationSeconds, 9)
	if r.RecoveryStatus != "RIGHT_CENSORED" || r.RecoverySeconds.Known {
		t.Fatal("fabricated recovery")
	}
}
func TestJLM10LinearAndConstantSpeedDeclinesNoCascade(t *testing.T) {
	steps := []time.Duration{time.Second, time.Second, time.Second}
	for _, tc := range []struct {
		name       string
		prices     []float64
		vel, accel float64
	}{
		{"linear-slow", []float64{100, 99, 98, 97}, math.Log(100.0 / 99), math.Log(99.0/98) - math.Log(100.0/99)},
		{"constant-fast", jlm10RatesToPrices([]float64{.8, .8, .8}, steps), .8, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, k, v, s, e := jlm10Fixture(t, tc.prices, steps, []jlm10TestPressure{{}, {sell: .2}}, JLM10OnsetObserved, JLM10EndObserved, 3, 2*time.Second)
			r := jlm10Eval(t, p, k, v, s, e)
			jlm10Near(t, r.Intervals[0].Velocity, tc.vel)
			jlm10Near(t, r.Intervals[1].Acceleration, tc.accel)
			for _, x := range r.Phases {
				if x.Stage == "CASCADE_PRESSURE" || x.JointLiquidity {
					t.Fatalf("price-only cascade %+v", x)
				}
			}
		})
	}
}
func TestJLM10RecoveryAndCensoring(t *testing.T) {
	steps := []time.Duration{time.Second, 2 * time.Second, 3 * time.Second, time.Second}
	prices := []float64{100, 90, 70, 100, 105}
	press := []jlm10TestPressure{{}, {}, {}}
	p, k, v, s, e := jlm10Fixture(t, prices, steps, press, JLM10OnsetObserved, JLM10EndObserved, 2, 4*time.Second)
	r := jlm10Eval(t, p, k, v, s, e)
	jlm10Near(t, r.DownsideDurationSeconds, 3)
	jlm10Near(t, r.RecoverySeconds, 3)
	if r.RecoveryStatus != "OBSERVED_REFERENCE_REGAINED" || r.Phases[1].Stage != "EXHAUSTION_OBSERVE" {
		t.Fatalf("recovery/phase %+v", r)
	}
	p, k, v, s, e = jlm10Fixture(t, prices, steps, press, JLM10LeftCensored, JLM10EndObserved, 2, 4*time.Second)
	r = jlm10Eval(t, p, k, v, s, e)
	if r.Status != "CENSORED_SYNTHETIC_EPISODE" || r.DownsideDurationSeconds.Known || r.RecoverySeconds.Known {
		t.Fatalf("left censor %+v", r)
	}
	jlm10Near(t, r.ObservedDownsideSpanSeconds, 3)
	p, k, v, s, e = jlm10Fixture(t, []float64{100, 90, 70, 80, 60}, steps, press, JLM10OnsetObserved, JLM10RightCensored, 4, 4*time.Second)
	r = jlm10Eval(t, p, k, v, s, e)
	if r.Status != "CENSORED_SYNTHETIC_EPISODE" || r.DownsideDurationSeconds.Known || r.RecoverySeconds.Known || r.DirectionStatus != "OBSERVED_NET_DOWNSIDE" {
		t.Fatalf("right censor %+v", r)
	}
	jlm10Near(t, r.ObservedDownsideSpanSeconds, 7)
	p, k, v, s, e = jlm10Fixture(t, prices, steps, press, JLM10OnsetObserved, JLM10RightCensored, 4, 4*time.Second)
	r = jlm10Eval(t, p, k, v, s, e)
	if r.Status != "CENSORED_NO_OBSERVED_NET_DOWNSIDE" || r.DownsideDurationSeconds.Known || r.ObservedDownsideSpanSeconds.Known || r.RecoverySeconds.Known {
		t.Fatalf("censored non-downside %+v", r)
	}
	jlm10Near(t, r.ObservedEpisodeSpanSeconds, 7)
	r = jlm10Eval(t, p, k, v, s, nil)
	if r.EndStatus != "UNKNOWN" || r.DownsideDurationSeconds.Known || r.ObservedDownsideSpanSeconds.Known {
		t.Fatal("missing end was fabricated")
	}
}
func TestJLM10MissingGapAndNoBackfill(t *testing.T) {
	steps := []time.Duration{time.Second, 3 * time.Second, time.Second, time.Second}
	prices := []float64{100, 90, 80, 70, 60}
	press := []jlm10TestPressure{{}, {}, {}}
	p, k, v, s, e := jlm10Fixture(t, prices, steps, press, JLM10OnsetObserved, JLM10EndObserved, 4, 2*time.Second)
	r := jlm10Eval(t, p, k, v, s, e)
	if !r.Intervals[1].Gap || r.Intervals[1].Velocity.Known || r.Intervals[2].Acceleration.Known || r.Intervals[3].Jerk.Known || r.VelocityCoverage.Known != 3 || r.AccelerationCoverage.Known != 1 || r.PhaseCoverage.Known != 1 || r.DownsideDurationSeconds.Known {
		t.Fatalf("gap %+v", r)
	}
	p, k, v, s, e = jlm10Fixture(t, prices, steps, press, JLM10OnsetObserved, JLM10EndObserved, 4, 4*time.Second)
	// Interior missing price keeps both adjacent rates and dependent derivative unknown.
	missing := append(append([]JLM10Price{}, v[:2]...), v[3:]...)
	r = jlm10Eval(t, p, k, missing, s, e)
	if r.PointCoverage.Known != 4 || r.VelocityCoverage.Known != 2 || r.AccelerationCoverage.Known != 0 || r.PhaseCoverage.Known != 0 || r.DownsideDurationSeconds.Known {
		t.Fatalf("missing %+v", r)
	}
	// A price known at global review but not at an earlier phase decision may
	// contribute to global descriptive kinematics, never its earlier stage.
	v[2].Timing.Clocks.AvailableAt = p.Phases[0].Plan.DecisionAt.Add(time.Nanosecond)
	r = jlm10Eval(t, p, k, v, s, e)
	if r.Intervals[1].Velocity.Known == false || r.Phases[0].Stage != "UNKNOWN" || !r.Phases[0].LiquidityKnown || r.Phases[0].Reason != "price_kinematics_unavailable_at_phase_cutoff" {
		t.Fatalf("late phase price %+v", r.Phases[0])
	}
}
func TestJLM10PhaseReceiptsBoundAndFutureAppendInvariant(t *testing.T) {
	steps := []time.Duration{time.Second, time.Second, time.Second}
	prices := jlm10RatesToPrices([]float64{.2, .4, .8}, steps)
	press := []jlm10TestPressure{{sell: .2, spread: .2, depth: .2}, {}}
	p, k, v, s, e := jlm10Fixture(t, prices, steps, press, JLM10OnsetObserved, JLM10EndObserved, 3, 2*time.Second)
	a := jlm10Eval(t, p, k, v, s, e)
	if a.Phases[0].Stage != "CASCADE_PRESSURE" {
		t.Fatalf("fixture phase %+v", a.Phases[0])
	}
	badPrice := v[0]
	badPrice.Timing.Clocks.AvailableAt = p.Window.DecisionAt.Add(time.Second)
	badPrice.PlanSHA256 = ""
	badPrice.Price = nil
	badProfile := s[0]
	badProfile.AvailableAt = p.Phases[0].Plan.DecisionAt.Add(time.Nanosecond)
	badProfile.Value = nil
	badProfile.Metric = "garbage"
	badEnd := e[0]
	badEnd.Clocks.AvailableAt = p.Window.DecisionAt.Add(time.Second)
	badEnd.PlanSHA256 = ""
	b := jlm10Eval(t, p, k, append(v, badPrice), append(s, badProfile), append(e, badEnd))
	if !reflect.DeepEqual(a, b) {
		t.Fatal("future append changed report")
	}
	m := jlm10ProfileMetric(t, s, "phase-2", JLM03Velocity)
	wrong := *m.Value + 1
	m.Value = &wrong
	r := jlm10Eval(t, p, k, v, s, e)
	if r.Phases[0].Stage != "UNKNOWN" || r.Phases[0].Reason != "profile_price_kinematics_unbound" || !r.Phases[0].LiquidityKnown || !r.Phases[0].JointLiquidity {
		t.Fatalf("mismatched price imported fake cascade %+v", r.Phases[0])
	}
}
func TestJLM10ProfileReceiptObservabilityAndMultiAxis(t *testing.T) {
	steps := []time.Duration{time.Second, time.Second, time.Second}
	prices := jlm10RatesToPrices([]float64{.2, .4, .8}, steps)
	press := []jlm10TestPressure{{sell: .2, spread: .2, depth: .2}, {}}
	p, k, v, s, e := jlm10Fixture(t, prices, steps, press, JLM10OnsetObserved, JLM10EndObserved, 3, 2*time.Second)
	m := jlm10ProfileMetric(t, s, "phase-2", JLM03Velocity)
	m.ObservedAt = m.EventAt.Add(150 * time.Millisecond) // before source price available +200ms
	r := jlm10Eval(t, p, k, v, s, e)
	if r.Phases[0].Stage != "UNKNOWN" || r.Phases[0].Reason != "profile_price_kinematics_unbound" {
		t.Fatalf("prearrival receipt %+v", r.Phases[0])
	}
	p, k, v, s, e = jlm10Fixture(t, prices, steps, press, JLM10OnsetObserved, JLM10EndObserved, 3, 2*time.Second)
	spread := jlm10ProfileMetric(t, s, "phase-2", JLM03Spread)
	spread.EvidenceSHA256 = jlm10ProfileMetric(t, s, "phase-2", JLM03Sell).EvidenceSHA256
	r = jlm10Eval(t, p, k, v, s, e)
	if r.Phases[0].Stage != "UNKNOWN" || r.Phases[0].LiquidityKnown || r.Phases[0].RequiredCoverage.Expected != 5 {
		t.Fatalf("cross-axis alias %+v", r.Phases[0])
	}
}
func TestJLM10ExtremeFloatsAndInvalidPlans(t *testing.T) {
	steps := []time.Duration{time.Second, time.Second, time.Second}
	prices := []float64{math.SmallestNonzeroFloat64, math.MaxFloat64, math.SmallestNonzeroFloat64, math.MaxFloat64}
	p, k, v, s, e := jlm10Fixture(t, prices, steps, []jlm10TestPressure{{}, {}}, JLM10OnsetObserved, JLM10EndObserved, 3, 2*time.Second)
	r := jlm10Eval(t, p, k, v, s, e)
	if r.Status != "NO_NET_DOWNSIDE_SYNTHETIC_EPISODE" || r.DownsideDurationSeconds.Known || r.RecoverySeconds.Known {
		t.Fatalf("extreme net ascending mislabeled %+v", r.Status)
	}
	for _, x := range r.Intervals {
		if !x.Velocity.Known || !jlm10Finite(x.Velocity.Value) || x.Acceleration.Known && !jlm10Finite(x.Acceleration.Value) || x.Jerk.Known && !jlm10Finite(x.Jerk.Value) {
			t.Fatalf("extreme %+v", x)
		}
	}
	bad := math.NaN()
	v[1].Price = &bad
	r = jlm10Eval(t, p, k, v, s, e)
	if r.PointCoverage.Known != 3 || r.DownsideDurationSeconds.Known {
		t.Fatalf("nonfinite %+v", r.PointCoverage)
	}
	p.Phases[1].Plan.Metrics[1].Trigger = .3
	h, err := JLM03PlanSHA(p.Phases[1].Plan)
	if err != nil {
		t.Fatal(err)
	}
	p.Phases[1].PlanSHA256 = h
	if _, err := JLM10PlanSHA(p); err == nil {
		t.Fatal("phase threshold drift accepted")
	}
}

func TestJLM10NegativeControlNotCompleteDownside(t *testing.T) {
	for _, prices := range [][]float64{{100, 110, 120, 130}, {100, 100, 100, 100}, {100, 90, 80, 100}} {
		p, k, v, s, e := jlm10Fixture(t, prices, []time.Duration{time.Second, time.Second, time.Second}, []jlm10TestPressure{{}, {}}, JLM10OnsetObserved, JLM10EndObserved, 3, 2*time.Second)
		r := jlm10Eval(t, p, k, v, s, e)
		if r.Status != "NO_NET_DOWNSIDE_SYNTHETIC_EPISODE" || r.DirectionStatus != "NO_OBSERVED_NET_DOWNSIDE" || r.DownsideDurationSeconds.Known || r.ObservedDownsideSpanSeconds.Known || r.RecoverySeconds.Known || r.RecoveryStatus != "NOT_APPLICABLE_NO_OBSERVED_NET_DOWNSIDE" || r.PointCoverage.Known != 4 || r.PhaseCoverage.Known != 2 {
			t.Fatalf("non-downside control mislabeled: prices=%v status=%s duration=%+v recovery=%+v", prices, r.Status, r.DownsideDurationSeconds, r.RecoverySeconds)
		}
		jlm10Near(t, r.ObservedEpisodeSpanSeconds, 3)
		jlm10Near(t, r.ObservedNetDownsideLog, math.Log(prices[0]/prices[len(prices)-1]))
	}
}

func TestJLM10CrossPhaseContradictoryEvidenceLineage(t *testing.T) {
	steps := []time.Duration{time.Second, time.Second, time.Second}
	prices := jlm10RatesToPrices([]float64{.2, .4, .8}, steps)
	p, k, v, s, e := jlm10Fixture(t, prices, steps, []jlm10TestPressure{{sell: .2, spread: .2, depth: .2}, {sell: .3, spread: .3, depth: .3}}, JLM10OnsetObserved, JLM10EndObserved, 3, 2*time.Second)
	a := jlm10ProfileMetric(t, s, "phase-2", JLM03Spread)
	b := jlm10ProfileMetric(t, s, "phase-3", JLM03Spread)
	b.EvidenceSHA256 = a.EvidenceSHA256
	r := jlm10Eval(t, p, k, v, s, e)
	if r.Phases[0].Stage != "UNKNOWN" || r.Phases[1].Stage != "UNKNOWN" || r.Phases[0].LiquidityKnown || r.Phases[1].LiquidityKnown {
		t.Fatalf("contradictory bound cross-phase spread lineage was accepted: %+v %+v", r.Phases[0].Stage, r.Phases[1].Stage)
	}
}

func TestJLM10LawfulPriorVelocityLineageReuseAndUnboundClaims(t *testing.T) {
	steps := []time.Duration{time.Second, time.Second, time.Second}
	prices := jlm10RatesToPrices([]float64{.2, .4, .8}, steps)
	p, k, v, s, e := jlm10Fixture(t, prices, steps, []jlm10TestPressure{{sell: .2, spread: .2, depth: .2}, {sell: .3, spread: .3, depth: .3}}, JLM10OnsetObserved, JLM10EndObserved, 3, 2*time.Second)
	current := jlm10ProfileMetric(t, s, "phase-2", JLM03Velocity)
	prior := jlm10ProfileMetric(t, s, "phase-3", JLM03PriorVelocity)
	prior.EvidenceSHA256 = current.EvidenceSHA256
	// Both observations use exactly the same price interval and physical
	// clocks; enclosing phase plan IDs/window differ legitimately.
	r := jlm10Eval(t, p, k, v, s, e)
	if r.PhaseCoverage.Known != 2 || len(r.Phases[0].ReusedEvidenceSHA256) != 1 || len(r.Phases[1].ReusedEvidenceSHA256) != 1 || len(r.Phases[0].ConflictingEvidenceSHA256) != 0 {
		t.Fatalf("lawful prior measurement was treated as independent/invalid %+v %+v", r.Phases[0].Reason, r.Phases[1].Reason)
	}
	// A malformed unbound profile cannot mint conflicting ownership in
	// another otherwise bound phase.
	bad := jlm10ProfileMetric(t, s, "phase-3", JLM03Spread)
	bad.EvidenceSHA256 = jlm10ProfileMetric(t, s, "phase-2", JLM03Spread).EvidenceSHA256
	bad.SourceID = "misbound"
	r = jlm10Eval(t, p, k, v, s, e)
	if r.Phases[0].Stage != "CASCADE_PRESSURE" || r.Phases[1].Stage != "UNKNOWN" || len(r.Phases[0].ConflictingEvidenceSHA256) != 0 {
		t.Fatalf("unbound owner poisoned prior phase %+v %+v", r.Phases[0].Reason, r.Phases[1].Reason)
	}
}
