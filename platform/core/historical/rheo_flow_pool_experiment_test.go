package historical

import (
	"math"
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
	c := RHEOFlowPoolConfig{Flow: usd, AUM: usd, MarketCap: usd, Turnover: turn, Depth: depth, PriorReturn: p, Outcome: p, Start: start, Split: start.Add(40 * day), End: start.Add(80 * day), IncludeDepth: true, Synthetic: true, Ridge: 0.000001}
	var rows []RHEOFlowPoolRow
	for i := 0; i < 80; i++ {
		cut := start.Add(time.Duration(i) * day)
		v := func(s RHEOFlowPoolSpec, x float64) RHEOFlowPoolValue {
			return RHEOFlowPoolValue{Spec: s, EventAt: cut.Add(-day), AvailableAt: cut, Value: x, Present: true, Synthetic: true}
		}
		flow := float64(i%5-2) * 1e9
		pool := float64(i%7+1) * 1e9
		outcome := v(p, 0.05*flow/pool)
		outcome.EventAt = cut.Add(2 * day)
		outcome.AvailableAt = outcome.EventAt
		tr := v(turn, 10e9)
		tr.WindowStart = tr.EventAt.Add(-turn.Window)
		rows = append(rows, RHEOFlowPoolRow{Cutoff: cut, Flow: v(usd, flow), AUM: v(usd, pool), MarketCap: v(usd, 20e9), Turnover: tr, Depth: v(depth, 1e9), PriorReturn: v(p, 0), Outcome: outcome})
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
	if e != nil || r.Status != "SYNTHETIC_COMPARISON_ONLY" || r.TrainN != 38 || r.TestN != 38 || r.Excluded["purge:crossing_label"] != 4 {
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
		if m.TrainN != 25 || m.TestN != 38 {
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
	if e != nil || len(r.Models) != 6 || r.TrainN != 38 {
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
