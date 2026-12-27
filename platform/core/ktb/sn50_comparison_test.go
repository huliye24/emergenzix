package ktb

import (
	"testing"
)

func TestCompareSynthScoresBasic(t *testing.T) {
	key := SampleKey{Currency: "BTC", Start: 1, Period: "1h", Version: "v1", PathDigest: "abc"}
	samples := []Sample{{Key: key, Scores: map[int]float64{0: 10, 1: 12, 2: 9}}}
	externalSources := make(map[SampleKey]float64)
	externalSources[key] = 8
	externalCount := make(map[SampleKey]int)
	externalCount[key] = 20
	res, err := CompareSynthScores(samples, externalSources, externalCount)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.AvgImprovement != 5 {
		t.Fatalf("expected avg improvement 5, got %v", res.AvgImprovement)
	}
}
