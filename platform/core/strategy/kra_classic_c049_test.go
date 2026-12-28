package strategy

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func c049Fixture(v ...float64) ([]C049Snapshot, C049Config) {
	t0 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	s := make([]C049Snapshot, len(v))
	for i, w := range v {
		d := t0.Add(time.Duration(i) * time.Second)
		s[i] = C049Snapshot{Time: d, AvailableAt: d, Market: "synthetic", QuoteUnit: "USD", Dataset: "fixture", Version: "v1", Source: "fixture-source", Scope: "SYNTHETIC_ENGINEERING", Bid: 100, Ask: 100 + w}
	}
	cutoff := t0.Add(time.Second)
	if len(v) > 1 {
		cutoff = s[len(s)-1].Time
	}
	return s, C049Config{Dataset: "fixture", Version: "v1", Source: "fixture-source", Scope: "SYNTHETIC_ENGINEERING", FrozenAt: t0.Add(-10 * time.Second), Market: "synthetic", QuoteUnit: "USD", Start: t0, Cutoff: cutoff, Threshold: 10, ExpectedSamples: len(v), RecoveryWindow: 10 * time.Second, MaxGap: 2 * time.Second, DecisionLag: time.Second}
}
func TestC049FirstRecoveryRed(t *testing.T) {
	s, _ := c049Fixture(5, 20, 8, 9, 20)
	a := DetectWidenAndRecover(s, 10)
	if len(a.RecoveryTimes) != 1 || !a.RecoveryTimes[0].Equal(s[2].Time) || a.RightCensored != 1 || a.Status != "UNKNOWN" {
		t.Fatal(a)
	}
}
func TestC049ImmediateConfirmedAndCensor(t *testing.T) {
	s, c := c049Fixture(5, 20, 8, 9, 20, 8)
	cp := append([]C049Snapshot(nil), s...)
	a, e := AnalyzeC049(s, c)
	if e != nil || a.Status != "COMPLETE_QUOTE_DIAGNOSTIC" || a.Started != 2 || a.Recovered != 2 || a.ImmediateLow != 2 || a.ValidSamples != 6 || a.ExpectedSamples != 6 || !reflect.DeepEqual(RecoveryDurations(a), []time.Duration{time.Second, time.Second}) {
		t.Fatal(a, e)
	}
	f, l := a.Events[0], a.Events[1]
	if !f.FirstLowAt.Equal(s[2].Time) || !f.ConfirmedAt.Equal(s[2].Time) || !f.EarliestDecision.Equal(s[3].Time) || !f.NextQuoteEventAt.Equal(s[3].Time) || f.ExecutionStatus != "NO_EXECUTION_QUOTE_ONLY" || l.ExecutionStatus != "NO_EXECUTION_DECISION_AFTER_CUTOFF" || a.PerformanceStatus != "UNKNOWN_NO_EXECUTION" {
		t.Fatal(a)
	}
	b, e := AnalyzeC049(s, c)
	if e != nil || !reflect.DeepEqual(a, b) || !reflect.DeepEqual(s, cp) {
		t.Fatal("mutation/drift")
	}
	c.Confirmation = time.Second
	a, e = AnalyzeC049(s, c)
	if e != nil || a.Recovered != 1 || a.RightCensored != 1 || a.Status != "UNKNOWN" || !a.Events[0].RecoveryAt.Equal(s[2].Time) || !a.Events[0].ConfirmedAt.Equal(s[3].Time) || !a.Events[1].RecoveryAt.IsZero() {
		t.Fatal(a, e)
	}
	s, c = c049Fixture(5, 20, 8, 20, 7, 6)
	c.Confirmation = time.Second
	a, e = AnalyzeC049(s, c)
	if e != nil || a.Recovered != 1 || !a.Events[0].FirstLowAt.Equal(s[2].Time) || !a.Events[0].RecoveryAt.Equal(s[4].Time) {
		t.Fatal(a, e)
	}
}
func TestC049RightCensorAndWindow(t *testing.T) {
	s, c := c049Fixture(5, 20, 30)
	a, e := AnalyzeC049(s, c)
	if e != nil || a.Started != 1 || a.RightCensored != 1 || a.Recovered != 0 || len(RecoveryDurations(a)) != 0 || a.Events[0].FollowupDuration != time.Second {
		t.Fatal(a, e)
	}
	s, c = c049Fixture(5, 20, 30, 40, 8, 20, 8)
	c.RecoveryWindow = time.Second
	a, e = AnalyzeC049(s, c)
	if e != nil || a.Started != 2 || a.RightCensored != 1 || a.Recovered != 1 || a.Events[0].Reason != "RECOVERY_WINDOW_EXPIRED" || !reflect.DeepEqual(RecoveryDurations(a), []time.Duration{time.Second}) {
		t.Fatal(a, e)
	}
}
func TestC049MissingLateAndGap(t *testing.T) {
	s, c := c049Fixture(5, 20, 8)
	s[2].AvailableAt = c.Cutoff.Add(time.Second)
	a, e := AnalyzeC049(s, c)
	if e != nil || a.DeferredSamples != 1 || a.MissingSamples != 1 || a.RightCensored != 1 {
		t.Fatal(a, e)
	}
	s[2].AvailableAt = time.Time{}
	a, e = AnalyzeC049(s, c)
	if e != nil || a.MissingAvailability != 1 || a.Events[0].Reason != "MISSING_AVAILABILITY" {
		t.Fatal(a, e)
	}
	s, c = c049Fixture(5, 20, 8, 20, 8)
	for i := 2; i < len(s); i++ {
		s[i].Time = s[i].Time.Add(10 * time.Second)
		s[i].AvailableAt = s[i].Time
	}
	c.Cutoff = s[len(s)-1].Time
	a, e = AnalyzeC049(s, c)
	if e != nil || a.Gaps != 1 || a.RightCensored != 1 || a.Recovered != 1 || a.Events[0].Reason != "OBSERVATION_GAP" {
		t.Fatal(a, e)
	}
	s, c = c049Fixture(5, 20, 8)
	c.Cutoff = c.Cutoff.Add(3 * time.Second)
	a, e = AnalyzeC049(s, c)
	if e != nil || a.Events[0].ExecutionStatus != "NO_EXECUTION_NO_FRESH_QUOTE_AFTER_LAG" {
		t.Fatal(a, e)
	}
}
func TestC049RejectInvalid(t *testing.T) {
	for _, change := range []func([]C049Snapshot){func(s []C049Snapshot) { s[1].Ask = math.NaN() }, func(s []C049Snapshot) { s[1].Ask = math.Inf(1) }, func(s []C049Snapshot) { s[1].Ask = 99 }, func(s []C049Snapshot) { s[1].Bid = 0 }, func(s []C049Snapshot) { s[1].Market = "other" }, func(s []C049Snapshot) { s[1].QuoteUnit = "BTC" }, func(s []C049Snapshot) { s[1].Time = s[0].Time }, func(s []C049Snapshot) { s[1].Time = s[0].Time.Add(-time.Second) }, func(s []C049Snapshot) { s[2].AvailableAt = s[0].Time }, func(s []C049Snapshot) { s[2].AvailableAt = s[2].Time.In(time.FixedZone("wrong", 0)) }, func(s []C049Snapshot) { s[0].Time = time.Unix(math.MaxInt64, 0).UTC() }} {
		s, c := c049Fixture(5, 20, 8)
		change(s)
		if _, e := AnalyzeC049(s, c); e == nil {
			t.Fatal("invalid accepted", s)
		}
	}
	for _, change := range []func(*C049Config){func(c *C049Config) { c.Threshold = math.NaN() }, func(c *C049Config) { c.Threshold = -1 }, func(c *C049Config) { c.Confirmation = c.RecoveryWindow + time.Second }, func(c *C049Config) { c.MaxGap = 0 }, func(c *C049Config) { c.ExpectedSamples = 0 }, func(c *C049Config) { c.ExpectedSamples = C049MaxSamples + 1 }, func(c *C049Config) { c.ExpectedSamples = 2 }, func(c *C049Config) { c.QuoteUnit = "" }, func(c *C049Config) { c.DecisionLag = -time.Second }} {
		s, c := c049Fixture(5, 20, 8)
		change(&c)
		if _, e := AnalyzeC049(s, c); e == nil {
			t.Fatal("bad config", c)
		}
	}
}
func TestC049IndependentReference(t *testing.T) {
	for mask := 0; mask < 256; mask++ {
		v := make([]float64, 8)
		for i := range v {
			v[i] = 5
			if mask&(1<<i) != 0 {
				v[i] = 20
			}
		}
		s, c := c049Fixture(v...)
		a, e := AnalyzeC049(s, c)
		if e != nil {
			t.Fatal(e)
		}
		started, recovered := 0, 0
		var d []time.Duration
		for i := 1; i < len(v); i++ {
			if v[i-1] <= 10 && v[i] > 10 {
				started++
				for j := i + 1; j < len(v); j++ {
					if v[j] <= 10 {
						recovered++
						d = append(d, time.Duration(j-i)*time.Second)
						break
					}
				}
			}
		}
		left := 0
		if v[0] > 10 {
			left = 1
		}
		if a.Started != started || a.Recovered != recovered || a.RightCensored != started-recovered || a.LeftCensored != left || !reflect.DeepEqual(RecoveryDurations(a), d) {
			t.Fatal(mask, a, d)
		}
	}
}
func TestC049Histogram(t *testing.T) {
	s, _ := c049Fixture(1, 3, 4, 5)
	if !reflect.DeepEqual(SpreadHistogram(s, 2), map[float64]int{0: 1, 2: 1, 4: 2}) || MaxSpread(s) != 5 {
		t.Fatal("diagnostic")
	}
	if SpreadHistogram(s, 0) != nil || !math.IsNaN(MaxSpread(nil)) {
		t.Fatal("invalid promoted")
	}
	s[0].Ask = math.NaN()
	if SpreadHistogram(s, 1) != nil || !math.IsNaN(MaxSpread(s)) {
		t.Fatal("invalid diagnostic")
	}
	if len(SpreadHistogram([]C049Snapshot{{Bid: 1, Ask: math.MaxFloat64}}, math.SmallestNonzeroFloat64)) != 1 {
		t.Fatal("extreme histogram")
	}
}

