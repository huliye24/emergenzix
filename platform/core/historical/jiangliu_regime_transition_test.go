package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func jlm05Fixture() JLM05Plan {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return JLM05Plan{Schema: JLM05Schema, ID: "synthetic", Symbol: "SYNTH", Timeframe: "1m", DataID: "data-v1", FeatureSetID: "features", FeatureVersion: "1", BullProxyID: "bull-stage", BearProxyID: "bear-stage", FrozenAt: start.Add(-time.Minute), StartAt: start, Cutoff: start.Add(5 * time.Minute), Step: time.Minute, MaxAge: time.Minute, Slots: 6, ConfirmationBars: 2}
}
func jlm05Row(p JLM05Plan, i int, bull, bear JLM01Status) JLM01Snapshot {
	at := p.StartAt.Add(time.Duration(i) * p.Step)
	id := jlm05Identity(p, at)
	ch := func(s JLM01Status, proxy string) JLM01Channel {
		c := JLM01Channel{Identity: id, Status: s, ProxyID: proxy, Coverage: JLM01Coverage{Expected: 1}}
		if s != JLM01Unknown {
			v := 0.0
			c.ProxyValue = &v
			c.AvailableAt = &at
			c.Coverage.Observed = 1
		}
		return c
	}
	return JLM01Snapshot{Schema: JLM01Schema, Identity: id, DecisionAt: at, MaxAge: p.MaxAge, Bull: ch(bull, p.BullProxyID), Bear: ch(bear, p.BearProxyID)}
}
func jlm05Run(t *testing.T, p JLM05Plan, rows []JLM01Snapshot) JLM05Report {
	t.Helper()
	h, e := JLM05PlanSHA(p)
	if e != nil {
		t.Fatal(e)
	}
	r, e := JLM05Audit(p, h, rows)
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestJLM05Transitions(t *testing.T) {
	p := jlm05Fixture()
	c, o := JLM01Confirmed, JLM01Observe
	rows := []JLM01Snapshot{jlm05Row(p, 0, c, o), jlm05Row(p, 1, c, o), jlm05Row(p, 2, o, o), jlm05Row(p, 3, o, o), jlm05Row(p, 4, o, c), jlm05Row(p, 5, o, c)}
	want := []JLM05Context{JLM05Transition, JLM05Bull, JLM05Transition, JLM05Range, JLM05Transition, JLM05Bear}
	for i, w := range want {
		p.Cutoff = p.StartAt.Add(time.Duration(i) * p.Step)
		r := jlm05Run(t, p, rows)
		if r.Context != w || r.Due != i+1 || r.Observed != i+1 || r.NotDue != 5-i || r.Missing != 0 {
			t.Fatalf("step %d: %+v want %s", i, r, w)
		}
	}
	rows[2] = jlm05Row(p, 2, o, c)
	rows[3] = jlm05Row(p, 3, o, c)
	rows[4] = jlm05Row(p, 4, c, o)
	rows[5] = jlm05Row(p, 5, c, o)
	if r := jlm05Run(t, p, rows); r.Context != JLM05Bull {
		t.Fatalf("bear to bull: %+v", r)
	}
}
func TestJLM05ImmediateMixedUnknownAndMissing(t *testing.T) {
	p := jlm05Fixture()
	p.Cutoff = p.StartAt.Add(time.Minute)
	c, o, u := JLM01Confirmed, JLM01Observe, JLM01Unknown
	first := jlm05Row(p, 0, c, o)
	cases := []struct {
		b, a       JLM01Status
		want       JLM05Context
		conflict   bool
		bull, bear int
	}{
		{c, c, JLM05Mixed, true, 2, 2}, {c, u, JLM05Unknown, false, 2, 1}, {u, c, JLM05Unknown, false, 1, 2}, {u, u, JLM05Unknown, false, 1, 1}, {c, JLM01Candidate, JLM05Transition, false, 2, 2},
	}
	for _, x := range cases {
		r := jlm05Run(t, p, []JLM01Snapshot{first, jlm05Row(p, 1, x.b, x.a)})
		if r.Context != x.want || r.Conflict != x.conflict || r.BullKnown != x.bull || r.BearKnown != x.bear {
			t.Fatalf("%+v", r)
		}
	}
	r := jlm05Run(t, p, []JLM01Snapshot{first})
	if r.Context != JLM05Unknown || r.Missing != 1 || r.Consecutive != 0 {
		t.Fatalf("missing %+v", r)
	}
	partial := jlm05Row(p, 1, c, o)
	partial.Bull.Coverage.Expected = 2
	r = jlm05Run(t, p, []JLM01Snapshot{first, partial})
	if r.Context != JLM05Unknown || r.Unknown != 1 || r.BullKnown != 1 {
		t.Fatalf("partial %+v", r)
	}
}
func TestJLM05NoFlickerAndGapBreak(t *testing.T) {
	p := jlm05Fixture()
	c, o := JLM01Confirmed, JLM01Observe
	rows := []JLM01Snapshot{}
	for i := 0; i < 6; i++ {
		if i%2 == 0 {
			rows = append(rows, jlm05Row(p, i, c, o))
		} else {
			rows = append(rows, jlm05Row(p, i, o, c))
		}
	}
	for i := 0; i < 6; i++ {
		p.Cutoff = p.StartAt.Add(time.Duration(i) * p.Step)
		if r := jlm05Run(t, p, rows); r.Context != JLM05Transition || r.Consecutive != 1 {
			t.Fatalf("flicker %+v", r)
		}
	}
	rows = []JLM01Snapshot{jlm05Row(p, 3, c, o), jlm05Row(p, 5, c, o)}
	if r := jlm05Run(t, p, rows); r.Context != JLM05Transition || r.Missing != 4 || r.Consecutive != 1 {
		t.Fatalf("gap %+v", r)
	}
}
func TestJLM05FutureInvarianceAndVisibleMalformed(t *testing.T) {
	p := jlm05Fixture()
	p.Cutoff = p.StartAt.Add(time.Minute)
	c, o := JLM01Confirmed, JLM01Observe
	rows := []JLM01Snapshot{jlm05Row(p, 0, c, o), jlm05Row(p, 1, c, o)}
	want := jlm05Run(t, p, rows)
	future := jlm05Row(p, 2, c, c)
	future.Identity.Symbol = "bad"
	future.Schema = "bad"
	if got := jlm05Run(t, p, append(rows, future)); !reflect.DeepEqual(got, want) {
		t.Fatalf("future altered %+v", got)
	}
	future.DecisionAt = p.Cutoff
	if got := jlm05Run(t, p, append(rows, future)); got.Context != JLM05Unknown || got.Invalid != 1 {
		t.Fatalf("visible contradictory %+v", got)
	}
	for _, bad := range [][]JLM01Snapshot{{rows[1], rows[0]}, {rows[0], rows[0], rows[1]}} {
		if got := jlm05Run(t, p, bad); got.Context != JLM05Unknown || got.Invalid != 1 {
			t.Fatalf("order %+v", got)
		}
	}
	bad := rows[0]
	v := math.NaN()
	bad.Bear.ProxyValue = &v
	if got := jlm05Run(t, p, []JLM01Snapshot{bad, rows[1]}); got.Context != JLM05Unknown || got.Invalid != 1 {
		t.Fatalf("nan %+v", got)
	}
	bad = rows[1]
	bad.Bear.ProxyID = p.BullProxyID
	if got := jlm05Run(t, p, []JLM01Snapshot{rows[0], bad}); got.Context != JLM05Unknown || got.Invalid != 1 {
		t.Fatalf("proxy alias %+v", got)
	}
}
func TestJLM05StaleAndBoundary(t *testing.T) {
	p := jlm05Fixture()
	p.Slots = 2
	p.Cutoff = p.StartAt.Add(2 * time.Minute)
	c, o := JLM01Confirmed, JLM01Observe
	rows := []JLM01Snapshot{jlm05Row(p, 0, c, o), jlm05Row(p, 1, c, o)}
	if got := jlm05Run(t, p, rows); got.Context != JLM05Bull {
		t.Fatalf("age equality %+v", got)
	}
	p.Cutoff = p.Cutoff.Add(time.Nanosecond)
	if got := jlm05Run(t, p, rows); got.Context != JLM05Unknown || got.Reason != "EXPIRED_CONTEXT" {
		t.Fatalf("expired %+v", got)
	}
	p.Cutoff = p.StartAt.Add(time.Minute + time.Second)
	p.MaxAge = time.Second
	rows[1].DecisionAt = rows[1].Identity.BarCloseAt.Add(2 * time.Second)
	rows[1].MaxAge = time.Minute
	p.Cutoff = p.StartAt.Add(time.Minute + 2*time.Second)
	if got := jlm05Run(t, p, rows); got.Context != JLM05Unknown || got.Stale != 1 {
		t.Fatalf("late %+v", got)
	}
}
func TestJLM05FrozenPlan(t *testing.T) {
	p := jlm05Fixture()
	h, e := JLM05PlanSHA(p)
	if e != nil {
		t.Fatal(e)
	}
	p.ConfirmationBars++
	if _, e := JLM05Audit(p, h, nil); e == nil {
		t.Fatal("unbound change")
	}
	p = jlm05Fixture()
	p.BearProxyID = p.BullProxyID
	if _, e := JLM05PlanSHA(p); e == nil {
		t.Fatal("aliased proxies")
	}
	p = jlm05Fixture()
	p.Step = time.Duration(math.MaxInt64)
	if _, e := JLM05PlanSHA(p); e == nil {
		t.Fatal("overflow")
	}
	p = jlm05Fixture()
	p.Cutoff = p.FrozenAt
	if got := jlm05Run(t, p, nil); got.Context != JLM05Unknown || got.Due != 0 || got.NotDue != 6 {
		t.Fatalf("not due %+v", got)
	}
}

func TestJLM05TransportBoundAndSourceExpiry(t *testing.T) {
	p := jlm05Fixture()
	p.Slots = 2
	p.Cutoff = p.StartAt.Add(time.Minute + time.Second)
	c, o := JLM01Confirmed, JLM01Observe
	rows := []JLM01Snapshot{jlm05Row(p, 0, c, o), jlm05Row(p, 1, c, o)}
	rows[1].MaxAge = time.Second
	want := jlm05Run(t, p, rows)
	if want.Context != JLM05Bull {
		t.Fatalf("source boundary %+v", want)
	}
	future := jlm05Row(p, 2, c, c)
	for len(rows) < JLM05MaxRows {
		rows = append(rows, future)
	}
	if got := jlm05Run(t, p, rows); !reflect.DeepEqual(got, want) {
		t.Fatalf("bounded future %+v", got)
	}
	if got := jlm05Run(t, p, append(rows, future)); got.Context != JLM05Unknown || got.Reason != "ROW_LIMIT_EXCEEDED" || got.Observed != 0 || got.Missing != 0 {
		t.Fatalf("overflow %+v", got)
	}
	p.Cutoff = p.Cutoff.Add(time.Nanosecond)
	if got := jlm05Run(t, p, rows[:2]); got.Context != JLM05Unknown || got.Reason != "EXPIRED_CONTEXT" {
		t.Fatalf("short source TTL %+v", got)
	}
}
