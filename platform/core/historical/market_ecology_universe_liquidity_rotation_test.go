package historical

import (
	"crypto/sha256"
	"fmt"
	"math"
	"reflect"
	"testing"
	"time"
)

// helper to compare sum of shares
func sumShares(shares map[string]float64) float64 {
	sum := 0.0
	for _, v := range shares {
		sum += v
	}
	return sum
}

func sharesEqual279(a, b, eps float64) bool {
	return math.Abs(a-b) <= eps
}

func TestLiquidityShares_ShareConservation(t *testing.T) {
	trades := []R279Trade{{"A", "USD", 50}, {"B", "USD", 30}, {"C", "USD", 20}}
	res, err := LiquidityShares(trades)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !sharesEqual279(res["A"]["USD"], 0.5, 1e-9) || !sharesEqual279(res["B"]["USD"], 0.3, 1e-9) || !sharesEqual279(res["C"]["USD"], 0.2, 1e-9) {
		t.Fatalf("unexpected shares: %+v", res)
	}
	// Conservation
	sum := sumShares(map[string]float64{"A": res["A"]["USD"], "B": res["B"]["USD"], "C": res["C"]["USD"]})
	if !sharesEqual279(sum, 1.0, 1e-9) {
		t.Fatalf("share conservation failed, sum=%v", sum)
	}
}

func TestLiquidityShares_MultiCurrency(t *testing.T) {
	trades := []R279Trade{{"A", "USD", 50}, {"B", "USD", 50}, {"A", "EUR", 30}, {"B", "EUR", 70}}
	res, err := LiquidityShares(trades)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !sharesEqual279(res["A"]["USD"], 0.5, 1e-9) || !sharesEqual279(res["B"]["USD"], 0.5, 1e-9) || !sharesEqual279(res["A"]["EUR"], 0.3, 1e-9) || !sharesEqual279(res["B"]["EUR"], 0.7, 1e-9) {
		t.Fatalf("unexpected shares: %+v", res)
	}
}

func TestLiquidityShares_ZeroTotal(t *testing.T) {
	trades := []R279Trade{{"A", "USD", 0}, {"B", "USD", 0}}
	res, err := LiquidityShares(trades)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 0 {
		t.Fatalf("expected empty result for zero total, got %v", res)
	}
}

func TestLiquidityShares_DuplicateCurrencies(t *testing.T) {
	if _, e := LiquidityShares([]R279Trade{{"A", "USD", 30}, {"A", "USD", 20}, {"B", "USD", 50}}); e == nil {
		t.Fatal("duplicate member/currency")
	}
}

func TestLiquidityShares_ExtremeValues(t *testing.T) {
	large := float64(1e12)
	trades := []R279Trade{{"A", "USD", large}, {"B", "USD", large / 2}}
	res, err := LiquidityShares(trades)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedA := large / (large + large/2)
	expectedB := (large / 2) / (large + large/2)
	if !sharesEqual279(res["A"]["USD"], expectedA, 1e-9) || !sharesEqual279(res["B"]["USD"], expectedB, 1e-9) {
		t.Fatalf("unexpected shares: %+v", res)
	}
}

func TestLiquidityRejectOverflow(t *testing.T) {
	if _, err := LiquidityShares([]R279Trade{{"A", "USD", math.MaxFloat64}, {"B", "USD", math.MaxFloat64}}); err == nil {
		t.Fatal("overflow")
	}
}

func TestR279IndependentDuplicate(t *testing.T) {
	if _, e := LiquidityShares([]R279Trade{{"A", "USD", 30}, {"A", "USD", 20}, {"B", "USD", 50}}); e == nil {
		t.Fatal("duplicate member/currency admitted as an aggregate")
	}
}

