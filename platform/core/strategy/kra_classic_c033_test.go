package strategy

import (
    "reflect"
    "testing"
)

// TestGrossProfitabilityPremiumFilterBasic verifies core filtering logic.
func TestGrossProfitabilityPremiumFilterBasic(t *testing.T) {
    companies := []Company{
        {Name: "Alpha", Profit: 100, Assets: 400},   // 0.25
        {Name: "Beta", Profit: 50, Assets: 200},    // 0.25
        {Name: "Gamma", Profit: 20, Assets: 100},   // 0.20
        {Name: "Delta", Profit: 10, Assets: 100},   // 0.10
        {Name: "Epsilon", Profit: -10, Assets: 100}, // -0.10
        {Name: "ZeroAssets", Profit: 30, Assets: 0},  // skip
        {Name: "NegativeAssets", Profit: 30, Assets: -5}, // skip
    }
    threshold := 0.2
    got := GrossProfitabilityPremiumFilter(companies, threshold)
    want := []Company{{Name: "Alpha", Profit: 100, Assets: 400}, {Name: "Beta", Profit: 50, Assets: 200}, {Name: "Gamma", Profit: 20, Assets: 100}}
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("unexpected result: got %+v, want %+v", got, want)
    }
}

// TestGrossProfitabilityPremiumZeroThreshold ensures all companies with positive assets are returned.
func TestGrossProfitabilityPremiumZeroThreshold(t *testing.T) {
    companies := []Company{
        {Name: "Alpha", Profit: 0, Assets: 100},
        {Name: "Beta", Profit: -10, Assets: 200},
    }
    got := GrossProfitabilityPremiumFilter(companies, 0)
    if len(got) != 2 {
        t.Fatalf("expected 2 companies, got %d", len(got))
    }
    // order must be sorted alphabetically
    if got[0].Name != "Alpha" || got[1].Name != "Beta" {
        t.Fatalf("expected sorted order Alpha, Beta, got %+v", got)
    }
}

// TestGrossProfitabilityPremiumEdgeAssets verifies companies with zero or negative assets are excluded.
func TestGrossProfitabilityPremiumEdgeAssets(t *testing.T) {
    companies := []Company{
        {Name: "Alpha", Profit: 100, Assets: 0},   // skip
        {Name: "Beta", Profit: 50, Assets: -10}, // skip
        {Name: "Gamma", Profit: 20, Assets: 100}, // include
    }
    got := GrossProfitabilityPremiumFilter(companies, 0.1)
    if len(got) != 1 || got[0].Name != "Gamma" {
        t.Fatalf("expected only Gamma, got %+v", got)
    }
}