func TestC049BoundaryAndLateCannotClaimComplete(t *testing.T) {
	s, c := c049Fixture(5, 20, 8)
	c.Start = c.Start.Add(-3 * time.Second)
	a, e := AnalyzeC049(s, c)
	if e != nil || a.Status != "UNKNOWN" || a.BoundaryGaps != 1 {
		t.Fatal(a, e)
	}
	s, c = c049Fixture(5, 20, 8, 5)
	s[3].AvailableAt = c.Cutoff.Add(time.Second)
	c.ExpectedSamples = 3
	a, e = AnalyzeC049(s, c)
	if e != nil || a.Status != "COMPLETE_QUOTE_DIAGNOSTIC" || a.LateSamples != 1 || a.MissingSamples != 0 {
		t.Fatal(a, e)
	}
}

func TestC049FutureReceiptCannotPoisonVisibleClock(t *testing.T) {
	s, c := c049Fixture(5, 20, 8, 20, 8)
	s[1].AvailableAt = c.Cutoff.Add(time.Second)
	s[1].Ask = math.NaN()
	got, e := AnalyzeC049(s, c)
	if e != nil || got.ValidSamples != 4 || got.MissingSamples != 1 || got.Recovered != 1 {
		t.Fatal(got, e)
	}
	missing := append(append([]C049Snapshot(nil), s[:1]...), s[2:]...)
	want, e := AnalyzeC049(missing, c)
	if e != nil || !reflect.DeepEqual(want.Events, got.Events) || want.ValidSamples != got.ValidSamples {
		t.Fatal(want, got, e)
	}
}

