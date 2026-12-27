package strategy

import (
	"math"
	"testing"
)

// TestSummarizeEfficiency verifies that SummarizeEfficiency aggregates
// metrics deterministically.
func TestKILNE24SummarizeEfficiency(t *testing.T) {
	results := map[string]KILNE24ExperimentResult{
		"RandomGrammar": {
			Trials:                  100,
			ValidProposals:          70,
			DuplicateCandidates:     10,
			AcceptedOOSContribution: 200.0,
			CostPerCandidate:        0.05,
			ArchiveDiversity:        0.8,
			CacheHits:               5,
		},
		"TypedGP": {
			Trials:                  80,
			ValidProposals:          60,
			DuplicateCandidates:     15,
			AcceptedOOSContribution: 250.0,
			CostPerCandidate:        0.04,
			ArchiveDiversity:        0.9,
			CacheHits:               8,
		},
		"GPTOSS": {
			Trials:              120,
			ValidProposals:      90,
			DuplicateCandidates: 20,
			// Unknown cost per candidate.
			AcceptedOOSContribution: 300.0,
			CostPerCandidate:        -1.0,
			ArchiveDiversity:        0.7,
			CacheHits:               6,
		},
		"FE+:NE": {
			Trials:                  90,
			ValidProposals:          -1, // unknown valid count
			DuplicateCandidates:     5,
			AcceptedOOSContribution: 180.0,
			CostPerCandidate:        0.06,
			ArchiveDiversity:        -1, // unknown diversity
			CacheHits:               4,
		},
	}

	stats := KILNE24SummarizeEfficiency(results)
	if stats.TotalTrials != 100+80+120+90 {
		t.Fatalf("expected TotalTrials %d, got %d", 100+80+120+90, stats.TotalTrials)
	}
	if stats.TotalValid != 70+60+90 { // FE+NE unknown omitted
		t.Fatalf("expected TotalValid %d, got %d", 70+60+90, stats.TotalValid)
	}
	if stats.TotalDuplicates != 10+15+20+5 {
		t.Fatalf("expected TotalDuplicates %d, got %d", 10+15+20+5, stats.TotalDuplicates)
	}
	expectedAccepted := 200.0 + 250.0 + 300.0 + 180.0
	if stats.TotalAccepted != expectedAccepted {
		t.Fatalf("expected TotalAccepted %.1f, got %.1f", expectedAccepted, stats.TotalAccepted)
	}
	expectedCost := 100*0.05 + 80*0.04 + 90*0.06 // GPTOSS ignored due to -1
	if stats.TotalCost != expectedCost {
		t.Fatalf("expected TotalCost %.2f, got %.2f", expectedCost, stats.TotalCost)
	}
	if math.Abs(stats.TotalDiversity-(0.8+0.9+0.7)) > 1e-12 { // FE+NE omitted
		t.Fatalf("expected TotalDiversity %.1f, got %.1f", 0.8+0.9+0.7, stats.TotalDiversity)
	}
	if stats.TotalCacheHits != 5+8+6+4 {
		t.Fatalf("expected TotalCacheHits %d, got %d", 5+8+6+4, stats.TotalCacheHits)
	}

	// Derived ratios
	if stats.ValidProposalRatio <= 0 || stats.ValidProposalRatio > 1 {
		t.Fatalf("ValidProposalRatio out of range: %f", stats.ValidProposalRatio)
	}
	if stats.DuplicateRatio < 0 || stats.DuplicateRatio > 1 {
		t.Fatalf("DuplicateRatio out of range: %f", stats.DuplicateRatio)
	}
	if stats.AvgCostPerCandidate <= 0 {
		t.Fatalf("AvgCostPerCandidate should be positive, got %f", stats.AvgCostPerCandidate)
	}

	// Simple sanity check on report string
	rpt := KILNE24GenerateReport(stats)
	if rpt == "" {
		t.Fatalf("GenerateReport returned empty string")
	}
}
