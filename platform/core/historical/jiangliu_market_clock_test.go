package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func jlm07FixtureStart() time.Time {
	return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
}
func jlm07BarPlan(id string, widths []time.Duration, gaps []time.Duration) JLM07WindowPlan {
	start := jlm07FixtureStart()
	p := JLM07WindowPlan{Schema: JLM07Schema, WindowID: id, Symbol: "BTCUSDT", DataID: "frozen-1",
		Scale: JLM07BarTime, InstantUnit: JLM07UTCInstant, DurationUnit: JLM07Nanoseconds,
		StartAt: start, DecisionAt: start.Add(10 * time.Hour), MaxAge: 24 * time.Hour}
	cursor := start
	for i, w := range widths {
		if i > 0 && len(gaps) >= i {
			cursor = cursor.Add(gaps[i-1])
		}
		end := cursor.Add(w)
		p.Expected = append(p.Expected, JLM07ExpectedSample{
			ID: string(rune('A' + i)), EventTime: end, BarStartAt: cursor})
		cursor = end
	}
	p.EndAt = cursor
	if len(widths) == 0 {
		p.EndAt = start.Add(time.Hour)
	}
	return p
}
func jlm07EventPlan(id string, scale JLM07Scale, offsets ...time.Duration) JLM07WindowPlan {
	start := jlm07FixtureStart()
	p := JLM07WindowPlan{Schema: JLM07Schema, WindowID: id, Symbol: "BTCUSDT", DataID: "frozen-1",
		Scale: scale, InstantUnit: JLM07UTCInstant, DurationUnit: JLM07Nanoseconds,
		StartAt: start, EndAt: start.Add(time.Hour), DecisionAt: start.Add(10 * time.Hour), MaxAge: 24 * time.Hour}
	for i, offset := range offsets {
		p.Expected = append(p.Expected, JLM07ExpectedSample{ID: string(rune('A' + i)), EventTime: start.Add(offset)})
	}
	return p
}
func jlm07Rows(p JLM07WindowPlan) []JLM07Observation {
	out := make([]JLM07Observation, 0, len(p.Expected))
	for _, x := range p.Expected {
		out = append(out, JLM07Observation{WindowID: p.WindowID, DataID: p.DataID, SampleID: x.ID,
			Clocks: JLM07Clocks{Unit: JLM07UTCInstant, EventTime: x.EventTime,
				ObservedAt: x.EventTime.Add(time.Second), AvailableAt: x.EventTime.Add(2 * time.Second),
				DecisionAt: p.DecisionAt}})
	}
	return out
}
func jlm07PlanHash(t *testing.T, p JLM07WindowPlan) string {
	t.Helper()
	h, err := JLM07PlanSHA(p)
	if err != nil || h == "" {
		t.Fatalf("plan invalid: %v", err)
	}
	return h
}
func jlm07Audit(t *testing.T, p JLM07WindowPlan, rows []JLM07Observation) JLM07WindowResult {
	t.Helper()
	r, err := JLM07AuditWindow(p, jlm07PlanHash(t, p), rows)
	if err != nil {
		t.Fatal(err)
	}
	return r
}
func jlm07Compare(t *testing.T, a, b JLM07WindowPlan) JLM07Comparison {
	t.Helper()
	r, err := JLM07CompareWindows("comparison-1", &a, jlm07PlanHash(t, a), jlm07Rows(a),
		&b, jlm07PlanHash(t, b), jlm07Rows(b))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestJLM07BarCountAndElapsedAreDifferentMeasures(t *testing.T) {
	a := jlm07BarPlan("bull", []time.Duration{time.Hour, time.Hour}, nil)
	b := jlm07BarPlan("bear", []time.Duration{30 * time.Minute, 30 * time.Minute}, nil)
	r := jlm07Compare(t, a, b)
	if r.DecisionStatus != JLM07Complete || !r.ElapsedComparable || r.EqualElapsed ||
		r.Bull.VisibleBars != 2 || r.Bear.VisibleBars != 2 || r.Bull.Elapsed != 2*time.Hour || r.Bear.Elapsed != time.Hour {
		t.Fatalf("equal counts treated as equal elapsed: %+v", r)
	}
	b = jlm07BarPlan("bear", []time.Duration{30 * time.Minute, 30 * time.Minute, 30 * time.Minute, 30 * time.Minute}, nil)
	r = jlm07Compare(t, a, b)
	if r.DecisionStatus != JLM07Complete || !r.EqualElapsed || r.Bull.VisibleBars != 2 || r.Bear.VisibleBars != 4 ||
		!r.Bull.RosterSpanKnown || r.Bull.RosterSpan != 2*time.Hour || r.Bear.RosterSpan != 2*time.Hour {
		t.Fatalf("equal elapsed, different bar count lost: %+v", r)
	}
	gapped := jlm07BarPlan("gapped", []time.Duration{time.Hour, time.Hour}, []time.Duration{time.Hour})
	g := jlm07Audit(t, gapped, jlm07Rows(gapped))
	if g.Elapsed != 3*time.Hour || g.ExpectedBarTime != 2*time.Hour || g.VisibleBarTime != 2*time.Hour ||
		g.RosterSpan != 3*time.Hour || g.VisibleSpan != 3*time.Hour {
		t.Fatalf("gaps collapsed into bar duration: %+v", g)
	}
}

func TestJLM07WallAndEventCountWindows(t *testing.T) {
	a := jlm07EventPlan("wall", JLM07WallClock, 10*time.Minute, 25*time.Minute)
	b := jlm07EventPlan("event-count", JLM07EventCount, 0, 10*time.Minute, 10*time.Minute)
	r := jlm07Compare(t, a, b)
	if !r.EqualElapsed || r.DecisionStatus != JLM07Complete || r.Bull.Scale != JLM07WallClock ||
		r.Bear.Scale != JLM07EventCount || r.Bull.VisibleEvents != 2 || r.Bear.VisibleEvents != 3 ||
		r.Bear.VisibleBars != 0 || r.Bear.Elapsed != time.Hour || r.Bear.VisibleSpan != 10*time.Minute {
		t.Fatalf("wall/event scale conflation: %+v", r)
	}
	// Distinct event identities at an equal timestamp are not duplicates.
	if r.Bear.Slots[1].Status != JLM07Visible || r.Bear.Slots[2].Status != JLM07Visible {
		t.Fatalf("equal-instant distinct events lost: %+v", r.Bear.Slots)
	}
	single := jlm07EventPlan("one", JLM07EventCount, 10*time.Minute)
	s := jlm07Audit(t, single, jlm07Rows(single))
	if !s.VisibleSpanKnown || s.VisibleSpan != 0 || s.VisibleEvents != 1 || s.DecisionStatus != JLM07Complete || s.Elapsed != time.Hour {
		t.Fatalf("single event extent confused with missing: %+v", s)
	}
}

func TestJLM07LateDataCannotBackfillVisibleSnapshot(t *testing.T) {
	p := jlm07BarPlan("x", []time.Duration{time.Hour, time.Hour}, nil)
	rows := jlm07Rows(p)
	missing := jlm07Audit(t, p, rows[:1])
	late := rows[1]
	late.Clocks.ObservedAt = p.DecisionAt.Add(time.Second)
	late.Clocks.AvailableAt = p.DecisionAt.Add(2 * time.Second)
	got := jlm07Audit(t, p, []JLM07Observation{rows[0], late})
	if missing.VisibleSHA != got.VisibleSHA || got.DecisionStatus != JLM07Unknown ||
		got.Slots[1].Status != JLM07Late || len(got.Visible) != 1 ||
		len(got.Diagnostics) != 1 || !got.Diagnostics[0].AfterDecision {
		t.Fatalf("late receipt rewrote past visibility: %+v", got)
	}
	// A late duplicate must not contaminate an earlier complete as-of record.
	original := jlm07Audit(t, p, rows)
	for _, order := range [][]JLM07Observation{
		{rows[0], rows[1], late},
		{late, rows[0], rows[1]},
	} {
		got = jlm07Audit(t, p, order)
		if original.VisibleSHA != got.VisibleSHA || got.DecisionStatus != JLM07Complete ||
			got.ReviewStatus != JLM07Unknown || len(got.Visible) != 2 ||
			len(got.Diagnostics) != 1 || got.Diagnostics[0].Reason != "LATE_DUPLICATE" {
			t.Fatalf("post-cutoff duplicate backfilled or invalidated decision: %+v", got)
		}
	}
	bad := late
	bad.DataID = "unrelated"
	got = jlm07Audit(t, p, []JLM07Observation{rows[0], bad})
	if got.Slots[1].Status != JLM07Missing || got.Diagnostics[0].Reason != "LATE_UNBOUND" || got.VisibleSHA != missing.VisibleSHA {
		t.Fatalf("unbound late row established sample evidence: %+v", got)
	}
}

func TestJLM07DuplicateRollbackOutOfOrderAndStale(t *testing.T) {
	p := jlm07EventPlan("clock", JLM07EventCount, 0, 10*time.Minute, 20*time.Minute)
	rows := jlm07Rows(p)
	dup := rows[0]
	x := jlm07Audit(t, p, []JLM07Observation{rows[0], dup, rows[1], rows[2]})
	if x.Slots[0].Status != JLM07Duplicate || x.VisibleEvents != 2 || x.DecisionStatus != JLM07Unknown {
		t.Fatalf("duplicate accepted: %+v", x)
	}
	// Arrival clocks regress; the third receipt remains below the original
	// high-water mark even though it follows the second receipt.
	changed := jlm07Rows(p)
	changed[0].Clocks.ObservedAt = p.StartAt.Add(40 * time.Minute)
	changed[0].Clocks.AvailableAt = p.StartAt.Add(41 * time.Minute)
	x = jlm07Audit(t, p, changed)
	if x.Slots[1].Status != JLM07Rollback || x.Slots[2].Status != JLM07Rollback || x.VisibleEvents != 1 {
		t.Fatalf("clock rollback hidden: %+v", x)
	}
	delayedEarlier := rows[0]
	delayedEarlier.Clocks.ObservedAt = p.StartAt.Add(15 * time.Minute)
	delayedEarlier.Clocks.AvailableAt = p.StartAt.Add(16 * time.Minute)
	x = jlm07Audit(t, p, []JLM07Observation{rows[1], delayedEarlier, rows[2]})
	if x.Slots[0].Status != JLM07OutOfOrder || x.VisibleEvents != 2 || x.DecisionStatus != JLM07Unknown {
		t.Fatalf("event order silently sorted: %+v", x)
	}
	p.MaxAge = p.DecisionAt.Sub(rows[2].Clocks.EventTime)
	rows[2].Clocks.AvailableAt = p.DecisionAt
	x = jlm07Audit(t, p, rows)
	if x.Slots[0].Status != JLM07Stale || x.Slots[1].Status != JLM07Stale ||
		x.Slots[2].Status != JLM07Visible || x.VisibleEvents != 1 || x.DecisionStatus != JLM07Unknown {
		t.Fatalf("staleness or equality boundary mishandled: %+v", x)
	}
}

func TestJLM07ClockValidationAndBinding(t *testing.T) {
	for _, tc := range []struct {
		name string
		mut  func(*JLM07Observation)
		want string
	}{
		{"missing observed", func(r *JLM07Observation) { r.Clocks.ObservedAt = time.Time{} }, "MISSING_CLOCK"},
		{"missing event", func(r *JLM07Observation) { r.Clocks.EventTime = time.Time{} }, "MISSING_CLOCK"},
		{"missing decision", func(r *JLM07Observation) { r.Clocks.DecisionAt = time.Time{} }, "MISSING_CLOCK"},
		{"wrong clock unit", func(r *JLM07Observation) { r.Clocks.Unit = "UNIX_MILLISECONDS" }, "INVALID_CLOCK_UNIT"},
		{"wrong time zone", func(r *JLM07Observation) {
			r.Clocks.ObservedAt = r.Clocks.ObservedAt.In(time.FixedZone("nonutc", 8*3600))
		}, "INVALID_CLOCK_ZONE"},
		{"observed before event", func(r *JLM07Observation) { r.Clocks.ObservedAt = r.Clocks.EventTime.Add(-time.Nanosecond) }, "INVALID_CLOCK_ORDER"},
		{"available before observed", func(r *JLM07Observation) { r.Clocks.AvailableAt = r.Clocks.ObservedAt.Add(-time.Nanosecond) }, "INVALID_CLOCK_ORDER"},
		{"event mismatch", func(r *JLM07Observation) { r.Clocks.EventTime = r.Clocks.EventTime.Add(-time.Nanosecond) }, "IDENTITY_OR_CUTOFF_MISMATCH"},
		{"decision mismatch", func(r *JLM07Observation) { r.Clocks.DecisionAt = r.Clocks.DecisionAt.Add(time.Second) }, "IDENTITY_OR_CUTOFF_MISMATCH"},
		{"window mismatch", func(r *JLM07Observation) { r.WindowID = "unrelated" }, "IDENTITY_OR_CUTOFF_MISMATCH"},
		{"data mismatch", func(r *JLM07Observation) { r.DataID = "unrelated" }, "IDENTITY_OR_CUTOFF_MISMATCH"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := jlm07EventPlan("clock", JLM07EventCount, 0)
			row := jlm07Rows(p)[0]
			tc.mut(&row)
			x := jlm07Audit(t, p, []JLM07Observation{row})
			if x.DecisionStatus != JLM07Unknown || x.VisibleEvents != 0 || x.Slots[0].Status != tc.want {
				t.Fatalf("invalid clock/identity accepted: %+v", x)
			}
		})
	}
	p := jlm07EventPlan("equal", JLM07WallClock, 0)
	c := JLM07Clocks{Unit: JLM07UTCInstant, EventTime: p.StartAt, ObservedAt: p.StartAt, AvailableAt: p.StartAt, DecisionAt: p.StartAt}
	if JLM07ClockStatus(c) != JLM07Visible {
		t.Fatal("coincident clock boundaries rejected")
	}
	c.AvailableAt = c.DecisionAt.Add(time.Nanosecond)
	if JLM07ClockStatus(c) != JLM07Late {
		t.Fatal("post-decision availability not explicit")
	}
}

