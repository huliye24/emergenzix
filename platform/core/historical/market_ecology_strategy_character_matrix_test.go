package historical

import (
	"testing"
	"time"
)

func TestMarketEcologyMatrixBasic(t *testing.T) {
	start := time.Now().Add(-time.Hour)
	end := time.Now()
	k := Key{StrategyID: "S1", StrategyVersion: "v1", AssetProfile: "A1", MarketStatus: "bull", Start: start, End: end}

	m := NewMarketEcologyStrategyCharacterMatrix(1)

	// Add first result with positive diff.
	if err := m.AddResult(PairedResult{Key: k, CandidateNet: 10.0, BaselineNet: 5.0, Evidence: "e1", Cost: 1.0}); err != nil {
		t.Fatalf("AddResult failed: %v", err)
	}
	// Add second result with zero diff.
	if err := m.AddResult(PairedResult{Key: k, CandidateNet: 8.0, BaselineNet: 8.0, Evidence: "e2", Cost: 2.0}); err != nil {
		t.Fatalf("AddResult failed: %v", err)
	}

	m.Finalize()
	statsMap := m.GetStats()
	us, ok := statsMap[k]
	if !ok {
		t.Fatalf("expected stats for key to exist")
	}
	if us.Count != 2 {
		t.Errorf("expected Count 2, got %d", us.Count)
	}
	expectedMean := (5.0 + 0.0) / 2.0
	if us.MeanDifference != expectedMean {
		t.Errorf("expected MeanDifference %v, got %v", expectedMean, us.MeanDifference)
	}
	if us.NegativeCount != 0 {
		t.Errorf("expected NegativeCount 0, got %d", us.NegativeCount)
	}
	if us.Cost != 3.0 {
		t.Errorf("expected Cost 3.0, got %v", us.Cost)
	}
	// Only zero diff is not the case for all results, so SameSampleComparison should be false.
	if us.SameSampleComparison != false {
		t.Errorf("expected SameSampleComparison false, got %v", us.SameSampleComparison)
	}
}

func TestDuplicateKeyRejected(t *testing.T) {
	k := Key{StrategyID: "S2", StrategyVersion: "v1", AssetProfile: "A2", MarketStatus: "bear", Start: time.Now(), End: time.Now()}
	m := NewMarketEcologyStrategyCharacterMatrix(1)
	if err := m.AddResult(PairedResult{Key: k, CandidateNet: 1, BaselineNet: 1, Evidence: "e", Cost: 0}); err != nil {
		t.Fatalf("first AddResult failed: %v", err)
	}
	if err := m.AddResult(PairedResult{Key: k, CandidateNet: 2, BaselineNet: 2, Evidence: "e", Cost: 0}); err == nil {
		t.Fatalf("duplicate AddResult should have failed but succeeded")
	}
}

func TestZeroDiffSameSampleComparison(t *testing.T) {
	k := Key{StrategyID: "S3", StrategyVersion: "v1", AssetProfile: "A3", MarketStatus: "neutral", Start: time.Now(), End: time.Now()}
	m := NewMarketEcologyStrategyCharacterMatrix(1)
	if err := m.AddResult(PairedResult{Key: k, CandidateNet: 5, BaselineNet: 5, Evidence: "e", Cost: 0}); err != nil {
		t.Fatalf("AddResult failed: %v", err)
	}
	if err := m.AddResult(PairedResult{Key: k, CandidateNet: 5, BaselineNet: 5, Evidence: "other", Cost: 0}); err != nil {
		t.Fatalf("second AddResult failed: %v", err)
	}
	m.Finalize()
	us := m.GetStats()[k]
	if !us.SameSampleComparison {
		t.Errorf("expected SameSampleComparison true, got false")
	}
}
