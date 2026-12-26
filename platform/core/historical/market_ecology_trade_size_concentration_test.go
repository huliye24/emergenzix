package historical

import "testing"

func TestAnalyzeTradeSizeConcentrationBasics(t *testing.T) {
	thresholds := []int64{5, 10, 20}
	trades := []TradeMetric{
		{Size: 3, Volume: 30},
		{Size: 7, Volume: 70},
		{Size: 15, Volume: 150},
	}
	res, err := AnalyzeTradeSizeConcentration(trades, thresholds)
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
	totalVol := 30 + 70 + 150 // 250
	if r, ok := res.Shares[0]; !ok || r != 30/float64(totalVol) {
		t.Fatalf("bucket0 share expected %f, got %v", 30/float64(totalVol), r)
	}
	if r, ok := res.Shares[1]; !ok || r != 70/float64(totalVol) {
		t.Fatalf("bucket1 share expected %f, got %v", 70/float64(totalVol), r)
	}
	if r, ok := res.Shares[2]; !ok || r != 150/float64(totalVol) {
		t.Fatalf("bucket2 share expected %f, got %v", 150/float64(totalVol), r)
	}
	if res.HeadConcentrationRatio != 150/float64(totalVol) {
		t.Fatalf("head concentration ratio expected %f, got %f", 150/float64(totalVol), res.HeadConcentrationRatio)
	}
	if res.Unclassified != 0 {
		t.Fatalf("expected 0 unclassified, got %d", res.Unclassified)
	}
}

func TestAnalyzeTradeSizeConcentrationUnclassified(t *testing.T) {
	thresholds := []int64{5, 10}
	trades := []TradeMetric{{Size: 12, Volume: 120}}
	res, err := AnalyzeTradeSizeConcentration(trades, thresholds)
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

func TestAnalyzeTradeSizeConcentrationInvalidThresholds(t *testing.T) {
	thresholds := []int64{5, 5, 10}
	trades := []TradeMetric{{Size: 6, Volume: 60}}
	if _, err := AnalyzeTradeSizeConcentration(trades, thresholds); err == nil {
		t.Fatalf("expected error for duplicate thresholds")
	}
}

func TestAnalyzeTradeSizeConcentrationInvalidTrade(t *testing.T) {
	thresholds := []int64{5, 10}
	trades := []TradeMetric{{Size: -1, Volume: 10}}
	if _, err := AnalyzeTradeSizeConcentration(trades, thresholds); err == nil {
		t.Fatalf("expected error for negative trade size")
	}
	trades = []TradeMetric{{Size: 1, Volume: -5}}
	if _, err := AnalyzeTradeSizeConcentration(trades, thresholds); err == nil {
		t.Fatalf("expected error for negative trade volume")
	}
}