func r279Digest(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func r279Fixture() (R279Plan, []R279Observation, []R279Observation) {
	t := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	w := func(start int, names ...string) R279Window {
		a := t.Add(time.Duration(start) * time.Hour)
		r := R279Window{FreezeAt: a, Start: a, End: a.Add(time.Hour), Cutoff: a.Add(2 * time.Hour), ExpectedCount: len(names)}
		for _, k := range names {
			f := t.Add(-time.Hour)
			if k == "C" {
				f = t.Add(2 * time.Hour)
			}
			r.Members = append(r.Members, R279Member{Asset: k, EffectiveFrom: f, MembershipAvailableAt: f})
		}
		return r
	}
	p := R279Plan{Scope: "SYNTHETIC_OFFLINE", Universe: "frozen", Venue: "fixture-venue", Source: "fixture", SchemaSHA: r279Digest("schema"), QuoteUnit: "USD", NotionalKind: "TRADE_QUOTE_NOTIONAL", Baseline: w(0, "A", "B"), Current: w(2, "C", "A")}
	makeRows := func(w R279Window, values []float64) []R279Observation {
		r := []R279Observation{}
		for i, m := range w.Members {
			r = append(r, R279Observation{Scope: p.Scope, Universe: p.Universe, Venue: p.Venue, Source: p.Source, SchemaSHA: p.SchemaSHA, QuoteUnit: p.QuoteUnit, NotionalKind: p.NotionalKind, ConversionSHA: p.ConversionSHA, Asset: m.Asset, EvidenceSHA: r279Digest(m.Asset + w.Start.String()), Start: w.Start, End: w.End, AvailableAt: w.End, Notional: values[i], Known: true})
		}
		return r
	}
	return p, makeRows(p.Baseline, []float64{50, 50}), makeRows(p.Current, []float64{25, 75})
}
func TestR279FrozenMigration(t *testing.T) {
	p, b, c := r279Fixture()
	r, e := R279LiquidityMigration(p, b, c)
	if e != nil || r.ActualVerified || !r.Baseline.SharesKnown || !r.Current.SharesKnown || len(r.Changes) != 3 || r.Changes[0].ShareChange != .25 || !r.Changes[0].ChangeKnown || r.Changes[1].MembershipStatus != "EXITED" || r.Changes[2].MembershipStatus != "ENTERED" || r.Changes[1].ChangeKnown || r.Changes[2].ChangeKnown {
		t.Fatal(r, e)
	}
	c[0].Notional = 0
	r, e = R279LiquidityMigration(p, b, c)
	if e != nil || r.Current.Coverage != 1 || !r.Current.SharesKnown || r.Changes[2].Current.Share != 0 || !r.Changes[2].Current.Observed {
		t.Fatal(r, e)
	}
	r, e = R279LiquidityMigration(p, b, c[1:])
	if e != nil || r.Current.Coverage != .5 || r.Current.SharesKnown || r.Current.Missing != 1 || r.Changes[0].ChangeKnown {
		t.Fatal(r, e)
	}
	c[0].Known = false
	c[0].EvidenceSHA = ""
	c[0].AvailableAt = time.Time{}
	r, e = R279LiquidityMigration(p, b, c)
	if e != nil || r.Current.ExplicitUnknown != 1 || r.Current.Missing != 0 || r.Current.SharesKnown {
		t.Fatal(r, e)
	}
}
func TestR279Invalid(t *testing.T) {
	for _, f := range []func(*R279Plan, []R279Observation, []R279Observation){
		func(p *R279Plan, b, c []R279Observation) { p.Baseline.Members[1] = p.Baseline.Members[0] },
		func(p *R279Plan, b, c []R279Observation) {
			p.Baseline.Members[0].MembershipAvailableAt = p.Baseline.Start.Add(time.Second)
		},
		func(p *R279Plan, b, c []R279Observation) {
			p.Baseline.Members[0].EffectiveFrom = p.Baseline.Start.Add(time.Second)
		},
		func(p *R279Plan, b, c []R279Observation) {
			p.Baseline.Members[0].EffectiveUntil = p.Baseline.End.Add(-time.Second)
		},
		func(p *R279Plan, b, c []R279Observation) { c[0].QuoteUnit = "EUR" },
		func(p *R279Plan, b, c []R279Observation) { c[0].Venue = "other" },
		func(p *R279Plan, b, c []R279Observation) { c[0].AvailableAt = p.Current.Cutoff.Add(time.Second) },
		func(p *R279Plan, b, c []R279Observation) { c[0].EvidenceSHA = b[0].EvidenceSHA },
		func(p *R279Plan, b, c []R279Observation) { c[0].Notional = math.Inf(1) },
		func(p *R279Plan, b, c []R279Observation) {
			b[0].Notional = math.MaxFloat64
			b[1].Notional = math.MaxFloat64
		},
		func(p *R279Plan, b, c []R279Observation) { c[1] = c[0] },
	} {
		p, b, c := r279Fixture()
		f(&p, b, c)
		r, e := R279LiquidityMigration(p, b, c)
		if e == nil || r.Status != "INVALID" || len(r.Changes) != 0 {
			t.Fatal(r, e)
		}
	}
}
func TestR279ReferenceAndCoverage(t *testing.T) {
	for i := 1; i <= 128; i++ {
		p, b, c := r279Fixture()
		b[0].Notional = float64(i)
		b[1].Notional = float64(129 - i)
		c[0].Notional = float64(129 - i)
		c[1].Notional = float64(i)
		before := append([]R279Observation(nil), c...)
		r, e := R279LiquidityMigration(p, b, c)
		if e != nil || math.Abs(r.Changes[0].ShareChange) > 1e-15 || !reflect.DeepEqual(before, c) || math.Abs(r.Current.Assets[0].Share+r.Current.Assets[1].Share-1) > 1e-15 {
			t.Fatal(r, e)
		}
		c[0], c[1] = c[1], c[0]
		q, e := R279LiquidityMigration(p, b, c)
		if e != nil || !reflect.DeepEqual(r, q) {
			t.Fatal(r, q, e)
		}
	}
	p, b, c := r279Fixture()
	for i := range b {
		b[i].Notional = 0
	}
	r, e := R279LiquidityMigration(p, b, c)
	if e != nil || r.Baseline.Status != "UNKNOWN_ZERO_TOTAL" || r.Baseline.SharesKnown || r.Baseline.Coverage != 1 {
		t.Fatal(r, e)
	}
}

func TestR279BaselineCutoffNoFutureRevision(t *testing.T) {
	p, b, c := r279Fixture()
	p.Baseline.Cutoff = p.Current.Cutoff.Add(time.Hour)
	b[0].AvailableAt = p.Baseline.Cutoff
	b[0].Notional = 1000
	if r, e := R279LiquidityMigration(p, b, c); e == nil || r.Status != "INVALID" {
		t.Fatalf("post-current baseline correction admitted: %+v %v", r, e)
	}
	p.Baseline.Cutoff = p.Current.Cutoff
	b[0].AvailableAt = p.Baseline.Cutoff
	if r, e := R279LiquidityMigration(p, b, c); e != nil || !r.Baseline.SharesKnown {
		t.Fatalf("equal cutoff should be valid: %+v %v", r, e)
	}
}

// Explicit singleton and converted quote-notional fixtures from original ME12 acceptance.
func TestR279SingleAssetAndZeroTotal(t *testing.T) {
	p, b, c := r279Fixture()
	p.Baseline.Members = p.Baseline.Members[:1]
	p.Baseline.ExpectedCount = 1
	p.Current.Members = p.Current.Members[1:]
	p.Current.ExpectedCount = 1
	b = b[:1]
	c = c[1:]
	r, e := R279LiquidityMigration(p, b, c)
	if e != nil || r.ActualVerified || len(r.Changes) != 1 || !r.Baseline.SharesKnown || !r.Current.SharesKnown || r.Baseline.Assets[0].Share != 1 || r.Current.Assets[0].Share != 1 || r.Baseline.Observed != 1 || r.Current.Observed != 1 || r.Current.Coverage != 1 || !r.Changes[0].ChangeKnown || r.Changes[0].ShareChange != 0 {
		t.Fatal(r, e)
	}
	c[0].Notional = 0
	r, e = R279LiquidityMigration(p, b, c)
	if e != nil || r.Current.Status != "UNKNOWN_ZERO_TOTAL" || r.Current.SharesKnown || r.Current.Observed != 1 || r.Current.Coverage != 1 || !r.Current.Assets[0].Observed || r.Current.Assets[0].ShareKnown || r.Changes[0].ChangeKnown {
		t.Fatal(r, e)
	}
}
func TestR279ConvertedQuoteNotional(t *testing.T) {
	p, b, c := r279Fixture()
	p.NotionalKind = "CONVERTED_QUOTE_NOTIONAL"
	p.ConversionSHA = r279Digest("frozen-synthetic-published-conversion-method")
	p.QuoteUnit = "EUR"
	for _, rows := range [][]R279Observation{b, c} {
		for i := range rows {
			rows[i].NotionalKind = p.NotionalKind
			rows[i].ConversionSHA = p.ConversionSHA
			rows[i].QuoteUnit = p.QuoteUnit
		}
	}
	// Converted nominal values are caller-supplied in the same explicit unit;
	// this fixture does not infer a conversion rate or authenticate its source.
	r, e := R279LiquidityMigration(p, b, c)
	if e != nil || r.ActualVerified || r.Baseline.ObservedTotal != 100 || r.Current.ObservedTotal != 100 || r.Changes[0].ShareChange != .25 || !r.Changes[0].ChangeKnown {
		t.Fatal(r, e)
	}
	c[0].ConversionSHA = r279Digest("different-conversion-method")
	if r, e := R279LiquidityMigration(p, b, c); e == nil || r.Status != "INVALID" || len(r.Changes) != 0 {
		t.Fatal(r, e)
	}
	c[0].ConversionSHA = p.ConversionSHA
	c[0].QuoteUnit = "USD"
	if r, e := R279LiquidityMigration(p, b, c); e == nil || r.Status != "INVALID" {
		t.Fatal(r, e)
	}
}
