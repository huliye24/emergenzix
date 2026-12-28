package strategy

import (
	"math"
	"reflect"
	"testing"
)

// TestGrossProfitabilityPremiumFilterBasic verifies core filtering logic.
func TestT900x346GrossProfitabilityPremiumFilterBasic(t *testing.T) {
	companies := []T900x346Company{
		{Name: "Alpha", Profit: 100, Assets: 400},        // 0.25
		{Name: "Beta", Profit: 50, Assets: 200},          // 0.25
		{Name: "Gamma", Profit: 20, Assets: 100},         // 0.20
		{Name: "Delta", Profit: 10, Assets: 100},         // 0.10
		{Name: "Epsilon", Profit: -10, Assets: 100},      // -0.10
		{Name: "ZeroAssets", Profit: 30, Assets: 0},      // skip
		{Name: "NegativeAssets", Profit: 30, Assets: -5}, // skip
	}
	threshold := 0.2
	got := T900x346GrossProfitabilityPremiumFilter(companies, threshold)
	want := []T900x346Company{{Name: "Alpha", Profit: 100, Assets: 400}, {Name: "Beta", Profit: 50, Assets: 200}, {Name: "Gamma", Profit: 20, Assets: 100}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected result: got %+v, want %+v", got, want)
	}
}

// TestGrossProfitabilityPremiumZeroThreshold ensures all companies with positive assets are returned.
func TestT900x346GrossProfitabilityPremiumZeroThreshold(t *testing.T) {
	companies := []T900x346Company{
		{Name: "Alpha", Profit: 0, Assets: 100},
		{Name: "Beta", Profit: -10, Assets: 200},
	}
	got := T900x346GrossProfitabilityPremiumFilter(companies, 0)
	if len(got) != 2 {
		t.Fatalf("expected 2 companies, got %d", len(got))
	}
	// order must be sorted alphabetically
	if got[0].Name != "Alpha" || got[1].Name != "Beta" {
		t.Fatalf("expected sorted order Alpha, Beta, got %+v", got)
	}
}

// TestGrossProfitabilityPremiumEdgeAssets verifies companies with zero or negative assets are excluded.
func TestT900x346GrossProfitabilityPremiumEdgeAssets(t *testing.T) {
	companies := []T900x346Company{
		{Name: "Alpha", Profit: 100, Assets: 0},  // skip
		{Name: "Beta", Profit: 50, Assets: -10},  // skip
		{Name: "Gamma", Profit: 20, Assets: 100}, // include
	}
	got := T900x346GrossProfitabilityPremiumFilter(companies, 0.1)
	if len(got) != 1 || got[0].Name != "Gamma" {
		t.Fatalf("expected only Gamma, got %+v", got)
	}
}

func TestC033LegacyNonfiniteRejected(t *testing.T) {
	got := T900x346GrossProfitabilityPremiumFilter([]T900x346Company{{Name: "bad", Assets: math.NaN(), Profit: 1}, {Name: "good", Assets: 1, Profit: -1}}, 0)
	if len(got) != 1 || got[0].Name != "good" {
		t.Fatal(got)
	}
}

