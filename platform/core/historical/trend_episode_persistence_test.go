package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func t324EpFixture() T324EpisodePlan {
	t := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return T324EpisodePlan{Schema: T324EpisodeSchema, ID: "p", FrozenAt: t.Add(-time.Hour), Cutoff: t.Add(10 * 24 * time.Hour), TerminalReasons: []string{"declared.invalidated", "declared.finished"}}
}
func t324EpPrice(x float64) *float64 { return &x }
func t324EpEpisode(p *T324EpisodePlan, id string, d JLM04Direction, left, end bool, prices []float64, step time.Duration) []T324EpisodePoint {
	e := T324EpisodeSpec{ID: id, Symbol: "BTC", Timeframe: "fixture", DataID: id + ".data", DefinitionID: "frozen.definition", Direction: d, StartAt: p.FrozenAt.Add(time.Hour), Step: step, ExpectedPoints: len(prices), LeftCensored: left}
	p.Episodes = append(p.Episodes, e)
	x := make([]T324EpisodePoint, len(prices))
	for i, v := range prices {
		at := e.StartAt.Add(time.Duration(i) * step)
		x[i] = T324EpisodePoint{PlanID: p.ID, EpisodeID: id, DataID: e.DataID, EventAt: at, ObservedAt: at, AvailableAt: at, Price: t324EpPrice(v), Confirmed: i == 0 && !left}
		if i == len(prices)-1 && end {
			x[i].TerminalReason = "declared.finished"
		}
	}
	return x
}
func t324EpClose(t *testing.T, v JLM04Value, w float64) {
	t.Helper()
	if !v.Known || math.IsNaN(v.Value) || math.IsInf(v.Value, 0) || math.Abs(v.Value-w) > 1e-12*math.Max(1, math.Abs(w)) {
		t.Fatalf("got %v want %.17g", v, w)
	}
}
func TestT324EpisodePersistenceReference(t *testing.T) {
	p := t324EpFixture()
	x := t324EpEpisode(&p, "u", JLM04Up, false, true, []float64{100, 120, 90, 108, 120}, time.Minute)
	y := t324EpEpisode(&p, "d", JLM04Down, false, true, []float64{100, 80, 90, 85, 80}, time.Hour)
	rows := append(x, y...)
	r, e := T324AuditEpisodePersistence(p, rows)
	if e != nil || r.CompleteEnds != 2 || r.CompletePaths != 2 || r.RightCensored+r.LeftCensored != 0 || r.DurationSeconds.Known != 2 {
		t.Fatal(r, e)
	}
	a, b := r.Episodes[0], r.Episodes[1]
	if !a.Elapsed.Known || a.Elapsed.Value != 4*time.Minute || a.ObservedBars != 4 || a.DueBars != 4 || !a.TimeUnderWater.Known || a.TimeUnderWater.Value != 3*time.Minute || a.RecoveryCensored || a.TerminalReason != "declared.finished" {
		t.Fatal(a)
	}
	t324EpClose(t, a.ObservedCloseMFE, .2)
	t324EpClose(t, a.ObservedCloseMAE, .1)
	t324EpClose(t, a.MaxAdverseLog, math.Log(120.0/90))
	t324EpClose(t, a.RecoveryFromWorstSeconds, 120)
	if !b.Elapsed.Known || b.Elapsed.Value != 4*time.Hour || b.ObservedBars != 4 || b.TimeUnderWater.Value != 3*time.Hour {
		t.Fatal(b)
	}
	t324EpClose(t, b.ObservedCloseMFE, .2)
	t324EpClose(t, b.ObservedCloseMAE, 0)
	t324EpClose(t, b.MaxAdverseLog, math.Log(90.0/80))
	t324EpClose(t, b.RecoveryFromWorstSeconds, 7200)
	t324EpClose(t, r.DurationSeconds.Median, (240+14400)/2.0)
	again, e := T324AuditEpisodePersistence(p, rows)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal("not reproducible")
	}
}
func TestT324EpisodeCensorAndMissing(t *testing.T) {
	p := t324EpFixture()
	a := t324EpEpisode(&p, "right", JLM04Up, false, false, []float64{100, 120, 90, 80}, time.Minute)
	b := t324EpEpisode(&p, "left", JLM04Down, true, true, []float64{100, 80, 90, 80}, time.Hour)
	c := t324EpEpisode(&p, "gap", JLM04Up, false, true, []float64{100, 110, 120}, time.Minute)
	d := t324EpEpisode(&p, "unknown", JLM04Up, false, false, []float64{100, 120}, time.Minute)
	c[1].Price = nil
	rows := append(append(a, b...), c...)
	r, e := T324AuditEpisodePersistence(p, rows)
	if e != nil {
		t.Fatal(e)
	}
	x, y, z, u := r.Episodes[0], r.Episodes[1], r.Episodes[2], r.Episodes[3]
	if !x.RightCensored || x.TerminalAt != nil || x.Elapsed.Known || !x.ObservedSpan.Known || !x.RecoveryCensored || x.RecoveryFromWorstSeconds.Known {
		t.Fatal(x)
	}
	if !y.LeftCensored || y.RightCensored || y.Elapsed.Known || y.ObservedCloseMFE.Known || !y.MaxAdverseLog.Known || !y.EndObserved {
		t.Fatal(y)
	}
	if z.PathComplete || z.MissingPrices != 1 || z.ObservedBars != 0 || z.MaxAdverseLog.Known || !z.Elapsed.Known || z.Elapsed.Value != 2*time.Minute {
		t.Fatal(z)
	}
	if u.RightCensored || u.ObservedSpan.Known || u.Elapsed.Known || u.MaxAdverseLog.Known || u.MissingRows != len(d) {
		t.Fatal(u)
	}
	if r.LeftCensored != 1 || r.RightCensored != 1 || r.DurationSeconds.Expected != 4 || r.DurationSeconds.Known != 1 {
		t.Fatal(r)
	}
}
func TestT324EpisodePITInvariant(t *testing.T) {
	p := t324EpFixture()
	rows := t324EpEpisode(&p, "e", JLM04Up, false, true, []float64{1, 2, 4}, time.Minute)
	p.Cutoff = rows[1].EventAt
	want, e := T324AuditEpisodePersistence(p, rows[:2])
	if e != nil {
		t.Fatal(e)
	}
	future := rows[1]
	future.AvailableAt = p.Cutoff.Add(time.Second)
	future.Price = t324EpPrice(math.NaN())
	unknown := future
	unknown.EpisodeID = "future-only"
	for _, x := range [][]T324EpisodePoint{rows, append(append([]T324EpisodePoint(nil), rows...), future), {rows[0], future, rows[1], unknown}} {
		got, e := T324AuditEpisodePersistence(p, x)
		if e != nil || !reflect.DeepEqual(want, got) {
			t.Fatal("late evidence changed as-of", got, e)
		}
	}
	if !want.Episodes[0].RightCensored || want.Episodes[0].TerminalAt != nil || want.Episodes[0].NotDuePoints != 1 {
		t.Fatal(want)
	}
	bad := rows[1]
	bad.EventAt = p.Cutoff.Add(time.Second)
	bad.AvailableAt = p.Cutoff
	if r, e := T324AuditEpisodePersistence(p, []T324EpisodePoint{bad}); e == nil || r.Status != "INVALID" {
		t.Fatal("visible clock contradiction", r, e)
	}
}
func TestT324EpisodeInvalidAndNoSamples(t *testing.T) {
	p := t324EpFixture()
	r, e := T324AuditEpisodePersistence(p, nil)
	if e != nil || r.Status != "UNKNOWN_NO_EFFECTIVE_EPISODES" || r.DurationSeconds.Mean.Known {
		t.Fatal(r, e)
	}
	x := t324EpEpisode(&p, "e", JLM04Up, false, true, []float64{1, 2, 4}, time.Minute)
	for _, mut := range []func([]T324EpisodePoint){func(x []T324EpisodePoint) { x[1] = x[0] }, func(x []T324EpisodePoint) { x[1].Price = t324EpPrice(math.Inf(1)) }, func(x []T324EpisodePoint) { x[1].AvailableAt = x[0].EventAt }, func(x []T324EpisodePoint) { x[1].Confirmed = true }, func(x []T324EpisodePoint) { x[1].TerminalReason = "unregistered" }, func(x []T324EpisodePoint) { x[1].TerminalReason = "declared.finished" }} {
		y := append([]T324EpisodePoint(nil), x...)
		mut(y)
		if r, e := T324AuditEpisodePersistence(p, y); e == nil || r.Status != "INVALID" {
			t.Fatal(r, e)
		}
	}
	dup := p.Episodes[0]
	dup.ID = "alias"
	dup.Direction = JLM04Down
	p.Episodes = append(p.Episodes, dup)
	if r, e := T324AuditEpisodePersistence(p, nil); e == nil || r.Status != "INVALID" {
		t.Fatal("duplicate footprint accepted", r, e)
	}
}
func TestT324EpisodeExtremeLongAndUnrepresentable(t *testing.T) {
	p := t324EpFixture()
	p.Cutoff = p.FrozenAt.Add(200 * 24 * time.Hour)
	x := t324EpEpisode(&p, "long", JLM04Up, false, true, []float64{math.SmallestNonzeroFloat64, math.MaxFloat64, 1}, 30*24*time.Hour)
	r, e := T324AuditEpisodePersistence(p, x)
	if e != nil || !r.Episodes[0].Elapsed.Known || r.Episodes[0].Elapsed.Value != 60*24*time.Hour || r.Episodes[0].ObservedCloseMFE.Known || !r.Episodes[0].MaxAdverseLog.Known || math.IsInf(r.Episodes[0].MaxAdverseLog.Value, 0) {
		t.Fatal(r, e)
	}
}

