package strategy

import (
	"testing"
	"time"
)

const KILFE14fe14DummyHash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func TestKILFE14NewKILFEHypothesisContractValid(t *testing.T) {
	start := time.Now()
	end := start.Add(24 * time.Hour)
	metrics := map[string]float64{"risk": 0.8}
	h, err := KILFE14NewKILFEHypothesisContract(
		KILFE14fe14DummyHash,
		KILFE14fe14DummyHash,
		"When volatility increases, returns decline.",
		KILFE14KILFEEffectNegative,
		KILFE14KILFEComparatorBelow,
		start,
		end,
		metrics,
		"",
		1000,
		[]string{"evid1"},
	)
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if h.Hash != KILFE14fe14DummyHash {
		t.Fatalf("hash mismatch %q", h.Hash)
	}
}

func TestKILFE14NewKILFEHypothesisContractMissingHash(t *testing.T) {
	start := time.Now()
	end := start.Add(24 * time.Hour)
	metrics := map[string]float64{"risk": 0.8}
	_, err := KILFE14NewKILFEHypothesisContract(
		"",
		KILFE14fe14DummyHash,
		"statement",
		KILFE14KILFEEffectPositive,
		KILFE14KILFEComparatorAbove,
		start,
		end,
		metrics,
		"",
		10,
		[]string{"evid1"},
	)
	if err == nil {
		t.Fatal("expected error for missing hash")
	}
}

func TestKILFE14NewKILFEHypothesisContractDuplicateEvidence(t *testing.T) {
	start := time.Now()
	end := start.Add(24 * time.Hour)
	metrics := map[string]float64{"risk": 0.8}
	_, err := KILFE14NewKILFEHypothesisContract(
		KILFE14fe14DummyHash,
		KILFE14fe14DummyHash,
		"stmt",
		KILFE14KILFEEffectPositive,
		KILFE14KILFEComparatorAbove,
		start,
		end,
		metrics,
		"",
		10,
		[]string{"evid1", "evid1"},
	)
	if err == nil {
		t.Fatal("expected error for duplicate evidence ids")
	}
}

func TestKILFE14NewKILFEHypothesisContractUnknownMetric(t *testing.T) {
	start := time.Now()
	end := start.Add(24 * time.Hour)
	metrics := map[string]float64{"unknown": 1.0}
	_, err := KILFE14NewKILFEHypothesisContract(
		KILFE14fe14DummyHash,
		KILFE14fe14DummyHash,
		"stmt",
		KILFE14KILFEEffectPositive,
		KILFE14KILFEComparatorAbove,
		start,
		end,
		metrics,
		"",
		10,
		[]string{"evid1"},
	)
	if err == nil {
		t.Fatal("expected error for unknown metric key")
	}
}

func TestKILFE14NewKILFEHypothesisContractInvalidEffect(t *testing.T) {
	start := time.Now()
	end := start.Add(24 * time.Hour)
	metrics := map[string]float64{"risk": 0.8}
	_, err := KILFE14NewKILFEHypothesisContract(
		KILFE14fe14DummyHash,
		KILFE14fe14DummyHash,
		"stmt",
		KILFE14KILFEEffect("sideways"),
		KILFE14KILFEComparatorAbove,
		start,
		end,
		metrics,
		"",
		10,
		[]string{"evid1"},
	)
	if err == nil {
		t.Fatal("expected error for invalid effect")
	}
}

func TestKILFE14NewKILFEHypothesisContractStartAfterEnd(t *testing.T) {
	start := time.Now()
	end := start.Add(-1 * time.Hour)
	metrics := map[string]float64{"risk": 0.8}
	_, err := KILFE14NewKILFEHypothesisContract(
		KILFE14fe14DummyHash,
		KILFE14fe14DummyHash,
		"stmt",
		KILFE14KILFEEffectPositive,
		KILFE14KILFEComparatorAbove,
		start,
		end,
		metrics,
		"",
		10,
		[]string{"evid1"},
	)
	if err == nil {
		t.Fatal("expected error for start after end")
	}
}

func TestKILFE14NewKILFEHypothesisContractHashLength(t *testing.T) {
	start := time.Now()
	end := start.Add(24 * time.Hour)
	metrics := map[string]float64{"risk": 0.8}
	shortHash := "short"
	_, err := KILFE14NewKILFEHypothesisContract(
		shortHash,
		KILFE14fe14DummyHash,
		"stmt",
		KILFE14KILFEEffectPositive,
		KILFE14KILFEComparatorAbove,
		start,
		end,
		metrics,
		"",
		10,
		[]string{"evid1"},
	)
	if err == nil {
		t.Fatal("expected error for invalid hash length")
	}
}