func TestC033FrozenIndustryValueQuality(t *testing.T) {
	p := C033Protocol{Scope: "SYNTHETIC", Version: "1", ValueDefinition: "book-to-price rank", Currency: "FIXTURE", Dataset: "synthetic-dataset", Source: "synthetic-source", FinancialUnit: "FIXTURE_MINOR_UNITS", ReturnUnit: "BASIS_POINTS", Universe: []C033Member{{"L", "A"}, {"Q", "A"}, {"M", "A"}, {"B", "B"}}, FrozenAt: 1, DecisionAt: 10, HorizonEnd: 20, Cutoff: 30, FeeBP: 1, FundingBP: 2, SlippageBP: 3}
	id := C033Identity{p.Scope, p.Dataset, p.Source, p.Version, p.ValueDefinition, p.Currency, p.FinancialUnit, p.ReturnUnit}
	f := []C033Fundamental{{"L", true, 2, 3, -1, 10, 3, id, "A"}, {"Q", true, 2, 3, 9, 10, 2, id, "A"}, {"M", true, 2, 3, 1, 10, 1, id, "A"}, {"B", true, 2, 3, 0, 10, 1, id, "B"}}
	o := []C033Outcome{{"L", true, 20, 21, -10, id, "A", 10}, {"Q", true, 20, 21, 20, id, "A", 10}, {"M", true, 20, 21, 100, id, "A", 10}, {"B", true, 20, 21, 0, id, "B", 10}}
	// L value rank1+quality3=4, Q value2+quality1=3, M3+2=5.
	r, e := EvaluateC033(p, f, o)
	if e != nil || r.Expected != 4 || r.LossMakers != 1 || r.PairedIndustries != 2 || r.Industries[0].Value.Selected != "L" || r.Industries[0].ValueQuality.Selected != "Q" || r.Industries[0].Value.NetBP != -16 || r.Industries[0].ValueQuality.NetBP != 14 || r.PairedMeanDifferenceBP != 15 {
		t.Fatal(r, e)
	}
	again, e := EvaluateC033(p, f, o)
	if e != nil || !reflect.DeepEqual(r, again) {
		t.Fatal(again, e)
	}
	// Future outcomes cannot determine the candidate, nor missing assets shrink denominator.
	q, e := EvaluateC033(p, f, o[1:])
	if e != nil || q.Industries[0].Value.Selected != "L" || q.Industries[0].PairedKnown || q.PairedIndustries != 1 {
		t.Fatal(q, e)
	}
	q, e = EvaluateC033(p, f[1:], o)
	if e != nil || q.Unknown != 1 || q.Industries[0].Value.Selected != "" || q.Industries[0].ValueQuality.Selected != "" {
		t.Fatal(q, e)
	}
	f[0].AvailableAt = 11
	q, e = EvaluateC033(p, f, o)
	if e != nil || q.Unknown != 1 || q.Industries[0].Value.Selected != "" {
		t.Fatal(q, e)
	}
	f[0].AvailableAt = 3
	f[0].GrossProfit = math.NaN()
	if _, e = EvaluateC033(p, f, o); e == nil {
		t.Fatal("nonfinite accepted")
	}
}

func TestC033PlanCurrencySwapRejects(t *testing.T) {
	p := C033Protocol{Scope: "SYNTHETIC", Version: "1", ValueDefinition: "book-to-price", Currency: "USD", Dataset: "fixture", Source: "src", FinancialUnit: "MINOR_UNITS", ReturnUnit: "BASIS_POINTS", Universe: []C033Member{{"A", "industry"}}, FrozenAt: 1, DecisionAt: 10, HorizonEnd: 20, Cutoff: 30}
	id := C033Identity{p.Scope, p.Dataset, p.Source, p.Version, p.ValueDefinition, p.Currency, p.FinancialUnit, p.ReturnUnit}
	f := []C033Fundamental{{"A", true, 2, 3, 1, 10, 1, id, "industry"}}
	o := []C033Outcome{{"A", true, 20, 21, 1, id, "industry", 10}}
	if q, e := EvaluateC033(p, f, o); e != nil || q.PairedIndustries != 1 || q.Identity != id {
		t.Fatal(q, e)
	}
	for _, change := range []func(*C033Protocol){
		func(p *C033Protocol) { p.Currency = "EUR" }, func(p *C033Protocol) { p.Version = "2" }, func(p *C033Protocol) { p.Source = "other" }, func(p *C033Protocol) { p.Dataset = "other" }, func(p *C033Protocol) { p.ValueDefinition = "other" }, func(p *C033Protocol) { p.FinancialUnit = "MAJOR_UNITS" }, func(p *C033Protocol) { p.ReturnUnit = "DECIMAL" }, func(p *C033Protocol) { p.DecisionAt = 11 }, func(p *C033Protocol) { p.Universe = []C033Member{{"A", "other"}} },
	} {
		q := p
		change(&q)
		if r, e := EvaluateC033(q, f, o); e == nil {
			t.Fatal("changed identity accepted", r)
		}
	}
	bad := append([]C033Outcome(nil), o...)
	bad[0].Identity.Version = "other"
	if r, e := EvaluateC033(p, f, bad); e == nil {
		t.Fatal(r)
	}
	broken := append([]C033Fundamental(nil), f...)
	broken[0].Identity.FinancialUnit = "WRONG"
	if r, e := EvaluateC033(p, broken, o); e == nil {
		t.Fatal(r)
	}
}
