package historical

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

func jlm08Fixture(phases []string, steps []time.Duration, left bool) (JLM08Plan, []JLM08Row) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := JLM07WindowPlan{Schema: JLM07Schema, WindowID: "episode-1", Symbol: "SYNTH", DataID: "synthetic-v1", Scale: JLM07BarTime, InstantUnit: JLM07UTCInstant, DurationUnit: JLM07Nanoseconds, StartAt: start, MaxAge: time.Hour}
	p := JLM08Plan{Schema: JLM08Schema, ID: "pre-registered", Symbol: c.Symbol, DataID: c.DataID, PhaseDefinitionID: "external-stage-v1", SourceID: "fixture-source", SourceVersion: "v1", FrozenAt: start.Add(-time.Minute)}
	rows := []JLM08Row{}
	at := start
	for i, phase := range phases {
		step := time.Minute
		if steps != nil {
			step = steps[i]
		}
		end := at.Add(step)
		id := fmt.Sprintf("s%03d", i)
		c.Expected = append(c.Expected, JLM07ExpectedSample{ID: id, BarStartAt: at, EventTime: end})
		rows = append(rows, JLM08Row{Clock: JLM07Observation{WindowID: c.WindowID, DataID: c.DataID, SampleID: id, Clocks: JLM07Clocks{Unit: JLM07UTCInstant, EventTime: end, ObservedAt: end, AvailableAt: end}}, PhaseDefinitionID: p.PhaseDefinitionID, SourceID: p.SourceID, SourceVersion: p.SourceVersion, EvidenceSHA256: strings.Repeat("a", 64), Phase: phase})
		at = end
	}
	p.DecisionAt = at
	c.DecisionAt = at
	c.EndAt = at
	for i := range rows {
		rows[i].Clock.Clocks.DecisionAt = at
	}
	p.Episodes = []JLM08EpisodePlan{{Clock: c, LeftCensored: left}}
	return p, rows
}
func jlm08Run(t *testing.T, p JLM08Plan, r []JLM08Row) JLM08Report {
	t.Helper()
	h, e := JLM08PlanSHA(p)
	if e != nil {
		t.Fatal(e)
	}
	out, e := JLM08Audit(p, h, r)
	if e != nil {
		t.Fatal(e)
	}
	return out
}
func jlm08Metric(t *testing.T, e JLM08EpisodeReport, kind string) JLM08Measure {
	t.Helper()
	for _, x := range e.Measures {
		if x.Kind == kind {
			return x
		}
	}
	t.Fatalf("missing %s", kind)
	return JLM08Measure{}
}
func jlm08Check(t *testing.T, m JLM08Measure, w time.Duration, n int) {
	t.Helper()
	if m.Status != JLM08Complete || m.Elapsed == nil || m.Bars == nil || *m.Elapsed != w || *m.Bars != n {
		t.Fatalf("metric %+v want %v/%d", m, w, n)
	}
}
func TestJLM08UnequalBarReferenceAndReconfirmation(t *testing.T) {
	ph := []string{JLM08Observe, JLM08Breakout, JLM08Waiting, JLM08InitialPullback, JLM08Held, JLM08Demand, JLM08Confirmed, JLM08Continuation, JLM08PostPullback, JLM08PostHeld, JLM08Reconfirmed, JLM08Continuation, JLM08Ended}
	steps := []time.Duration{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 1, 2, 3}
	for i := range steps {
		steps[i] *= time.Minute
	}
	p, rows := jlm08Fixture(ph, steps, false)
	// The finite 61m fixture is still valid as one explicitly frozen cohort.
	p.Episodes[0].Clock.MaxAge = 2 * time.Hour
	got := jlm08Run(t, p, rows)
	e := got.Episodes[0]
	if e.Status != JLM08Complete || got.ObservationWindowCount != 3 || e.TerminalLabel != JLM08Ended {
		t.Fatalf("%+v", e)
	}
	// Independent reference: sum actual source bar lengths in (start,end].
	for _, x := range []struct {
		k    string
		a, b int
	}{{"BREAKOUT_TO_CONFIRM", 1, 6}, {"INITIAL_PULLBACK_WAIT", 1, 3}, {"INITIAL_PULLBACK_DURATION", 3, 4}, {"POST_CONFIRM_PULLBACK_WAIT", 6, 8}, {"POST_CONFIRM_PULLBACK_DURATION", 8, 9}, {"RECONFIRM_INTERVAL", 6, 10}, {"TREND_DURATION", 6, 12}} {
		var d time.Duration
		for j := x.a + 1; j <= x.b; j++ {
			d += steps[j]
		}
		jlm08Check(t, jlm08Metric(t, e, x.k), d, x.b-x.a)
	}
	for _, w := range e.Windows {
		if w.Elapsed != w.EndAt.Sub(w.StartAt) || w.Bars < 1 {
			t.Fatalf("window %+v", w)
		}
	}
	if !reflect.DeepEqual(got, jlm08Run(t, p, rows)) {
		t.Fatal("not deterministic")
	}
}
func TestJLM08SlowFastAndUnterminatedTrend(t *testing.T) {
	ph := []string{JLM08Breakout, JLM08Waiting, JLM08InitialPullback, JLM08Held, JLM08Demand, JLM08Confirmed, JLM08Continuation, JLM08Continuation}
	for _, step := range []time.Duration{time.Second, 3 * time.Minute} {
		steps := make([]time.Duration, len(ph))
		for i := range steps {
			steps[i] = step
		}
		p, r := jlm08Fixture(ph, steps, false)
		e := jlm08Run(t, p, r).Episodes[0]
		jlm08Check(t, jlm08Metric(t, e, "BREAKOUT_TO_CONFIRM"), 5*step, 5)
		m := jlm08Metric(t, e, "TREND_DURATION")
		if e.Status != JLM08Right || !e.RightCensored || e.TerminalEvidence != nil || m.End != nil || m.Elapsed != nil || m.ObservedThrough == nil || m.Status != JLM08Right {
			t.Fatalf("right censor %+v %+v", e, m)
		}
		m = jlm08Metric(t, e, "POST_CONFIRM_PULLBACK_WAIT")
		if m.Status != JLM08Right || m.End != nil {
			t.Fatalf("post wait %+v", m)
		}
	}
}
func TestJLM08FalseBreakoutAndLostPullback(t *testing.T) {
	for _, ph := range [][]string{
		{JLM08Breakout, JLM08Failed},
		{JLM08Breakout, JLM08Waiting, JLM08InitialPullback, JLM08Failed},
		{JLM08Breakout, JLM08Waiting, JLM08InitialPullback, JLM08Held, JLM08Demand, JLM08Confirmed, JLM08PostPullback, JLM08Failed},
	} {
		p, r := jlm08Fixture(ph, nil, false)
		out := jlm08Run(t, p, r)
		e := out.Episodes[0]
		if out.FailedEpisodes != 1 || e.TerminalEvidence == nil || e.RightCensored {
			t.Fatalf("failure %+v", e)
		}
		jlm08Check(t, jlm08Metric(t, e, "CONFIRMATION_FAILURE_TIME"), time.Duration(len(ph)-1)*time.Minute, len(ph)-1)
		if len(ph) < 8 {
			if m := jlm08Metric(t, e, "BREAKOUT_TO_CONFIRM"); m.Status != JLM08Failure || m.End != nil || m.Elapsed != nil {
				t.Fatalf("fake confirmation %+v", m)
			}
			if m := jlm08Metric(t, e, "TREND_DURATION"); m.Status != JLM08NA {
				t.Fatalf("false trend %+v", m)
			}
		} else {
			if m := jlm08Metric(t, e, "RECONFIRM_INTERVAL"); m.Status != JLM08Failure || m.End != nil || m.Elapsed != nil {
				t.Fatalf("fake reconfirmation %+v", m)
			}
		}
	}
}
func TestJLM08MissingAndCensor(t *testing.T) {
	ph := []string{JLM08Breakout, JLM08Waiting, JLM08Held, JLM08Demand, JLM08Confirmed, JLM08Ended}
	p, r := jlm08Fixture(ph, nil, false)
	e := jlm08Run(t, p, r).Episodes[0]
	if e.Status != JLM08Unknown || jlm08Metric(t, e, "INITIAL_PULLBACK_WAIT").Status != JLM08Unknown || jlm08Metric(t, e, "INITIAL_PULLBACK_DURATION").Status != JLM08Unknown {
		t.Fatalf("missing begin %+v", e)
	}
	missing := append(append([]JLM08Row{}, r[:2]...), r[3:]...)
	e = jlm08Run(t, p, missing).Episodes[0]
	if e.Status != JLM08Unknown || e.Missing != 1 || e.TerminalEvidence == nil || jlm08Metric(t, e, "TREND_DURATION").Elapsed != nil {
		t.Fatalf("gap %+v", e)
	}
	p, r = jlm08Fixture([]string{JLM08Confirmed, JLM08Continuation, JLM08Ended}, nil, true)
	e = jlm08Run(t, p, r).Episodes[0]
	if e.Status != JLM08Left || jlm08Metric(t, e, "TREND_DURATION").Status != JLM08Left || jlm08Metric(t, e, "TREND_DURATION").Start != nil {
		t.Fatalf("left %+v", e)
	}
	p, r = jlm08Fixture([]string{JLM08Continuation, JLM08Continuation}, nil, true)
	e = jlm08Run(t, p, r).Episodes[0]
	if e.Status != JLM08Both || e.Windows[0].Status != JLM08Both {
		t.Fatalf("both %+v", e)
	}
}
func TestJLM08PITAndBound(t *testing.T) {
	p, r := jlm08Fixture([]string{JLM08Breakout, JLM08Failed}, nil, false)
	want := jlm08Run(t, p, r)
	future := r[0]
	future.Clock.Clocks.AvailableAt = p.DecisionAt.Add(time.Nanosecond)
	future.Clock.WindowID = "bad"
	future.Phase = "bad"
	many := append([]JLM08Row{}, r...)
	for len(many) < JLM08MaxRows {
		many = append(many, future)
	}
	if got := jlm08Run(t, p, many); !reflect.DeepEqual(got, want) {
		t.Fatalf("future alters report %+v", got)
	}
	if got := jlm08Run(t, p, append(many, future)); got.Status != JLM08Unknown || got.Reason != "ROW_LIMIT_EXCEEDED" {
		t.Fatalf("overflow %+v", got)
	}
	future.Clock.Clocks.AvailableAt = p.DecisionAt
	if got := jlm08Run(t, p, append(r, future)); got.Status != JLM08Unknown || got.Reason != "INVALID_VISIBLE_ROW" {
		t.Fatalf("visible invalid %+v", got)
	}
	bad := append([]JLM08Row{}, r...)
	bad[0].Clock.Clocks.ObservedAt = bad[0].Clock.Clocks.EventTime.Add(time.Second)
	if got := jlm08Run(t, p, bad); got.Status != JLM08Unknown {
		t.Fatalf("contradictory %+v", got)
	}
	if got := jlm08Run(t, p, []JLM08Row{r[1], r[0]}); got.Status != JLM08Unknown {
		t.Fatalf("rollback %+v", got)
	}
	if got := jlm08Run(t, p, []JLM08Row{r[0], r[0], r[1]}); got.Status != JLM08Unknown {
		t.Fatalf("duplicate %+v", got)
	}
	p.Episodes[0].Clock.MaxAge = time.Second
	if got := jlm08Run(t, p, r); got.Status != JLM08Unknown || got.Episodes[0].Stale != 1 {
		t.Fatalf("stale %+v", got)
	}
}
func TestJLM08InvalidStageAndFrozenRoster(t *testing.T) {
	p, r := jlm08Fixture([]string{JLM08Breakout, JLM08Confirmed}, nil, false)
	if got := jlm08Run(t, p, r); got.Status != JLM08Unknown || got.Episodes[0].Reason != "INVALID_PHASE_ORDER" {
		t.Fatalf("phase order %+v", got)
	}
	h, e := JLM08PlanSHA(p)
	if e != nil {
		t.Fatal(e)
	}
	p.Episodes[0].LeftCensored = true
	if _, e := JLM08Audit(p, h, r); e == nil {
		t.Fatal("changed plan passed")
	}
	p.Episodes[0].Clock.Expected[1].BarStartAt = p.Episodes[0].Clock.Expected[1].BarStartAt.Add(time.Nanosecond)
	if _, e := JLM08PlanSHA(p); e == nil {
		t.Fatal("gap in frozen roster passed")
	}
}

