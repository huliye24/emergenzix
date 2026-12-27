package historical

import (
	"math"
	"testing"
)

func kildnedn21BoolPtr(b bool) *bool { return &b }

// Test perfect calibration: confidence equals accuracy.
func TestKILDNEDN21PerfectCalibration(t *testing.T) {
	forecasts := []KILDNEDN21Forecast{
		{ID: "1", Confidence: 0.8, Correct: kildnedn21BoolPtr(true)},
		{ID: "2", Confidence: 0.2, Correct: kildnedn21BoolPtr(false)},
		{ID: "3", Confidence: 0.5, Correct: kildnedn21BoolPtr(true)},
		{ID: "4", Confidence: 0.5, Correct: kildnedn21BoolPtr(false)},
	}
	rep, err := KILDNEDN21ComputeCensus(forecasts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.BrierScore < 0 || rep.BrierScore > 1 {
		t.Fatalf("brier out of range: %v", rep.BrierScore)
	}
	if rep.OverconfidentErrorRate < 0 || rep.OverconfidentErrorRate > 1 {
		t.Fatalf("overconfident error rate out of range: %v", rep.OverconfidentErrorRate)
	}
	if rep.MeanAccuracy != 0.5 {
		t.Fatalf("expected mean accuracy 0.5 got %v", rep.MeanAccuracy)
	}
}

func TestKILDNEDN21AllConfidentlyWrong(t *testing.T) {
	forecasts := []KILDNEDN21Forecast{
		{ID: "1", Confidence: 0.9, Correct: kildnedn21BoolPtr(false)},
		{ID: "2", Confidence: 0.95, Correct: kildnedn21BoolPtr(false)},
	}
	rep, err := KILDNEDN21ComputeCensus(forecasts)
	if err != nil {
		t.Fatal(err)
	}
	if rep.BrierScore != 1 {
		t.Fatalf("expected brier 1 got %v", rep.BrierScore)
	}
	if rep.OverconfidentErrorRate != 1 {
		t.Fatalf("expected overconfident rate 1 got %v", rep.OverconfidentErrorRate)
	}
}

func TestKILDNEDN21NoAnswered(t *testing.T) {
	forecasts := []KILDNEDN21Forecast{
		{ID: "1", Confidence: 0.7, Correct: nil},
		{ID: "2", Confidence: 0.3, Correct: nil},
	}
	rep, err := KILDNEDN21ComputeCensus(forecasts)
	if err != nil {
		t.Fatal(err)
	}
	if !math.IsNaN(rep.BrierScore) {
		t.Fatalf("expected NaN brier")
	}
}

func TestKILDNEDN21DuplicateAndIdenticalBins(t *testing.T) {
	forecasts := []KILDNEDN21Forecast{
		{ID: "1", Confidence: 0.1, Correct: kildnedn21BoolPtr(true)},
		{ID: "1_dup", Confidence: 0.1, Correct: kildnedn21BoolPtr(true)},
		{ID: "2", Confidence: 0.4, Correct: kildnedn21BoolPtr(false)},
		{ID: "3", Confidence: 0.4, Correct: kildnedn21BoolPtr(false)},
	}
	rep, err := KILDNEDN21ComputeCensus(forecasts)
	if err != nil {
		t.Fatal(err)
	}
	binStat := rep.BinStats["[0.25,0.50)"]
	if binStat.Count != 2 {
		t.Fatalf("expected count 2 got %d", binStat.Count)
	}
}

func TestKILDNEDN21FiniteGuard(t *testing.T) {
	forecasts := []KILDNEDN21Forecast{
		{ID: "1", Confidence: math.NaN(), Correct: kildnedn21BoolPtr(true)},
	}
	_, err := KILDNEDN21ComputeCensus(forecasts)
	if err == nil {
		t.Fatalf("expected error for NaN confidence")
	}
}