func TestJLM07PlanValidationAndEmptyWindows(t *testing.T) {
	for _, tc := range []struct {
		name string
		mut  func(*JLM07WindowPlan)
	}{
		{"unknown schema", func(p *JLM07WindowPlan) { p.Schema = "other" }},
		{"wrong instant unit", func(p *JLM07WindowPlan) { p.InstantUnit = "UNIX_SECONDS" }},
		{"wrong duration unit", func(p *JLM07WindowPlan) { p.DurationUnit = "MILLISECONDS" }},
		{"wrong zone", func(p *JLM07WindowPlan) { p.StartAt = p.StartAt.In(time.FixedZone("bad", 3600)) }},
		{"zero wall span", func(p *JLM07WindowPlan) { p.EndAt = p.StartAt }},
		{"decision before window close", func(p *JLM07WindowPlan) { p.DecisionAt = p.EndAt.Add(-time.Nanosecond) }},
		{"zero max age", func(p *JLM07WindowPlan) { p.MaxAge = 0 }},
		{"unknown scale", func(p *JLM07WindowPlan) { p.Scale = JLM07Scale("UNKNOWN") }},
		{"duplicate roster", func(p *JLM07WindowPlan) { p.Expected[1].ID = p.Expected[0].ID }},
		{"overlap", func(p *JLM07WindowPlan) { p.Expected[1].BarStartAt = p.Expected[0].BarStartAt }},
		{"bar endpoint mismatch", func(p *JLM07WindowPlan) { p.EndAt = p.EndAt.Add(time.Nanosecond) }},
		{"roster order", func(p *JLM07WindowPlan) { p.Expected[0], p.Expected[1] = p.Expected[1], p.Expected[0] }},
		{"window duration overflow", func(p *JLM07WindowPlan) {
			p.Expected = nil
			p.EndAt = p.StartAt.Add(time.Duration(math.MaxInt64)).Add(time.Nanosecond)
			p.DecisionAt = p.EndAt
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := jlm07BarPlan("clock", []time.Duration{time.Hour, time.Hour}, nil)
			tc.mut(&p)
			if h, err := JLM07PlanSHA(p); err == nil || h != "" {
				t.Fatalf("invalid plan accepted: %q %v", h, err)
			}
		})
	}
	p := jlm07EventPlan("event", JLM07EventCount, time.Hour)
	if _, err := JLM07PlanSHA(p); err == nil {
		t.Fatal("half-open event window admitted endpoint")
	}
	p = jlm07EventPlan("event", JLM07WallClock, 0)
	p.Expected[0].BarStartAt = time.Time{}.In(time.FixedZone("bad", 3600))
	if _, err := JLM07PlanSHA(p); err == nil {
		t.Fatal("noncanonical absent bar start accepted")
	}
	p.Expected[0].BarStartAt = p.StartAt
	if _, err := JLM07PlanSHA(p); err == nil {
		t.Fatal("instantaneous event masqueraded as a bar")
	}
	for _, p := range []JLM07WindowPlan{
		jlm07BarPlan("empty", nil, nil),
		jlm07EventPlan("empty-event", JLM07EventCount),
	} {
		x := jlm07Audit(t, p, nil)
		if x.DecisionStatus != JLM07Unknown || x.ReviewStatus != JLM07Unknown ||
			x.RosterSpanKnown || x.VisibleSpanKnown || len(x.Visible) != 0 || x.Elapsed <= 0 {
			t.Fatalf("empty roster treated as complete: %+v", x)
		}
	}
	p = jlm07EventPlan("bounded", JLM07EventCount, 0)
	h := jlm07PlanHash(t, p)
	if _, err := JLM07AuditWindow(p, "bad-binding", nil); err == nil {
		t.Fatal("wrong frozen-plan binding accepted")
	}
	if _, err := JLM07AuditWindow(p, h, make([]JLM07Observation, JLM07MaxRows+1)); err == nil {
		t.Fatal("unbounded row input accepted")
	}
	p.Expected = make([]JLM07ExpectedSample, JLM07MaxSamples+1)
	if _, err := JLM07PlanSHA(p); err == nil {
		t.Fatal("unbounded roster accepted")
	}
}