func TestJLM08LeftPostCycleDenominatorAndFirstTerminal(t *testing.T) {
	p, r := jlm08Fixture([]string{JLM08PostPullback, JLM08PostHeld, JLM08Reconfirmed, JLM08Continuation, JLM08PostPullback, JLM08PostHeld, JLM08Reconfirmed, JLM08Ended}, nil, true)
	out := jlm08Run(t, p, r)
	for _, kind := range []string{"POST_CONFIRM_PULLBACK_WAIT", "POST_CONFIRM_PULLBACK_DURATION", "RECONFIRM_INTERVAL"} {
		found := false
		for _, d := range out.Measures {
			if d.Kind == kind {
				found = true
				if d.Expected != 2 || d.Complete != 1 || d.LeftCensored != 1 {
					t.Fatalf("lost left cycle %+v", d)
				}
			}
		}
		if !found {
			t.Fatalf("missing %s", kind)
		}
		for _, m := range out.Episodes[0].Measures {
			if m.Kind == kind && m.Status == JLM08Left && (m.Elapsed != nil || m.Bars != nil || m.Start != nil) {
				t.Fatalf("invented left boundary %+v", m)
			}
		}
	}
	p, r = jlm08Fixture([]string{JLM08Failed}, nil, true)
	e := jlm08Run(t, p, r).Episodes[0]
	f := jlm08Metric(t, e, "CONFIRMATION_FAILURE_TIME")
	if e.Status != JLM08Left || f.Status != JLM08Left || f.Start != nil || f.End != nil || f.Elapsed != nil || e.TerminalEvidence == nil {
		t.Fatalf("left terminal %+v %+v", e, f)
	}
	p, r = jlm08Fixture([]string{JLM08Continuation, JLM08Continuation}, nil, true)
	e = jlm08Run(t, p, r).Episodes[0]
	if m := jlm08Metric(t, e, "TREND_DURATION"); m.Status != JLM08Both || m.Start != nil || m.End != nil || m.Elapsed != nil {
		t.Fatalf("both trend %+v", m)
	}
	p, r = jlm08Fixture([]string{JLM08PostPullback, JLM08PostPullback}, nil, true)
	e = jlm08Run(t, p, r).Episodes[0]
	for _, kind := range []string{"POST_CONFIRM_PULLBACK_DURATION", "RECONFIRM_INTERVAL"} {
		if m := jlm08Metric(t, e, kind); m.Status != JLM08Both || m.Start != nil || m.End != nil || m.Elapsed != nil {
			t.Fatalf("open left post %+v", m)
		}
	}
}
