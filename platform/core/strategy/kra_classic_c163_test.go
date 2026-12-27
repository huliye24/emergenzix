package strategy

import "testing"

func TestKRAC163CheckNegativeFundingRates_Empty(t *testing.T) {
	if KRAC163CheckNegativeFundingRates(nil) {
		t.Errorf("expected false for nil slice")
	}
}

func TestKRAC163CheckNegativeFundingRates_AllNegative(t *testing.T) {
	rates := []KRAC163FundingRate{{1, -0.0001}, {2, -0.0005}, {3, -0.001}}
	if !KRAC163CheckNegativeFundingRates(rates) {
		t.Errorf("expected true for all negative rates")
	}
}

func TestKRAC163CheckNegativeFundingRates_Mixed(t *testing.T) {
	rates := []KRAC163FundingRate{{1, -0.0001}, {2, 0.0002}, {3, -0.001}}
	if KRAC163CheckNegativeFundingRates(rates) {
		t.Errorf("expected false when any non‑negative rate present")
	}
}

func TestKRAC163LongestNegativeBlock_Sequential(t *testing.T) {
	rates := []KRAC163FundingRate{{1, -0.0001}, {2, -0.0002}, {3, -0.0003}, {4, 0.0001}, {5, -0.0004}}
	if got := KRAC163LongestNegativeBlock(rates); got != 3 {
		t.Fatalf("expected longest block 3, got %d", got)
	}
}

func TestKRAC163LongestNegativeBlock_None(t *testing.T) {
	rates := []KRAC163FundingRate{{1, 0.0001}, {2, 0.0002}}
	if got := KRAC163LongestNegativeBlock(rates); got != 0 {
		t.Fatalf("expected longest block 0, got %d", got)
	}
}
