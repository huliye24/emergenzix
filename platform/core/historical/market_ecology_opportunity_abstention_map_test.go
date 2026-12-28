package historical

import (
	"testing"
)

func TestME31MarketEcologyOpportunityAbstentionMap_NoSignal(t *testing.T) {
	inputs := []ME31OpportunityInput{
		{Category: ME31CategoryNoSignal},
		{Category: ME31CategoryNoSignal},
		{Category: ME31CategoryNoSignal},
	}
	res := ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 3 {
		t.Fatalf("expected denominator 3, got %d", res.Denominator)
	}
	if res.Counts[ME31CategoryNoSignal] != 3 {
		t.Fatalf("expected 3 NoSignal, got %d", res.Counts[ME31CategoryNoSignal])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_Missing(t *testing.T) {
	inputs := []ME31OpportunityInput{
		{Category: ME31CategoryMissing},
		{Category: ME31CategoryMissing},
	}
	res := ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 2 {
		t.Fatalf("expected denominator 2, got %d", res.Denominator)
	}
	if res.Counts[ME31CategoryMissing] != 2 {
		t.Fatalf("expected 2 Missing, got %d", res.Counts[ME31CategoryMissing])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_RiskReject(t *testing.T) {
	inputs := []ME31OpportunityInput{
		{Category: ME31CategoryRiskReject},
	}
	res := ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 1 {
		t.Fatalf("expected denominator 1, got %d", res.Denominator)
	}
	if res.Counts[ME31CategoryRiskReject] != 1 {
		t.Fatalf("expected 1 RiskReject, got %d", res.Counts[ME31CategoryRiskReject])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_FewValid(t *testing.T) {
	inputs := []ME31OpportunityInput{
		{Category: ME31CategoryValidOpportunity},
		{Category: ME31CategoryValidOpportunity},
		{Category: ME31CategoryNoSignal},
	}
	res := ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 3 {
		t.Fatalf("expected denominator 3, got %d", res.Denominator)
	}
	if res.Counts[ME31CategoryValidOpportunity] != 2 {
		t.Fatalf("expected 2 ValidOpportunity, got %d", res.Counts[ME31CategoryValidOpportunity])
	}
	if res.Counts[ME31CategoryNoSignal] != 1 {
		t.Fatalf("expected 1 NoSignal, got %d", res.Counts[ME31CategoryNoSignal])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_DuplicateReason(t *testing.T) {
	inputs := []ME31OpportunityInput{
		{Category: ME31CategoryDuplicateReason},
		{Category: ME31CategoryDuplicateReason},
	}
	res := ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 2 {
		t.Fatalf("expected denominator 2, got %d", res.Denominator)
	}
	if res.Counts[ME31CategoryDuplicateReason] != 2 {
		t.Fatalf("expected 2 DuplicateReason, got %d", res.Counts[ME31CategoryDuplicateReason])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_UnknownStatus(t *testing.T) {
	inputs := []ME31OpportunityInput{
		{Category: ME31CategoryUnknownStatus},
	}
	res := ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 1 {
		t.Fatalf("expected denominator 1, got %d", res.Denominator)
	}
	if res.Counts[ME31CategoryUnknownStatus] != 1 {
		t.Fatalf("expected 1 UnknownStatus, got %d", res.Counts[ME31CategoryUnknownStatus])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_CrossCoinMisalign(t *testing.T) {
	inputs := []ME31OpportunityInput{
		{Category: ME31CategoryCrossCoinMisalign},
	}
	res := ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 1 {
		t.Fatalf("expected denominator 1, got %d", res.Denominator)
	}
	if res.Counts[ME31CategoryCrossCoinMisalign] != 1 {
		t.Fatalf("expected 1 CrossCoinMisalign, got %d", res.Counts[ME31CategoryCrossCoinMisalign])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_Ratio(t *testing.T) {
	inputs := []ME31OpportunityInput{
		{Category: ME31CategoryValidOpportunity},
		{Category: ME31CategoryValidOpportunity},
		{Category: ME31CategoryNoSignal},
		{Category: ME31CategoryNoSignal},
	}
	res := ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Ratios[ME31CategoryValidOpportunity] != 0.5 {
		t.Fatalf("expected ratio 0.5 for ValidOpportunity, got %f", res.Ratios[ME31CategoryValidOpportunity])
	}
	if res.Ratios[ME31CategoryNoSignal] != 0.5 {
		t.Fatalf("expected ratio 0.5 for NoSignal, got %f", res.Ratios[ME31CategoryNoSignal])
	}
}

func TestME31MarketEcologyOpportunityAbstentionMap_Empty(t *testing.T) {
	inputs := []ME31OpportunityInput{}
	res := ME31MarketEcologyOpportunityAbstentionMap(inputs)
	if res.Denominator != 0 {
		t.Fatalf("expected denominator 0, got %d", res.Denominator)
	}
	// All ratios should be zero
	for _, cat := range []ME31OpportunityCategory{
		ME31CategoryNoSignal,
		ME31CategoryMissing,
		ME31CategoryRiskReject,
		ME31CategoryValidOpportunity,
		ME31CategoryDuplicateReason,
		ME31CategoryUnknownStatus,
		ME31CategoryCrossCoinMisalign,
	} {
		if res.Ratios[cat] != 0 {
			t.Fatalf("expected ratio 0 for %s, got %f", cat, res.Ratios[cat])
		}
	}
}