func TestT324EpisodeConfirmationUnavailableAtEnd(t *testing.T) {
	p := t324EpFixture()
	x := t324EpEpisode(&p, "e", JLM04Up, false, true, []float64{1, 2, 4}, time.Minute)
	x[0].AvailableAt = x[2].EventAt.Add(time.Second)
	r, e := T324AuditEpisodePersistence(p, x)
	if e != nil || r.ObservedEnds != 1 || r.CompleteEnds != 0 || r.Episodes[0].Elapsed.Known || r.Episodes[0].Status != "UNKNOWN_CONFIRMATION_AVAILABILITY" || !r.Episodes[0].ConfirmationAvailableAt.Equal(x[0].AvailableAt) || !r.Episodes[0].TerminalObservedAt.Equal(x[2].ObservedAt) {
		t.Fatal(r, e)
	}
}

func TestT324EpisodeUnconfirmedPricePathNotPooled(t *testing.T) {
	p := t324EpFixture()
	a := t324EpEpisode(&p, "absent", JLM04Up, false, true, []float64{100, 120, 90, 120}, time.Minute)
	b := t324EpEpisode(&p, "late", JLM04Up, false, true, []float64{100, 120, 90, 120}, time.Minute)
	c := t324EpEpisode(&p, "left", JLM04Up, true, true, []float64{100, 120, 90, 120}, time.Minute)
	a[0].Confirmed = false
	b[0].AvailableAt = b[3].EventAt.Add(time.Second)
	rows := append(append(a, b...), c...)
	r, err := T324AuditEpisodePersistence(p, rows)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range r.Episodes[:2] {
		if x.PathComplete || x.Elapsed.Known || x.ObservedCloseMFE.Known || x.ObservedCloseMAE.Known || x.MaxAdverseLog.Known || x.TimeUnderWater.Known || x.RecoveryFromWorstSeconds.Known || x.RecoveryCensored || x.MissingPrices != 0 || !x.ObservedSpan.Known || x.ObservedBars != 3 {
			t.Fatal("unconfirmed prices treated as trend path or lost raw coverage", x)
		}
	}
	left := r.Episodes[2]
	if !left.LeftCensored || !left.PathComplete || left.Elapsed.Known || left.ObservedCloseMFE.Known || left.ObservedCloseMAE.Known || !left.MaxAdverseLog.Known || !left.TimeUnderWater.Known || !left.RecoveryFromWorstSeconds.Known {
		t.Fatal("left-censored path semantics", left)
	}
	if r.Expected != 3 || r.MissingConfirmation != 2 || r.CompletePaths != 1 || r.MaxAdverseLog.Expected != 3 || r.MaxAdverseLog.Known != 1 || r.UnderWaterSeconds.Known != 1 || r.RecoverySeconds.Known != 1 || r.ObservedSpanSeconds.Known != 3 || r.ObservedBars.Known != 3 || r.ObservedCloseMFE.Known != 0 || r.ObservedCloseMAE.Known != 0 {
		t.Fatal("denominator leakage", r)
	}
}
