package historical

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
	"time"
)

func rheoFlowPoolFixture() (RHEOFlowPoolConfig, []RHEOFlowPoolRow) {
	day := 24 * time.Hour
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	spec := func(unit string) RHEOFlowPoolSpec {
		return RHEOFlowPoolSpec{Source: "synthetic", Asset: "BTC", Venue: "v", Universe: "u", Unit: unit, Version: "v1", DatasetSHA256: strings.Repeat("a", 64), RightsID: "synthetic-only", MaxAge: 2 * day}
	}
	usd, p := spec("USD"), spec("LOG_RETURN")
	turn := usd
	turn.Window = 7 * day
	depth := usd
	depth.DepthBPS = 10
	c := RHEOFlowPoolConfig{Flow: usd, AUM: usd, MarketCap: usd, Turnover: turn, Depth: depth, PriorReturn: p, Outcome: p, Start: start, ValidationStart: start.Add(24 * day), Split: start.Add(40 * day), End: start.Add(80 * day), IncludeDepth: true, Synthetic: true, Ridge: 0.000001, Horizon: day, DecisionStep: day, LabelLag: day, BlockDuration: 7 * day, Calendar: "SYNTHETIC_SESSIONS"}
	for i := -2; i < 79; i++ {
		close := start.Add(time.Duration(i) * day)
		c.Sessions = append(c.Sessions, RHEOFlowPoolSession{ID: fmt.Sprint(i), Open: close.Add(-6 * time.Hour), Close: close})
	}
	var rows []RHEOFlowPoolRow
	for i := 0; i < 80; i++ {
		cut := start.Add(time.Duration(i) * day)
		v := func(s RHEOFlowPoolSpec, x float64) RHEOFlowPoolValue {
			return RHEOFlowPoolValue{Spec: s, EventAt: cut.Add(-day), AvailableAt: cut, Value: x, Present: true, Synthetic: true}
		}
		flow := float64(i%5-2) * 1e9
		pool := float64(i%7+1) * 1e9
		outcome := v(p, 0.05*flow/pool)
		outcome.WindowStart = cut.Add(day)
		outcome.EventAt = cut.Add(2 * day)
		outcome.AvailableAt = outcome.EventAt
		tr := v(turn, 10e9)
		tr.WindowStart = tr.EventAt.Add(-turn.Window)
		f, a, past := v(usd, flow), v(usd, pool), v(p, 0)
		f.SessionID = fmt.Sprint(i - 1)
		a.SessionID = fmt.Sprint(i - 2)
		a.EventAt = cut.Add(-2 * day)
		past.WindowStart = past.EventAt.Add(-day)
		rows = append(rows, RHEOFlowPoolRow{Cutoff: cut, Flow: f, AUM: a, MarketCap: v(usd, 20e9), Turnover: tr, Depth: v(depth, 1e9), PriorReturn: past, Outcome: outcome})
	}
	return c, rows
}
func TestRHEOFlowPoolRatios(t *testing.T) {
	for _, v := range []struct{ f, p, w float64 }{{1, 1, 1}, {1, 100, .01}, {100, 10000, .01}, {-1, 100, -.01}, {0, 10, 0}} {
		g, ok := RHEOFlowPoolRatio(v.f, v.p)
		if !ok || g != v.w {
			t.Fatalf("%v got %v %v", v, g, ok)
		}
	}
	for _, v := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, ok := RHEOFlowPoolRatio(1, v); ok {
			t.Fatal(v)
		}
	}
}
func rheoFlowPoolMetric(t *testing.T, r RHEOFlowPoolResult, name string) RHEOFlowPoolMetrics {
	t.Helper()
	for _, m := range r.Models {
		if m.Model == name {
			return m
		}
	}
	t.Fatalf("missing %s (%+v)", name, r)
	return RHEOFlowPoolMetrics{}
}
func TestRHEOFlowPoolRecoveryAndIsolation(t *testing.T) {
	c, rows := rheoFlowPoolFixture()
	r, e := RunRHEOFlowPool(c, rows)
	if e != nil || r.Status != "SYNTHETIC_COMPARISON_ONLY" || r.TrainN != 22 || r.ValidationN != 14 || r.TestN != 38 || r.Excluded["purge:crossing_label"] != 6 {
		t.Fatalf("%+v %v", r, e)
	}
	a := rheoFlowPoolMetric(t, r, "M2a")
	raw := rheoFlowPoolMetric(t, r, "M1")
	if a.R2 < .999999 || raw.R2 > .8 || math.Abs(a.Coefficients[1]/a.Scales[0]-.05) > 1e-6 {
		t.Fatalf("a=%+v raw=%+v", a, raw)
	}
	for i := 40; i < len(rows); i++ {
		rows[i].Outcome.Value = -rows[i].Outcome.Value
		rows[i].AUM.Value *= 2
	}
	r2, e := RunRHEOFlowPool(c, rows)
	if e != nil {
		t.Fatal(e)
	}
	b := rheoFlowPoolMetric(t, r2, "M2a")
	if b.Coefficients[1] != a.Coefficients[1] || b.Centers[0] != a.Centers[0] || b.Scales[0] != a.Scales[0] || !b.R2Known || b.R2 >= 0 {
		t.Fatalf("train leakage or lost negative R2: %+v", b)
	}
}
func TestRHEOFlowPoolMissingAndPurge(t *testing.T) {
	c, rows := rheoFlowPoolFixture()
	rows[0].AUM.Present = false
	rows[1].AUM.AvailableAt = rows[1].Cutoff.Add(time.Second)
	rows[2].AUM.Value = 0
	rows[3].MarketCap.Value = math.NaN()
	rows[4].Depth.Value = math.Inf(1)
	rows[5].AUM.Spec.Universe = "different"
	rows[6].Turnover.EventAt = rows[6].Cutoff
	rows[7].AUM.EventAt = rows[7].Cutoff.Add(-3 * 24 * time.Hour)
	rows[8].AUM.EventAt = rows[8].Cutoff
	rows[9].Turnover.WindowStart = rows[9].Cutoff
	rows[10].Outcome.AvailableAt = c.Split
	rows[11].Flow.Synthetic = false
	rows[12].Outcome.EventAt = rows[12].Cutoff
	r, e := RunRHEOFlowPool(c, rows)
	if e != nil {
		t.Fatal(e)
	}
	for _, k := range []string{"aum:missing", "aum:late", "aum:numeric", "market_cap:numeric", "depth:numeric", "aum:scope", "turnover:not_prior", "aum:stale", "aum:not_prior", "turnover:window", "purge:late_label", "flow:not_synthetic", "outcome:invalid"} {
		if r.Excluded[k] != 1 {
			t.Fatalf("%s %+v", k, r.Excluded)
		}
	}
	for _, m := range r.Models {
		if m.TrainN != 9 || m.TestN != 38 {
			t.Fatalf("cohort mismatch %+v", m)
		}
	}
}
func TestRHEOFlowPoolNullAndEqual(t *testing.T) {
	c, rows := rheoFlowPoolFixture()
	for i := range rows {
		rows[i].Outcome.Value = 0
		rows[i].AUM.Value = 1e9
	}
	r, e := RunRHEOFlowPool(c, rows)
	if e != nil {
		t.Fatal(e)
	}
	for _, m := range r.Models {
		if m.R2Known || m.SignKnown || m.RMSE != 0 {
			t.Fatalf("null false result %+v", m)
		}
	}
	for i := range rows {
		rows[i].Outcome.Value = .05 * rows[i].Flow.Value / 1e9
	}
	r, e = RunRHEOFlowPool(c, rows)
	if e != nil {
		t.Fatal(e)
	}
	a, b := rheoFlowPoolMetric(t, r, "M1"), rheoFlowPoolMetric(t, r, "M2a")
	if a.RMSE != b.RMSE || a.R2 != b.R2 {
		t.Fatalf("artificial advantage %+v %+v", a, b)
	}
	c.Synthetic = false
	r, e = RunRHEOFlowPool(c, rows)
	if e != nil || r.Status != "HOLD" || len(r.Models) != 0 {
		t.Fatalf("real gate %+v %v", r, e)
	}
}
func TestRHEOFlowPoolProtocolAndDepth(t *testing.T) {
	c, rows := rheoFlowPoolFixture()
	rows[0].Depth.Present = false
	c.IncludeDepth = false
	r, e := RunRHEOFlowPool(c, rows)
	if e != nil || len(r.Models) != 8 || r.TrainN != 22 {
		t.Fatalf("%+v %v", r, e)
	}
	c.AUM.Universe = "other"
	if _, e := RunRHEOFlowPool(c, rows); e == nil {
		t.Fatal("scope mismatch")
	}
	c, rows = rheoFlowPoolFixture()
	rows[1].Cutoff = rows[0].Cutoff
	if _, e := RunRHEOFlowPool(c, rows); e == nil {
		t.Fatal("duplicate cutoff")
	}
}

