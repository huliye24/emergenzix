package historical_test

import (
	"github.com/huliye24/emergenzix/platform/core/historical"
	"testing"
)

func TestME31MarketEcologyOpportunityAbstentionMap_NoSignal(t *testing.T) {
	inputs := []historical.ME31OpportunityInput{
		{Category: historical.ME31CategoryNoSignal},
		{Category: historical.ME31CategoryNoSignal},
		{Category: historical.ME31CategoryNoSignal},
	}
	res := historical.ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 3 {
		t.Fatalf("expected denominator 3, got %d", res.Denominator)
	}
	if res.Counts[historical.ME31CategoryNoSignal] != 3 {
		t.Fatalf("expected 3 NoSignal, got %d", res.Counts[historical.ME31CategoryNoSignal])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_Missing(t *testing.T) {
	inputs := []historical.ME31OpportunityInput{
		{Category: historical.ME31CategoryMissing},
		{Category: historical.ME31CategoryMissing},
	}
	res := historical.ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 2 {
		t.Fatalf("expected denominator 2, got %d", res.Denominator)
	}
	if res.Counts[historical.ME31CategoryMissing] != 2 {
		t.Fatalf("expected 2 Missing, got %d", res.Counts[historical.ME31CategoryMissing])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_RiskReject(t *testing.T) {
	inputs := []historical.ME31OpportunityInput{
		{Category: historical.ME31CategoryRiskReject},
	}
	res := historical.ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 1 {
		t.Fatalf("expected denominator 1, got %d", res.Denominator)
	}
	if res.Counts[historical.ME31CategoryRiskReject] != 1 {
		t.Fatalf("expected 1 RiskReject, got %d", res.Counts[historical.ME31CategoryRiskReject])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_FewValid(t *testing.T) {
	inputs := []historical.ME31OpportunityInput{
		{Category: historical.ME31CategoryValidOpportunity},
		{Category: historical.ME31CategoryValidOpportunity},
		{Category: historical.ME31CategoryNoSignal},
	}
	res := historical.ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 3 {
		t.Fatalf("expected denominator 3, got %d", res.Denominator)
	}
	if res.Counts[historical.ME31CategoryValidOpportunity] != 2 {
		t.Fatalf("expected 2 ValidOpportunity, got %d", res.Counts[historical.ME31CategoryValidOpportunity])
	}
	if res.Counts[historical.ME31CategoryNoSignal] != 1 {
		t.Fatalf("expected 1 NoSignal, got %d", res.Counts[historical.ME31CategoryNoSignal])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_DuplicateReason(t *testing.T) {
	inputs := []historical.ME31OpportunityInput{
		{Category: historical.ME31CategoryDuplicateReason},
		{Category: historical.ME31CategoryDuplicateReason},
	}
	res := historical.ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 2 {
		t.Fatalf("expected denominator 2, got %d", res.Denominator)
	}
	if res.Counts[historical.ME31CategoryDuplicateReason] != 2 {
		t.Fatalf("expected 2 DuplicateReason, got %d", res.Counts[historical.ME31CategoryDuplicateReason])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_UnknownStatus(t *testing.T) {
	inputs := []historical.ME31OpportunityInput{
		{Category: historical.ME31CategoryUnknownStatus},
	}
	res := historical.ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 1 {
		t.Fatalf("expected denominator 1, got %d", res.Denominator)
	}
	if res.Counts[historical.ME31CategoryUnknownStatus] != 1 {
		t.Fatalf("expected 1 UnknownStatus, got %d", res.Counts[historical.ME31CategoryUnknownStatus])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_CrossCoinMisalign(t *testing.T) {
	inputs := []historical.ME31OpportunityInput{
		{Category: historical.ME31CategoryCrossCoinMisalign},
	}
	res := historical.ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 1 {
		t.Fatalf("expected denominator 1, got %d", res.Denominator)
	}
	if res.Counts[historical.ME31CategoryCrossCoinMisalign] != 1 {
		t.Fatalf("expected 1 CrossCoinMisalign, got %d", res.Counts[historical.ME31CategoryCrossCoinMisalign])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_Ratio(t *testing.T) {
	inputs := []historical.ME31OpportunityInput{
		{Category: historical.ME31CategoryValidOpportunity},
		{Category: historical.ME31CategoryValidOpportunity},
		{Category: historical.ME31CategoryNoSignal},
		{Category: historical.ME31CategoryNoSignal},
	}
	res := historical.ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Ratios[historical.ME31CategoryValidOpportunity] != 0.5 {
		t.Fatalf("expected ratio 0.5 for ValidOpportunity, got %f", res.Ratios[historical.ME31CategoryValidOpportunity])
	}
	if res.Ratios[historical.ME31CategoryNoSignal] != 0.5 {
		t.Fatalf("expected ratio 0.5 for NoSignal, got %f", res.Ratios[historical.ME31CategoryNoSignal])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_Empty(t *testing.T) {
	inputs := []historical.ME31OpportunityInput{}
	res := historical.ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 0 {
		t.Fatalf("expected denominator 0, got %d", res.Denominator)
	}
	// All ratios should be zero
	for _, cat := range []historical.ME31OpportunityCategory{
		historical.ME31CategoryNoSignal,
		historical.ME31CategoryMissing,
		historical.ME31CategoryRiskReject,
		historical.ME31CategoryValidOpportunity,
		historical.ME31CategoryDuplicateReason,
		historical.ME31CategoryUnknownStatus,
		historical.ME31CategoryCrossCoinMisalign,
	} {
		if res.Ratios[cat] != 0 {
			t.Fatalf("expected ratio 0 for %s, got %f", cat, res.Ratios[cat])
		}
	}
}
