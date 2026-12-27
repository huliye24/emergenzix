package strategy

import (
	"math"
	"testing"
)

func TestKILMDP07ShapeConsistency(t *testing.T) {
	gamma := 0.9
	shaper, err := KILMDP07NewKILMDP07RewardShaper(gamma)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	returns := []float64{1, 2, 3}
	potentials := []float64{1.0, 0.8, 0.5, 0.0} // terminal zero
	shaped, err := shaper.ShapeEpisode(returns, potentials)
	if err != nil {
		t.Fatalf("shape error: %v", err)
	}
	if !KILMDP07VerifyTelescoping(returns, shaped, gamma, potentials) {
		t.Fatalf("telescoping identity failed")
	}
}

func TestKILMDP07GammaZeroOne(t *testing.T) {
	gammaZero := 0.0
	shaperZero, _ := KILMDP07NewKILMDP07RewardShaper(gammaZero)
	returns := []float64{1, 2}
	potentials := []float64{1.0, 0.5, 0.0}
	shapedZero, _ := shaperZero.ShapeEpisode(returns, potentials)
	if len(shapedZero) != len(returns) {
		t.Fatalf("length mismatch")
	}
	for i, v := range shapedZero {
		if v != returns[i] {
			t.Fatalf("gamma zero: expected %v but got %v", returns[i], v)
		}
	}

	gammaOne := 1.0
	shaperOne, _ := KILMDP07NewKILMDP07RewardShaper(gammaOne)
	shapedOne, _ := shaperOne.ShapeEpisode(returns, potentials)
	expected := []float64{1 + (0.5 - 1.0), 2 + (0.0 - 0.5)}
	for i, v := range shapedOne {
		if v != expected[i] {
			t.Fatalf("gamma one mismatch at %d: expected %v got %v", i, expected[i], v)
		}
	}
}

func TestKILMDP07TerminalNonZeroRejected(t *testing.T) {
	gamma := 0.9
	shaper, _ := KILMDP07NewKILMDP07RewardShaper(gamma)
	returns := []float64{1, 2}
	potentials := []float64{1.0, 0.5, 0.3} // terminal not zero
	_, err := shaper.ShapeEpisode(returns, potentials)
	if err == nil {
		t.Fatalf("expected error for non‑zero terminal potential")
	}
}

func TestKILMDP07NegativeRewardHandling(t *testing.T) {
	gamma := 0.5
	shaper, _ := KILMDP07NewKILMDP07RewardShaper(gamma)
	returns := []float64{-1, -2}
	potentials := []float64{0.0, 0.2, 0.0}
	shaped, err := shaper.ShapeEpisode(returns, potentials)
	if err != nil {
		t.Fatalf("error: %v", err)
	}
	expected := []float64{-1 + gamma*(0.2-0.0), -2 + gamma*(0.0-0.2)}
	for i, v := range shaped {
		if v != expected[i] {
			t.Fatalf("negative reward mismatch %d: expected %v got %v", i, expected[i], v)
		}
	}
}

func TestKILMDP07FiniteOverflow(t *testing.T) {
	gamma := 0.9
	shaper, _ := KILMDP07NewKILMDP07RewardShaper(gamma)
	// Use large numbers but within float64 range
	returns := []float64{1e308, -1e308}
	potentials := []float64{1e308, -1e308, 0.0}
	shaped, err := shaper.ShapeEpisode(returns, potentials)
	if err != nil {
		t.Fatalf("expected no overflow error: %v", err)
	}
	for _, v := range shaped {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			t.Fatalf("overflow detected in shaped reward %v", v)
		}
	}
}

func TestKILMDP07RankingEquality(t *testing.T) {
	gamma := 0.9
	shaper, _ := KILMDP07NewKILMDP07RewardShaper(gamma)
	episodes := map[string]struct {
		returns    []float64
		potentials []float64
	}{
		"A": {returns: []float64{1, 2}, potentials: []float64{1.0, 0.5, 0.0}},
		"B": {returns: []float64{1, 2, 3}, potentials: []float64{1.0, 0.8, 0.5, 0.2, 0.0}},
		"C": {returns: []float64{1, 2, 3, 4}, potentials: []float64{1.0, 0.9, 0.8, 0.7, 0.6, 0.0}},
	}
	ids := []string{"A", "B", "C"}
	origSums := []float64{KILMDP07SumOriginal(episodes["A"].returns), KILMDP07SumOriginal(episodes["B"].returns), KILMDP07SumOriginal(episodes["C"].returns)}
	shapedSums := []float64{}
	for _, key := range ids {
		shaped, _ := shaper.ShapeEpisode(episodes[key].returns, episodes[key].potentials)
		shapedSums = append(shapedSums, KILMDP07SumShaped(shaped))
	}
	rankedOrig := KILMDP07RankEpisodes(ids, origSums)
	rankedShaped := KILMDP07RankEpisodes(ids, shapedSums)
	if len(rankedOrig) != len(rankedShaped) {
		t.Fatalf("ranking length mismatch")
	}
	for i, id := range rankedOrig {
		if id != rankedShaped[i] {
			t.Fatalf("ranking mismatch after shaping: %v vs %v", rankedOrig, rankedShaped)
		}
	}
}
