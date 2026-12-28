package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestT900x342OriginalCounterexample(t *testing.T) {
	k := &T900x342KRAClassicC032{}
	if k.ID() != "KRA-Classic-C032" || k.Version() != 1 {
		t.Fatal("legacy identity")
	}
	for _, b := range []domain.Bar{{Open: 100, Close: 101, Instrument: "BTCUSD"}, {Open: 100, Close: 99}, {Open: 1, Close: math.Inf(1)}} {
		if d := k.OnBar(Context{}, b); len(d) != 0 {
			t.Fatalf("bar-only false quality evidence: %+v", d)
		}
	}
}
func t900x342Fixture() (T900x342Plan, []T900x342Fundamental) {
	p := T900x342Plan{Dataset: "synthetic", RecipeVersion: "frozen-v1", Source: "synthetic-source", Scope: T900x342SyntheticScope, Unit: T900x342DimensionlessUnit, RecipeSHA256: strings.Repeat("a", 64), MetricSpecSHA256: [3]string{strings.Repeat("b", 64), strings.Repeat("c", 64), strings.Repeat("d", 64)}, Assets: []string{"A", "B", "C"}, TrainEnd: 10, Cutoff: 100, MaxAge: 50}
	m := func(i int, s float64) T900x342Metric {
		return T900x342Metric{Known: true, Score: s, PeriodEnd: 75, AvailableAt: 90, EvidenceID: "synthetic-evidence", Kind: [3]string{"PROFITABILITY", "GROWTH", "SAFETY"}[i], Scope: p.Scope, Unit: p.Unit, RecipeSHA256: p.RecipeSHA256, SpecSHA256: p.MetricSpecSHA256[i]}
	}
	f := func(a string, x, y, z float64) T900x342Fundamental {
		return T900x342Fundamental{a, p.Dataset, p.RecipeVersion, p.Source, m(0, x), m(1, y), m(2, z)}
	}
	return p, []T900x342Fundamental{f("C", 1, 2, 3), f("B", -1, -2, -3), f("A", 3, 2, 1)}
}
func TestT900x342PointInTimeRanking(t *testing.T) {
	p, a := t900x342Fixture()
	before := append([]T900x342Fundamental(nil), a...)
	r, e := T900x342AuditSyntheticQuality(p, a)
	if e != nil || r.Status != "SYNTHETIC_DIAGNOSTIC_ONLY" || r.Empirical != "HOLD" || r.Execution != "NOT_EVALUATED" || r.CompleteAssets != 3 || r.KnownMetrics != 9 || !reflect.DeepEqual(r.Ranking, []T900x342Rank{{"A", 2, 1, "2"}, {"C", 2, 1, "2"}, {"B", -2, 3, "-2"}}) || !reflect.DeepEqual(a, before) {
		t.Fatal(r, e)
	}
	a[0], a[2] = a[2], a[0]
	r2, e := T900x342AuditSyntheticQuality(p, a)
	if e != nil || !reflect.DeepEqual(r, r2) {
		t.Fatal(r2, e)
	}
}
func TestT900x342MissingAndStale(t *testing.T) {
	p, a := t900x342Fixture()
	r, e := T900x342AuditSyntheticQuality(p, a[:2])
	if e != nil || r.Status != "UNKNOWN" || r.MissingAssets != 1 || r.Ranking != nil {
		t.Fatal(r, e)
	}
	a[0].Profitability = T900x342Metric{}
	r, e = T900x342AuditSyntheticQuality(p, a)
	if e != nil || r.KnownMetrics != 8 || r.MissingAssets != 1 || r.Ranking != nil {
		t.Fatal(r, e)
	}
	p, a = t900x342Fixture()
	a[0].Growth.PeriodEnd = 49
	r, e = T900x342AuditSyntheticQuality(p, a)
	if e != nil || r.KnownMetrics != 8 || r.Status != "UNKNOWN" || r.Ranking != nil {
		t.Fatal(r, e)
	}
	p.Assets = []string{"C"}
	r, e = T900x342AuditSyntheticQuality(p, a[:1])
	if e != nil || r.Status != "UNKNOWN" || r.Ranking != nil {
		t.Fatal(r, e)
	}
}
func TestT900x342FutureAndInvalid(t *testing.T) {
	p, a := t900x342Fixture()
	for _, mut := range []func(*T900x342Fundamental){func(f *T900x342Fundamental) { f.Profitability.AvailableAt = 101 }, func(f *T900x342Fundamental) { f.Profitability.PeriodEnd = 91 }, func(f *T900x342Fundamental) { f.Safety.Score = math.NaN() }, func(f *T900x342Fundamental) { f.RecipeVersion = "v2" }, func(f *T900x342Fundamental) { f.Asset = "B" }, func(f *T900x342Fundamental) { f.Growth.Known = false }} {
		bad := append([]T900x342Fundamental(nil), a...)
		mut(&bad[0])
		r, e := T900x342AuditSyntheticQuality(p, bad)
		if e == nil || r.Status != "INVALID" || r.Ranking != nil {
			t.Fatal(r, e)
		}
	}
}

func TestT900x342ExactRankCancellation(t *testing.T) {
	p, a := t900x342Fixture()
	p.Assets = []string{"A", "B"}
	a = a[1:]
	a[0].Profitability.Score = 0
	a[0].Growth.Score = 0
	a[0].Safety.Score = 0
	a[1].Profitability.Score = 100
	a[1].Growth.Score = 1e-15
	a[1].Safety.Score = -100
	r, e := T900x342AuditSyntheticQuality(p, a)
	if e != nil || len(r.Ranking) != 2 || r.Ranking[0].Asset != "A" || r.Ranking[0].Rank != 1 || r.Ranking[1].Rank != 2 || r.Ranking[0].Quality <= 0 {
		t.Fatal(r, e)
	}
}

func TestT900x342MetricScopeRecipeBinding(t *testing.T) {
	p, a := t900x342Fixture()
	for _, mut := range []func(*T900x342Metric){func(m *T900x342Metric) { m.Unit = "USD" }, func(m *T900x342Metric) { m.Scope = "REAL" }, func(m *T900x342Metric) { m.Kind = "GROWTH" }, func(m *T900x342Metric) { m.SpecSHA256 = strings.Repeat("f", 64) }, func(m *T900x342Metric) { m.RecipeSHA256 = strings.Repeat("e", 64) }} {
		bad := append([]T900x342Fundamental(nil), a...)
		mut(&bad[0].Profitability)
		r, e := T900x342AuditSyntheticQuality(p, bad)
		if e == nil || r.Status != "INVALID" || r.Ranking != nil {
			t.Fatal(r, e)
		}
	}
	p.Scope = "REAL"
	if r, e := T900x342AuditSyntheticQuality(p, a); e == nil || r.Ranking != nil {
		t.Fatal(r, e)
	}
}
func TestT900x342UnrepresentableScore(t *testing.T) {
	p, a := t900x342Fixture()
	a[0].Profitability.Score = math.SmallestNonzeroFloat64
	a[0].Growth.Score = 0
	a[0].Safety.Score = 0
	r, e := T900x342AuditSyntheticQuality(p, a)
	if e != nil || r.Status != "UNKNOWN" || r.Ranking != nil || r.UnrepresentableScores != 1 {
		t.Fatal(r, e)
	}
}