func TestJLM07DirectionWindowsOptionalAndFrozen(t *testing.T) {
	p := jlm07BarPlan("bull", []time.Duration{time.Hour}, nil)
	h := jlm07PlanHash(t, p)
	rows := jlm07Rows(p)
	partial, err := JLM07CompareWindows("one-sided", &p, h, rows, nil, "", nil)
	if err != nil || partial.Bull == nil || partial.Bear != nil || partial.ElapsedComparable || partial.DecisionStatus != JLM07Unknown {
		t.Fatalf("missing direction imputed: %+v %v", partial, err)
	}
	if _, err := JLM07CompareWindows("bad", &p, h, rows, nil, h, rows); err == nil {
		t.Fatal("rows supplied for absent direction accepted")
	}
	for _, tc := range []func(*JLM07WindowPlan){
		func(b *JLM07WindowPlan) { b.WindowID = p.WindowID },
		func(b *JLM07WindowPlan) { b.Symbol = "ETHUSDT" },
		func(b *JLM07WindowPlan) { b.DataID = "other" },
		func(b *JLM07WindowPlan) { b.DecisionAt = b.DecisionAt.Add(time.Second) },
	} {
		b := jlm07BarPlan("bear", []time.Duration{time.Hour}, nil)
		tc(&b)
		if _, err := JLM07CompareWindows("bad", &p, h, rows, &b, jlm07PlanHash(t, b), jlm07Rows(b)); err == nil {
			t.Fatal("incomparable identity/cutoff accepted")
		}
	}
	before := append([]JLM07ExpectedSample(nil), p.Expected...)
	beforeRows := append([]JLM07Observation(nil), rows...)
	first := jlm07Audit(t, p, rows)
	for i := 0; i < 20; i++ {
		next := jlm07Audit(t, p, rows)
		if !reflect.DeepEqual(first, next) {
			t.Fatal("nondeterministic result")
		}
		next.Slots[0].Expected.ID = "changed"
		next.Visible[0].SampleID = "changed"
	}
	if !reflect.DeepEqual(p.Expected, before) || !reflect.DeepEqual(rows, beforeRows) {
		t.Fatal("caller-owned data mutated or aliased")
	}
}

func TestJLM07ReferenceVariableIntervals(t *testing.T) {
	// Independent integer-duration sum: no assumed regular frame.
	for n := 1; n <= 128; n++ {
		count := n%7 + 1
		widths := make([]time.Duration, count)
		gaps := make([]time.Duration, count-1)
		var widthSum, gapSum time.Duration
		for i := range widths {
			widths[i] = time.Duration((n+i*3)%11+1) * time.Minute
			widthSum += widths[i]
			if i < len(gaps) {
				gaps[i] = time.Duration((n+i*5)%6) * time.Minute
				gapSum += gaps[i]
			}
		}
		p := jlm07BarPlan("reference", widths, gaps)
		r := jlm07Audit(t, p, jlm07Rows(p))
		if r.Elapsed != widthSum+gapSum || r.RosterSpan != widthSum+gapSum ||
			r.ExpectedBarTime != widthSum || r.VisibleBarTime != widthSum ||
			r.VisibleBars != count || r.DecisionStatus != JLM07Complete {
			t.Fatalf("reference case %d failed: %+v", n, r)
		}
	}
}
