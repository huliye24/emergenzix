package historical

import (
	"math"
	"testing"
)

func TestFixedThresholdStatsCounts(t *testing.T) {
	scores := []float64{0.7, 0.2, 0.8, 0.1}
	labels := []bool{true, false, true, false}
	res := FixedThresholdStats(scores, labels, 0.5)
	if res.TP != 2 || res.FP != 0 || res.TN != 2 || res.FN != 0 {
		t.Fatalf("unexpected counts: %+v", res)
	}
	if res.Precision != "1" || res.Recall != "1" {
		t.Fatalf("expected precision/recall 1, got %s/%s", res.Precision, res.Recall)
	}
}

func TestFixedThresholdStatsRecallUnknown(t *testing.T) {
	scores := []float64{0.1, 0.2}
	labels := []bool{false, false}
	res := FixedThresholdStats(scores, labels, 0.5)
	if res.TP != 0 || res.FP != 0 || res.TN != 2 || res.FN != 0 {
		t.Fatalf("unexpected counts: %+v", res)
	}
	if res.Recall != "UNKNOWN" {
		t.Fatalf("expected recall UNKNOWN, got %s", res.Recall)
	}
	if res.Precision != "UNKNOWN" {
		t.Fatalf("expected precision UNKNOWN, got %s", res.Precision)
	}
}

func TestFixedThresholdStatsNonFinite(t *testing.T) {
	scores := []float64{0.7, math.NaN()}
	labels := []bool{true, false}
	res := FixedThresholdStats(scores, labels, 0.5)
	if res.TP != 0 || res.FP != 0 || res.TN != 0 || res.FN != 0 {
		t.Fatalf("expected zero counts on NaN input, got %+v", res)
	}
	if res.Precision != "UNKNOWN" || res.Recall != "UNKNOWN" {
		t.Fatalf("expected UNKNOWN on NaN input, got precision %s recall %s", res.Precision, res.Recall)
	}
}

// Non-finite thresholds cannot silently classify all inputs negative.
func TestFixedThresholdStatsSprintThreshold(t *testing.T) {
	for _, q := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		r := FixedThresholdStats([]float64{1, 2}, []bool{true, false}, q)
		if r.Precision != "UNKNOWN" || r.Recall != "UNKNOWN" || r.TP+r.TN+r.FP+r.FN != 0 {
			t.Errorf("invalid threshold accepted: %+v", r)
		}
	}
}
func TestFixedThresholdStatsSprintTies(t *testing.T) {
	x := []float64{.5, .5, .1, .1}
	y := []bool{true, false, true, false}
	r := FixedThresholdStats(x, y, .5)
	if r.TP != 1 || r.FP != 1 || r.TN != 1 || r.FN != 1 || r.Precision != "0.5" || r.Recall != "0.5" {
		t.Fatalf("%+v", r)
	}
	if x[0] != .5 || !y[0] || y[1] {
		t.Fatal("mutated")
	}
}

func TestFixedThresholdStatsSprintDenominators(t *testing.T) {
	r := FixedThresholdStats([]float64{1, 2, 3}, []bool{true, false, true}, 2)
	if r.Status != "OK" || r.ValidSamples != 3 || r.PrecisionDenominator != 2 || r.RecallDenominator != 2 || r.SampleCount != 3 || r.LabelCount != 3 || r.Precision != "0.5" || r.Recall != "0.5" {
		t.Fatalf("%+v", r)
	}
	r = FixedThresholdStats([]float64{1, 2}, []bool{true}, .5)
	if r.Status != "INVALID" || r.ValidSamples != 0 || r.SampleCount != 2 || r.LabelCount != 1 || r.PrecisionDenominator != 0 || r.RecallDenominator != 0 {
		t.Fatalf("%+v", r)
	}
	r = FixedThresholdStats(nil, nil, .5)
	if r.Status != "EMPTY" || r.Precision != "UNKNOWN" || r.Recall != "UNKNOWN" {
		t.Fatalf("%+v", r)
	}
}
