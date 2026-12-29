package historical

import (
	"math"
	"reflect"
	"testing"
	"time"
)

func jlm04Fixture() JLM04Plan {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return JLM04Plan{Schema: JLM04Schema, ID: "plan", JumpClassifierID: "frozen.fixture.flags", FrozenAt: start.Add(-time.Hour), Cutoff: start.Add(time.Hour)}
}
func jlm04Episode(p *JLM04Plan, id, group string, d JLM04Direction, prices []float64, step time.Duration) []JLM04Point {
	e := JLM04EpisodeSpec{ID: id, Symbol: "BTC", Timeframe: "fixture", DataID: id + ".data", VolatilityBand: "v1", MatchStratum: "frozen", MatchGroup: group, Direction: d, StartAt: p.FrozenAt.Add(time.Hour), Step: step, ExpectedPoints: len(prices)}
	p.Episodes = append(p.Episodes, e)
	r := make([]JLM04Point, len(prices))
	for i, x := range prices {
		t := e.StartAt.Add(time.Duration(i) * step)
		r[i] = JLM04Point{PlanID: p.ID, EpisodeID: id, DataID: e.DataID, EventAt: t, AvailableAt: t, Known: true, Price: x, JumpKnown: i > 0, Jump: i == 2}
	}
	return r
}
func jlm04Close(t *testing.T, x JLM04Value, w float64) {
	t.Helper()
	if !x.Known || math.Abs(x.Value-w) > 1e-12*math.Max(1, math.Abs(w)) {
		t.Fatalf("got %v want %.17g", x, w)
	}
}
func TestJLM04SymmetricReference(t *testing.T) {
	p := jlm04Fixture()
	a := jlm04Episode(&p, "u", "g", JLM04Up, []float64{1, 2, 1, 2, 4}, time.Second)
	b := jlm04Episode(&p, "d", "g", JLM04Down, []float64{4, 2, 4, 2, 1}, time.Second)
	rows := append(a, b...)
	copyRows := append([]JLM04Point(nil), rows...)
	r, e := JLM04Audit(p, rows)
	if e != nil || r.MatchedPairs != 1 || r.Complete != 2 || r.UnmatchedUp+r.UnmatchedDown != 0 || r.PlanID != p.ID || r.JumpClassifierID != p.JumpClassifierID || !r.Cutoff.Equal(p.Cutoff) {
		t.Fatal(r, e)
	}
	u, d := r.Episodes[0].Metrics, r.Episodes[1].Metrics
	jlm04Close(t, u.DurationSeconds, 4)
	jlm04Close(t, u.NetLogDisplacement, math.Log(4))
	jlm04Close(t, d.NetLogDisplacement, -math.Log(4))
	jlm04Close(t, u.LogSpeedPerSecond, math.Log(4)/4)
	jlm04Close(t, d.LogSpeedPerSecond, -math.Log(4)/4)
	jlm04Close(t, u.AccelerationProxy, 0)
	jlm04Close(t, d.AccelerationProxy, 0)
	jlm04Close(t, u.MaxAdverseLog, math.Ln2)
	jlm04Close(t, d.MaxAdverseLog, math.Ln2)
	jlm04Close(t, u.AdversePeakToTroughSeconds, 1)
	jlm04Close(t, d.RecoverySeconds, 1)
	jlm04Close(t, u.RecoverySeconds, 1)
	jlm04Close(t, u.JumpFrequency, .25)
	jlm04Close(t, r.MatchedDown.NetLogDisplacement.Median, -math.Log(4))
	again, e := JLM04Audit(p, rows)
	if e != nil || !reflect.DeepEqual(r, again) || !reflect.DeepEqual(rows, copyRows) {
		t.Fatal("determinism/input mutation")
	}
}
func TestJLM04AsymmetryNotAssumed(t *testing.T) {
	for _, slowUp := range []bool{true, false} {
		p := jlm04Fixture()
		u, d := []float64{1, 2, 4}, []float64{4, 2, 1, 0.5, 0.25}
		if slowUp {
			u, d = []float64{1, 2, 4, 8, 16}, []float64{4, 2, 1}
		}
		rows := append(jlm04Episode(&p, "u", "g", JLM04Up, u, time.Second), jlm04Episode(&p, "d", "g", JLM04Down, d, time.Second)...)
		r, e := JLM04Audit(p, rows)
		if e != nil || r.MatchedPairs != 1 {
			t.Fatal(r, e)
		}
		if (r.Up.DurationSeconds.Mean.Value > r.Down.DurationSeconds.Mean.Value) != slowUp {
			t.Fatal("directional duration mirrored")
		}
	}
}
func TestJLM04CoverageAndMatching(t *testing.T) {
	p := jlm04Fixture()
	r, e := JLM04Audit(p, nil)
	if e != nil || r.Status != "UNKNOWN_NO_MATCHED_EPISODES" || r.Up.DurationSeconds.Mean.Known {
		t.Fatal(r, e)
	}
	a := jlm04Episode(&p, "u", "g", JLM04Up, []float64{1, 2, 4}, time.Second)
	b := jlm04Episode(&p, "d", "g", JLM04Down, []float64{4, 2, 1}, time.Second)
	p.Episodes[1].VolatilityBand = "other"
	r, e = JLM04Audit(p, append(a, b...))
	if e != nil || r.MatchedPairs != 0 || r.UnmatchedUp != 1 || r.UnmatchedDown != 1 || r.Matches[0].Status != "UNMATCHED_STRATUM" {
		t.Fatal(r, e)
	}
	p.Episodes[1].VolatilityBand = "v1"
	r, e = JLM04Audit(p, append(a, b[:1]...))
	if e != nil || r.Complete != 1 || r.Unknown != 1 || r.Episodes[1].MissingPoints != 2 || r.MatchedPairs != 0 || r.Down.DurationSeconds.Known != 0 {
		t.Fatal(r, e)
	}
	p.Episodes = p.Episodes[:1]
	r, e = JLM04Audit(p, a)
	if e != nil || r.Complete != 1 || r.UnmatchedUp != 1 || r.Down.Episodes != 0 {
		t.Fatal(r, e)
	}
	a[1].AvailableAt = p.Cutoff.Add(time.Second)
	r, e = JLM04Audit(p, a)
	if e != nil || r.Complete != 0 || r.Episodes[0].LatePoints != 1 || r.Episodes[0].Metrics.NetLogDisplacement.Known {
		t.Fatal(r, e)
	}
	a[1].Price = math.NaN()
	again, e := JLM04Audit(p, a)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal("late payload influenced as-of result", again, e)
	}
}
func TestJLM04ExtremeAndCensored(t *testing.T) {
	p := jlm04Fixture()
	rows := jlm04Episode(&p, "u", "g", JLM04Up, []float64{math.SmallestNonzeroFloat64, math.MaxFloat64, 1, 2}, time.Second)
	r, e := JLM04Audit(p, rows)
	if e != nil || r.Complete != 1 {
		t.Fatal(r, e)
	}
	m := r.Episodes[0].Metrics
	if !m.RecoveryCensored || m.RecoverySeconds.Known || !m.MaxAdverseLog.Known || math.IsInf(m.MaxAdverseLog.Value, 0) || m.JumpFrequency.Value != 1.0/3 {
		t.Fatal(m)
	}
	rows[2].JumpKnown = false
	rows[2].Jump = false
	r, e = JLM04Audit(p, rows)
	if e != nil || r.Episodes[0].Metrics.JumpFrequency.Known || r.Episodes[0].Metrics.JumpKnownIntervals != 2 {
		t.Fatal(r, e)
	}
	rows[1].Price = math.Inf(1)
	if q, e := JLM04Audit(p, rows); e == nil || q.Status != "INVALID" {
		t.Fatal(q, e)
	}
}
func TestJLM04InvalidAndCutoff(t *testing.T) {
	p := jlm04Fixture()
	rows := jlm04Episode(&p, "u", "g", JLM04Up, []float64{1, 2, 4}, time.Second)
	for _, mut := range []func([]JLM04Point){func(x []JLM04Point) { x[1] = x[0] }, func(x []JLM04Point) { x[1].EventAt = x[0].EventAt.Add(time.Millisecond) }, func(x []JLM04Point) { x[1].DataID = "other" }, func(x []JLM04Point) { x[1].AvailableAt = x[0].EventAt }, func(x []JLM04Point) { x[1].Price = math.NaN() }} {
		x := append([]JLM04Point(nil), rows...)
		mut(x)
		if r, e := JLM04Audit(p, x); e == nil || r.Status != "INVALID" {
			t.Fatal(r, e)
		}
	}
	p.Cutoff = rows[1].EventAt
	r, e := JLM04Audit(p, rows)
	if e != nil || r.Complete != 0 || r.Episodes[0].NotDuePoints != 1 {
		t.Fatal(r, e)
	}
}
func TestJLM04DistributionReference(t *testing.T) {
	d := jlm04Distribution([]float64{4, 1, 3, 2}, 5)
	if d.Known != 4 || d.Expected != 5 {
		t.Fatal(d)
	}
	jlm04Close(t, d.Mean, 2.5)
	jlm04Close(t, d.Median, 2.5)
	jlm04Close(t, d.P25, 1.75)
	jlm04Close(t, d.P75, 3.25)
}
