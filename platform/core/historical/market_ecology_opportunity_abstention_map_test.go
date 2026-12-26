package historical

import (
	"testing"
)

func TestMarketEcologyOpportunityAbstentionMap_NoSignal(t *testing.T) {
	inputs := []OpportunityInput{
		{Category: CategoryNoSignal},
		{Category: CategoryNoSignal},
		{Category: CategoryNoSignal},
	}
	res := MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 3 {
		t.Fatalf("expected denominator 3, got %d", res.Denominator)
	}
	if res.Counts[CategoryNoSignal] != 3 {
		t.Fatalf("expected 3 NoSignal, got %d", res.Counts[CategoryNoSignal])
	}
}

func TestMarketEcologyOpportunityAbstentionMap_Missing(t *testing.T) {
	inputs := []OpportunityInput{
		{Category: CategoryMissing},
		{Category: CategoryMissing},
	}
	res := MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 2 {
		t.Fatalf("expected denominator 2, got %d", res.Denominator)
	}
	if res.Counts[CategoryMissing] != 2 {
		t.Fatalf("expected 2 Missing, got %d", res.Counts[CategoryMissing])
	}
}

func TestMarketEcologyOpportunityAbstentionMap_RiskReject(t *testing.T) {
	inputs := []OpportunityInput{
		{Category: CategoryRiskReject},
	}
	res := MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 1 {
		t.Fatalf("expected denominator 1, got %d", res.Denominator)
	}
	if res.Counts[CategoryRiskReject] != 1 {
		t.Fatalf("expected 1 RiskReject, got %d", res.Counts[CategoryRiskReject])
	}
}

func TestMarketEcologyOpportunityAbstentionMap_FewValid(t *testing.T) {
	inputs := []OpportunityInput{
		{Category: CategoryValidOpportunity},
		{Category: CategoryValidOpportunity},
		{Category: CategoryNoSignal},
	}
	res := MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 3 {
		t.Fatalf("expected denominator 3, got %d", res.Denominator)
	}
	if res.Counts[CategoryValidOpportunity] != 2 {
		t.Fatalf("expected 2 ValidOpportunity, got %d", res.Counts[CategoryValidOpportunity])
	}
	if res.Counts[CategoryNoSignal] != 1 {
		t.Fatalf("expected 1 NoSignal, got %d", res.Counts[CategoryNoSignal])
	}
}

func TestMarketEcologyOpportunityAbstentionMap_DuplicateReason(t *testing.T) {
	inputs := []OpportunityInput{
		{Category: CategoryDuplicateReason},
		{Category: CategoryDuplicateReason},
	}
	res := MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 2 {
		t.Fatalf("expected denominator 2, got %d", res.Denominator)
	}
	if res.Counts[CategoryDuplicateReason] != 2 {
		t.Fatalf("expected 2 DuplicateReason, got %d", res.Counts[CategoryDuplicateReason])
	}
}

func TestMarketEcologyOpportunityAbstentionMap_UnknownStatus(t *testing.T) {
	inputs := []OpportunityInput{
		{Category: CategoryUnknownStatus},
	}
	res := MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 1 {
		t.Fatalf("expected denominator 1, got %d", res.Denominator)
	}
	if res.Counts[CategoryUnknownStatus] != 1 {
		t.Fatalf("expected 1 UnknownStatus, got %d", res.Counts[CategoryUnknownStatus])
	}
}

func TestMarketEcologyOpportunityAbstentionMap_CrossCoinMisalign(t *testing.T) {
	inputs := []OpportunityInput{
		{Category: CategoryCrossCoinMisalign},
	}
	res := MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 1 {
		t.Fatalf("expected denominator 1, got %d", res.Denominator)
	}
	if res.Counts[CategoryCrossCoinMisalign] != 1 {
		t.Fatalf("expected 1 CrossCoinMisalign, got %d", res.Counts[CategoryCrossCoinMisalign])
	}
}

func TestMarketEcologyOpportunityAbstentionMap_Ratio(t *testing.T) {
	inputs := []OpportunityInput{
		{Category: CategoryValidOpportunity},
		{Category: CategoryValidOpportunity},
		{Category: CategoryNoSignal},
		{Category: CategoryNoSignal},
	}
	res := MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Ratios[CategoryValidOpportunity] != 0.5 {
		t.Fatalf("expected ratio 0.5 for ValidOpportunity, got %f", res.Ratios[CategoryValidOpportunity])
	}
	if res.Ratios[CategoryNoSignal] != 0.5 {
		t.Fatalf("expected ratio 0.5 for NoSignal, got %f", res.Ratios[CategoryNoSignal])
	}
}

func TestMarketEcologyOpportunityAbstentionMap_Empty(t *testing.T) {
	inputs := []OpportunityInput{}
	res := MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 0 {
		t.Fatalf("expected denominator 0, got %d", res.Denominator)
	}
	// All ratios should be zero
	for _, cat := range []OpportunityCategory{
		CategoryNoSignal,
		CategoryMissing,
		CategoryRiskReject,
		CategoryValidOpportunity,
		CategoryDuplicateReason,
		CategoryUnknownStatus,
		CategoryCrossCoinMisalign,
	} {
		if res.Ratios[cat] != 0 {
			t.Fatalf("expected ratio 0 for %s, got %f", cat, res.Ratios[cat])
		}
	}
}