func TestC049FrozenSourceBinding(t *testing.T) {
	for _, change := range []func(*C049Snapshot){
		func(q *C049Snapshot) { q.Dataset = "other" },
		func(q *C049Snapshot) { q.Version = "other" },
		func(q *C049Snapshot) { q.Source = "other" },
		func(q *C049Snapshot) { q.Scope = "other" },
	} {
		s, c := c049Fixture(5, 20, 8)
		change(&s[1])
		if _, e := AnalyzeC049(s, c); e == nil {
			t.Fatal("unbound quote accepted")
		}
	}
	s, c := c049Fixture(5, 20, 8)
	c.FrozenAt = c.Start.Add(time.Second)
	if _, e := AnalyzeC049(s, c); e == nil {
		t.Fatal("posthoc freeze accepted")
	}
}

func TestC049TransportCannotAlterDecisionCompleteness(t *testing.T) {
	s, c := c049Fixture(5, 20, 8)
	want, e := AnalyzeC049(s, c)
	if e != nil || want.Status != "COMPLETE_QUOTE_DIAGNOSTIC" {
		t.Fatal(want, e)
	}
	late := s[2]
	late.AvailableAt = c.Cutoff.Add(time.Second)
	late.Ask = math.NaN()
	got, e := AnalyzeC049(append(s, late), c)
	if e != nil || got.Status != want.Status || got.Reason != want.Reason || !reflect.DeepEqual(got.Events, want.Events) || got.ValidSamples != want.ValidSamples || got.MissingSamples != want.MissingSamples {
		t.Fatal(got, e)
	}
}

func TestC049ExplicitPriceUnitAndStrictFreeze(t *testing.T) {
	s, c := c049Fixture(5, 20, 8)
	c.FrozenAt = c.Start
	if _, e := AnalyzeC049(s, c); e == nil {
		t.Fatal("equal freeze accepted")
	}
	s, c = c049Fixture(5, 20, 8)
	c.QuoteUnit = "arbitrary"
	for i := range s {
		s[i].QuoteUnit = c.QuoteUnit
	}
	if _, e := AnalyzeC049(s, c); e == nil {
		t.Fatal("unsupported quote unit")
	}
}
