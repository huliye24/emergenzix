package strategy

import (
	"testing"
)

func TestKRAC098CrossCurrencyRisk(t *testing.T) {
	exposures := map[string]float64{
		"USD": 1.5,
		"EUR": 2.5,
	}
	sum, corr := KRAC098CrossCurrencyRisk(exposures)
	if sum != 4.0 || corr != 2.5 {
		t.Fatalf("expected sum 4.0 and correlated 2.5, got %v %v", sum, corr)
	}
}

func TestKRAC098CrossCurrencyRiskEmpty(t *testing.T) {
	sum, corr := KRAC098CrossCurrencyRisk(map[string]float64{})
	if sum != 0 || corr != 0 {
		t.Fatalf("expected 0 0 for empty map, got %v %v", sum, corr)
	}
}
