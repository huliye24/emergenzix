package strategy

import "testing"

func TestT900x358FundingRateThreshold(t *testing.T) {
	if T900x358FundingRateThreshold() != 0.05 {
		t.Fatalf("expected 0.05, got %v", T900x358FundingRateThreshold())
	}
}

func TestT900x358IsFundingRateCongested(t *testing.T) {
	if !T900x358IsFundingRateCongested(0.06) {
		t.Fatalf("expected rate 0.06 to be congested")
	}
	if T900x358IsFundingRateCongested(0.04) {
		t.Fatalf("expected rate 0.04 to be not congested")
	}
}

func TestT900x358DetectReversal(t *testing.T) {
	revRates := []float64{0.10, 0.09, 0.08, 0.07, 0.08}
	if !T900x358DetectReversal(revRates, 3) {
		t.Fatalf("expected reversal detection to succeed")
	}

	norevRates := []float64{0.10, 0.09, 0.08, 0.07, 0.06}
	if T900x358DetectReversal(norevRates, 3) {
		t.Fatalf("expected no reversal detection")
	}

	// insufficient data
	insufficient := []float64{0.12, 0.10, 0.08}
	if T900x358DetectReversal(insufficient, 3) {
		t.Fatalf("expected false due to insufficient data")
	}
}