func TestRHEOFlowPoolFrozenHorizons(t *testing.T) {
	for _, h := range []time.Duration{time.Hour, 4 * time.Hour, 24 * time.Hour, 7 * 24 * time.Hour} {
		c, rows := rheoFlowPoolFixture()
		c.Horizon = h
		c.LabelLag = time.Hour
		for i := range rows {
			rows[i].Outcome.WindowStart = rows[i].Cutoff.Add(c.LabelLag)
			rows[i].Outcome.EventAt = rows[i].Outcome.WindowStart.Add(h)
			rows[i].Outcome.AvailableAt = rows[i].Outcome.EventAt
		}
		r, e := RunRHEOFlowPool(c, rows)
		if e != nil || len(r.Models) == 0 {
			t.Fatalf("%v %+v %v", h, r, e)
		}
		// At a 24h decision cadence, strict split/end exclusion leaves floor((lag+h)/day) rows
		// excluded on each side. Independent integer arithmetic verifies exact cohort.
		lost := int((h + c.LabelLag) / (24 * time.Hour))
		if r.TrainN != 24-lost || r.ValidationN != 16-lost || r.TestN != 40-lost {
			t.Fatalf("%v %+v", h, r.Excluded)
		}
		m := rheoFlowPoolMetric(t, r, "M2a")
		if m.InferentialUncertaintyKnown || (h > 24*time.Hour && m.BlockSensitivityKnown) {
			t.Fatalf("overlap or unjustified inference %+v", m)
		}
		rows[0].Outcome.WindowStart = rows[0].Cutoff
		r, e = RunRHEOFlowPool(c, rows)
		if e != nil || r.Excluded["outcome:invalid"] != 1 {
			t.Fatalf("future label anchor %+v %v", r, e)
		}
	}
}
func TestRHEOFlowPoolSessionCalendar(t *testing.T) {
	c, rows := rheoFlowPoolFixture()
	// NY weekday sessions on either side of US spring DST: 14:30/21:00 UTC
	// then 13:30/20:00 UTC. Explicitly supplied calendar, not inferred holidays.
	c.Calendar = "ETF_NY"
	c.Sessions = []RHEOFlowPoolSession{
		{"2020-03-06", time.Date(2020, 3, 6, 14, 30, 0, 0, time.UTC), time.Date(2020, 3, 6, 21, 0, 0, 0, time.UTC)},
		{"2020-03-09", time.Date(2020, 3, 9, 13, 30, 0, 0, time.UTC), time.Date(2020, 3, 9, 20, 0, 0, 0, time.UTC)},
	}
	if _, e := rheoFlowPoolSessionIndex(c); e != nil {
		t.Fatal(e)
	}
	c.Sessions[1].Open = c.Sessions[1].Open.Add(time.Hour)
	if _, e := rheoFlowPoolSessionIndex(c); e == nil {
		t.Fatal("wrong DST session accepted")
	}
	c, rows = rheoFlowPoolFixture()
	rows[0].Flow.SessionID = "unknown"
	rows[1].AUM.SessionID = "0"
	rows[2].Flow.AvailableAt = rows[2].Cutoff.Add(time.Minute)
	r, e := RunRHEOFlowPool(c, rows)
	if e != nil || r.Excluded["etf:session_scope"] != 2 || r.Excluded["flow:late"] != 1 {
		t.Fatalf("%+v %v", r, e)
	}
}
func TestRHEOFlowPoolBlockSensitivityReference(t *testing.T) {
	c, rows := rheoFlowPoolFixture()
	r, e := RunRHEOFlowPool(c, rows)
	if e != nil {
		t.Fatal(e)
	}
	m := rheoFlowPoolMetric(t, r, "M2a")
	// Compute independent block means from published coefficients and original heldout data.
	// The fixture uses a fixed split and 7-day UTC blocks.
	var sums [6]float64
	var counts [6]int
	for i := 40; i < 78; i++ {
		row := rows[i]
		block := int(row.Outcome.WindowStart.Sub(c.Split) / (7 * 24 * time.Hour))
		if row.Outcome.EventAt.After(c.Split.Add(time.Duration(block+1) * 7 * 24 * time.Hour)) {
			continue
		}
		x := row.Flow.Value / row.AUM.Value
		pred := m.Coefficients[0] + m.Coefficients[1]*(x-m.Centers[0])/m.Scales[0]
		a, b := row.Outcome.Value-pred, row.Outcome.Value-m.Coefficients[0]
		sums[block] += a*a - b*b
		counts[block]++
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	n := 0
	for i, k := range counts {
		if k > 0 {
			v := sums[i] / float64(k)
			lo = math.Min(lo, v)
			hi = math.Max(hi, v)
			n++
		}
	}
	if !m.BlockSensitivityKnown || m.InferentialUncertaintyKnown || n != m.BlockN || math.Abs(lo-m.PairedMSEMin) > 1e-15 || math.Abs(hi-m.PairedMSEMax) > 1e-15 {
		t.Fatalf("reference %d %g %g vs %+v", n, lo, hi, m)
	}
}

func TestRHEOFlowPoolNYActualAvailability(t *testing.T) {
	c, rows := rheoFlowPoolFixture()
	c.Calendar = "ETF_NY"
	c.Sessions = []RHEOFlowPoolSession{
		{"2020-03-05", time.Date(2020, 3, 5, 14, 30, 0, 0, time.UTC), time.Date(2020, 3, 5, 21, 0, 0, 0, time.UTC)},
		{"2020-03-06", time.Date(2020, 3, 6, 14, 30, 0, 0, time.UTC), time.Date(2020, 3, 6, 21, 0, 0, 0, time.UTC)},
	}
	c.Start = time.Date(2020, 3, 7, 0, 0, 0, 0, time.UTC)
	c.ValidationStart = c.Start.Add(5 * 24 * time.Hour)
	c.Split = c.Start.Add(10 * 24 * time.Hour)
	c.End = c.Split.Add(10 * 24 * time.Hour)
	c.DecisionStep = time.Hour
	c.LabelLag = time.Hour
	c.Horizon = 4 * time.Hour
	r := rows[0]
	r.Cutoff = c.Start
	r.Flow.SessionID = c.Sessions[1].ID
	r.Flow.EventAt = c.Sessions[1].Close
	r.Flow.AvailableAt = r.Cutoff.Add(time.Hour)
	r.AUM.SessionID = c.Sessions[0].ID
	r.AUM.EventAt = c.Sessions[0].Close
	r.AUM.AvailableAt = r.Cutoff
	r.MarketCap.EventAt = r.Cutoff.Add(-24 * time.Hour)
	r.MarketCap.AvailableAt = r.Cutoff
	r.Turnover.EventAt = r.MarketCap.EventAt
	r.Turnover.AvailableAt = r.Cutoff
	r.Turnover.WindowStart = r.Turnover.EventAt.Add(-c.Turnover.Window)
	r.Depth.EventAt = r.MarketCap.EventAt
	r.Depth.AvailableAt = r.Cutoff
	r.PriorReturn.EventAt = r.Cutoff.Add(-time.Hour)
	r.PriorReturn.WindowStart = r.PriorReturn.EventAt.Add(-c.DecisionStep)
	r.PriorReturn.AvailableAt = r.Cutoff
	r.Outcome.WindowStart = r.Cutoff.Add(c.LabelLag)
	r.Outcome.EventAt = r.Outcome.WindowStart.Add(c.Horizon)
	r.Outcome.AvailableAt = r.Outcome.EventAt
	got, e := RunRHEOFlowPool(c, []RHEOFlowPoolRow{r})
	if e != nil || got.Excluded["flow:late"] != 1 || got.TrainN != 0 {
		t.Fatalf("late %+v %v", got, e)
	}
	r.Flow.AvailableAt = r.Cutoff
	got, e = RunRHEOFlowPool(c, []RHEOFlowPoolRow{r})
	if e != nil || got.TrainN != 1 {
		t.Fatalf("weekend crypto label falsely rejected %+v %v", got, e)
	}
	r2 := r
	r2.Cutoff = r.Cutoff.Add(time.Hour)
	r2.Outcome.WindowStart = r2.Cutoff.Add(c.LabelLag)
	r2.Outcome.EventAt = r2.Outcome.WindowStart.Add(c.Horizon)
	r2.Outcome.AvailableAt = r2.Outcome.EventAt
	got, e = RunRHEOFlowPool(c, []RHEOFlowPoolRow{r, r2})
	if e != nil || got.Excluded["etf:session_reuse"] != 1 || got.TrainN != 1 {
		t.Fatalf("session reuse %+v %v", got, e)
	}
}

func TestRHEOFlowPoolSelectionIndependentOfFutureLabel(t *testing.T) {
	c, rows := rheoFlowPoolFixture()
	c.DecisionStep = time.Hour
	for i := range rows {
		rows[i].PriorReturn.WindowStart = rows[i].PriorReturn.EventAt.Add(-time.Hour)
	}
	// Duplicate session at +1h, but still identical eligible feature/PIT contract.
	addDuplicate := func(index int) []RHEOFlowPoolRow {
		first := rows[index]
		later := first
		later.Cutoff = first.Cutoff.Add(time.Hour)
		later.Outcome.WindowStart = later.Cutoff.Add(c.LabelLag)
		later.Outcome.EventAt = later.Outcome.WindowStart.Add(c.Horizon)
		later.Outcome.AvailableAt = later.Outcome.EventAt
		// keep prior AUM within MaxAge; freeze a predeclared 3-day age in both specs
		later.AUM.Value *= 2
		return append(append(append([]RHEOFlowPoolRow(nil), rows[:index+1]...), later), rows[index+1:]...)
	}
	// widen AUM age for one-hour delayed decisions in this predeclared fixture.
	c.AUM.MaxAge = 3 * 24 * time.Hour
	for i := range rows {
		rows[i].AUM.Spec = c.AUM
	}
	for _, index := range []int{10, 30, 50} {
		rr := addDuplicate(index)
		full, e := RunRHEOFlowPool(c, rr)
		if e != nil {
			t.Fatal(e)
		}
		rr[index].Outcome.Present = false
		miss, e := RunRHEOFlowPool(c, rr)
		if e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(full.Selected, miss.Selected) {
			t.Errorf("index%d future label changed selected session/cutoff", index)
		}
		prefix, e := RunRHEOFlowPool(c, rr[:index+1])
		if e != nil {
			t.Fatal(e)
		}
		if !reflect.DeepEqual(prefix.Selected, miss.Selected[:len(prefix.Selected)]) {
			t.Errorf("index%d prefix selection changed after later rows", index)
		}
		wantTrain, wantVal, wantTest := full.TrainN, full.ValidationN, full.TestN
		if index < 24 {
			wantTrain--
		} else if index < 40 {
			wantVal--
		} else {
			wantTest--
		}
		if miss.Excluded["etf:session_reuse"] != 1 || miss.Excluded["outcome:invalid"] != 1 || miss.TrainN != wantTrain || miss.ValidationN != wantVal || miss.TestN != wantTest {
			t.Errorf("index%d future label selected a replacement: full %d/%d missing %d/%d reasons %+v", index, full.TrainN, full.TestN, miss.TrainN, miss.TestN, miss.Excluded)
		}
	}
}

func TestRHEOFlowPoolThreeWayFrozenSplit(t *testing.T) {
	c, rows := rheoFlowPoolFixture()
	// Explicit independent future-label availability crossing train->validation and validation->test.
	rows[1].Outcome.AvailableAt = c.ValidationStart
	rows[25].Outcome.AvailableAt = c.Split
	rows[42].AUM.Present = false
	r, e := RunRHEOFlowPool(c, rows)
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []struct {
		g                        RHEOFlowPoolCoverage
		rows, selected, eligible int
	}{{r.TrainCoverage, 24, 24, 21}, {r.ValidationCoverage, 16, 16, 13}, {r.TestCoverage, 40, 39, 37}} {
		n := 0
		for _, x := range v.g.Excluded {
			n += x
		}
		if v.g.Rows != v.rows || v.g.SelectedN != v.selected || v.g.EligibleN != v.eligible || n+v.g.EligibleN != v.rows {
			t.Fatalf("coverage %+v want %+v", v.g, v)
		}
	}
	if r.TrainCoverage.Excluded["purge:late_label"] != 1 || r.ValidationCoverage.Excluded["purge:late_label"] != 1 || r.TestCoverage.Excluded["aum:missing"] != 1 || r.DescriptiveStatus != "NOT_EVALUATED" {
		t.Fatalf("split exclusions %+v", r)
	}
	for i, m := range r.Models {
		v := r.ValidationModels[i]
		if v.Model != m.Model || v.EvaluationSplit != "VALIDATION" || v.EvalN != 13 || m.EvalN != 37 || m.EvaluationSplit != "TEST" || !reflect.DeepEqual(v.Coefficients, m.Coefficients) {
			t.Fatalf("common frozen models %+v %+v", v, m)
		}
	}
	// Change only validation features/outcomes; no fitting or selection from validation, same test.
	for i := 24; i < 40; i++ {
		rows[i].Outcome.Value *= 10
		rows[i].AUM.Value *= 3
	}
	r2, e := RunRHEOFlowPool(c, rows)
	if e != nil {
		t.Fatal(e)
	}
	for i, m := range r.Models {
		m2 := r2.Models[i]
		if !reflect.DeepEqual(m, m2) {
			t.Fatalf("validation changed test fit/result %+v %+v", m, m2)
		}
	}
	// Test outcomes may change metrics but not validation reports or train fit.
	for i := 40; i < len(rows); i++ {
		rows[i].Outcome.Value = -rows[i].Outcome.Value
	}
	r3, e := RunRHEOFlowPool(c, rows)
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(r2.ValidationModels, r3.ValidationModels) {
		t.Fatal("heldout changed validation")
	}
	for i, m := range r2.Models {
		if !reflect.DeepEqual(m.Coefficients, r3.Models[i].Coefficients) {
			t.Fatal("heldout changed fit")
		}
	}
	mean, flat := rheoFlowPoolMetric(t, r, "M0Mean"), rheoFlowPoolMetric(t, r, "M0Flat")
	if !mean.R2Known || mean.R2 != 0 || flat.Coefficients[0] != 0 || flat.TrainMean != mean.TrainMean {
		t.Fatalf("baselines %+v %+v", mean, flat)
	}
}
