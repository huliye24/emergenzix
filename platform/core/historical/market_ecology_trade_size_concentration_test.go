package historical

import "testing"

func TestME23AnalyzeTradeSizeConcentrationBasics(t *testing.T) {
	thresholds := []int64{5, 10, 20}
	trades := []ME23TradeMetric{
		{Size: 3, Volume: 30},
		{Size: 7, Volume: 70},
		{Size: 15, Volume: 150},
	}
	res, err := ME23AnalyzeTradeSizeConcentration(trades, thresholds)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedFreq := map[int]int{0: 1, 1: 1, 2: 1}
	if len(res.Frequencies) != len(expectedFreq) {
		t.Fatalf("expected %d buckets, got %d", len(expectedFreq), len(res.Frequencies))
	}
	for idx, exp := range expectedFreq {
		if got := res.Frequencies[idx]; got != exp {
			t.Fatalf("bucket %d: expected %d, got %d", idx, exp, got)
		}
	}
	if r, ok := res.Shares[0]; !ok || r != 30/250.0 {
		t.Fatalf("bucket0 share expected %f, got %v", 30/250.0, r)
	}
	if r, ok := res.Shares[1]; !ok || r != 70/250.0 {
		t.Fatalf("bucket1 share expected %f, got %v", 70/250.0, r)
	}
	if r, ok := res.Shares[2]; !ok || r != 150/250.0 {
		t.Fatalf("bucket2 share expected %f, got %v", 150/250.0, r)
	}
	if res.HeadConcentrationRatio != 150/250.0 {
		t.Fatalf("head concentration ratio expected %f, got %f", 150/250.0, res.HeadConcentrationRatio)
	}
	if res.Unclassified != 0 {
		t.Fatalf("expected 0 unclassified, got %d", res.Unclassified)
	}
}

func TestME23AnalyzeTradeSizeConcentrationUnclassified(t *testing.T) {
	thresholds := []int64{5, 10}
	trades := []ME23TradeMetric{{Size: 12, Volume: 120}}
	res, err := ME23AnalyzeTradeSizeConcentration(trades, thresholds)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Unclassified != 1 {
		t.Fatalf("expected 1 unclassified, got %d", res.Unclassified)
	}
	if len(res.Frequencies) != 0 {
		t.Fatalf("expected no frequencies, got %v", res.Frequencies)
	}
}

func TestME23AnalyzeTradeSizeConcentrationInvalidThresholds(t *testing.T) {
	thresholds := []int64{5, 5, 10}
	trades := []ME23TradeMetric{{Size: 6, Volume: 60}}
	if _, err := ME23AnalyzeTradeSizeConcentration(trades, thresholds); err == nil {
		t.Fatalf("expected error for duplicate thresholds")
	}
}

func TestME23AnalyzeTradeSizeConcentrationInvalidTrade(t *testing.T) {
	thresholds := []int64{5, 10}
	trades := []ME23TradeMetric{{Size: -1, Volume: 10}}
	if _, err := ME23AnalyzeTradeSizeConcentration(trades, thresholds); err == nil {
		t.Fatalf("expected error for negative trade size")
	}
	trades = []ME23TradeMetric{{Size: 1, Volume: -5}}
	if _, err := ME23AnalyzeTradeSizeConcentration(trades, thresholds); err == nil {
		t.Fatalf("expected error for negative trade volume")
	}
}
