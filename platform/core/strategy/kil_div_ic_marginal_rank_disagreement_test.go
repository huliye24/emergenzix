package strategy

import "testing"

func TestKILDIV06ComputeDisagreement(t *testing.T) {
	candidates := []string{"A", "B", "C"}
	ic := []float64{0.9, 0.8, 0.7}
	marg := []float64{0.9, 0.8, 0.7}
	res, err := KILDIV06ComputeDisagreement(candidates, ic, marg, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.MaxRankDiff != 0 || res.MeanRankDiff != 0 {
		t.Errorf("expected zero diff, got %+v", res)
	}
	if res.TopKOverlap != 2 {
		t.Errorf("expected topK overlap 2, got %d", res.TopKOverlap)
	}

	// reversed ranking
	marg2 := []float64{0.7, 0.8, 0.9}
	res2, _ := KILDIV06ComputeDisagreement(candidates, ic, marg2, 2)
	if res2.MaxRankDiff != 2 {
		t.Errorf("expected max diff 2, got %d", res2.MaxRankDiff)
	}
	expectedMean := (2.0 + 0.0 + 2.0) / 3.0
	if res2.MeanRankDiff != expectedMean {
		t.Errorf("expected mean %v, got %v", expectedMean, res2.MeanRankDiff)
	}
	if res2.TopKOverlap != 1 {
		t.Errorf("expected topK overlap 1, got %d", res2.TopKOverlap)
	}

	// tie breaker should keep deterministic order
	icTie := []float64{0.9, 0.9, 0.7}
	margTie := []float64{0.7, 0.9, 0.9}
	resTie, _ := KILDIV06ComputeDisagreement(candidates, icTie, margTie, 2)
	if resTie.RankDiffs["A"] != 0 || resTie.RankDiffs["B"] != 0 {
		t.Errorf("tie breaker failed, diffs: %+v", resTie.RankDiffs)
	}

	// length mismatch error
	if _, err := KILDIV06ComputeDisagreement(candidates, ic, marg2[:2], 2); err == nil {
		t.Errorf("expected error on length mismatch")
	}

	// k bigger than candidate count
	resBigK, _ := KILDIV06ComputeDisagreement(candidates, ic, marg2, 10)
	if resBigK.TopKOverlap != 2 {
		t.Errorf("expected overlap 2, got %d", resBigK.TopKOverlap)
	}
}
