package historical

import (
	"testing"
)

func TestKILDA24MetricPositiveGain(t *testing.T) {
	baseline := KILDA24CreateDataset("baseline", []string{
		"alpha", "beta", "gamma", "delta", "epsilon",
	})
	enriched := KILDA24CreateDataset("enriched", []string{
		"alpha", "beta", "gamma", "delta", "epsilon",
		"zeta", "eta", "theta",
	})

	metric, err := KILDA24CompareBaselineEnriched(baseline, enriched)
	if err != nil {
		t.Fatalf("compare returned error: %v", err)
	}

	if !metric.GainPositive {
		t.Errorf("expected positive gain, got %+v", metric)
	}
	if metric.Gain <= 0 {
		t.Errorf("expected positive gain > 0, got %v", metric.Gain)
	}
	if metric.DataSizeRatio <= 1 {
		t.Errorf("expected data size ratio > 1 for enriched, got %v", metric.DataSizeRatio)
	}
}

func TestKILDA24MetricNegativeGain(t *testing.T) {
	baseline := KILDA24CreateDataset("baseline", []string{
		"a", "b", "c", "d", "e",
	})
	// enriched has fewer unique items due to duplicates and empty string
	enriched := KILDA24CreateDataset("enriched", []string{
		"a", "b", "c", "", "", "",
	})
	metric, err := KILDA24CompareBaselineEnriched(baseline, enriched)
	if err != nil {
		t.Fatalf("compare returned error: %v", err)
	}

	if metric.GainPositive {
		t.Errorf("expected non‑positive gain, got %+v", metric)
	}
	if metric.Gain > 0 {
		t.Errorf("expected gain <= 0, got %v", metric.Gain)
	}
}

func TestKILDA24Validation(t *testing.T) {
	if err := KILDA24Validate(nil); err == nil {
		t.Errorf("expected error for nil dataset")
	}
	empty := KILDA24CreateDataset("empty", []string{})
	if err := KILDA24Validate(empty); err == nil {
		t.Errorf("expected error for empty dataset")
	}
}
