package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"math"
	"reflect"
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
	p := T900x342Plan{"synthetic", "frozen-v1", "synthetic-source", []string{"A", "B", "C"}, 10, 100, 50}
	m := func(s float64) T900x342Metric { return T900x342Metric{true, s, 75, 90, "synthetic-evidence"} }
	f := func(a string, x, y, z float64) T900x342Fundamental {
		return T900x342Fundamental{a, p.Dataset, p.RecipeVersion, p.Source, m(x), m(y), m(z)}
	}
	return p, []T900x342Fundamental{f("C", 1, 2, 3), f("B", -1, -2, -3), f("A", 3, 2, 1)}
}
func TestT900x342PointInTimeRanking(t *testing.T) {
	p, a := t900x342Fixture()
	before := append([]T900x342Fundamental(nil), a...)
	r, e := T900x342AuditSyntheticQuality(p, a)
	if e != nil || r.Status != "SYNTHETIC_DIAGNOSTIC_ONLY" || r.Empirical != "HOLD" || r.Execution != "NOT_EVALUATED" || r.CompleteAssets != 3 || r.KnownMetrics != 9 || !reflect.DeepEqual(r.Ranking, []T900x342Rank{{"A", 2, 1}, {"C", 2, 1}, {"B", -2, 3}}) || !reflect.DeepEqual(a, before) {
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
