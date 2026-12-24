package historical

import (
	"math"
	"testing"
)

func TestH199_ZeroVariance(t *testing.T) {
	pairs := []AntitheticPair{
		{Seed: 1, Design: "X", A: 1, B: 3},
		{Seed: 2, Design: "X", A: 2, B: 2},
	}
	m, err := AnalyzePairs(pairs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.PairMeanStd != 0 {
		t.Fatalf("expected zero std, got %v", m.PairMeanStd)
	}
	if m.Ratio != 0 {
		t.Fatalf("expected ratio 0, got %v", m.Ratio)
	}
}

func TestH199_IdenticalPairsVariances(t *testing.T) {
	pairs := []AntitheticPair{
		{Seed: 1, Design: "X", A: 1, B: 1},
		{Seed: 2, Design: "X", A: 3, B: 3},
		{Seed: 3, Design: "X", A: 2, B: 2},
	}
	m, err := AnalyzePairs(pairs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Ratio <= 1 {
		t.Fatalf("expected ratio > 1 for identical pairs, got %v", m.Ratio)
	}
}

func TestH199_ZeroDenominator(t *testing.T) {
	pairs := []AntitheticPair{
		{Seed: 1, Design: "X", A: 5, B: 5},
		{Seed: 2, Design: "X", A: 5, B: 5},
	}
	m, err := AnalyzePairs(pairs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !math.IsNaN(m.Ratio) {
		t.Fatalf("expected NaN ratio, got %v", m.Ratio)
	}
}

func TestH199_DuplicateSeedError(t *testing.T) {
	pairs := []AntitheticPair{
		{Seed: 1, Design: "X", A: 1, B: 2},
		{Seed: 1, Design: "X", A: 3, B: 4},
	}
	_, err := AnalyzePairs(pairs)
	if err == nil || err.Error() != "duplicate seed" {
		t.Fatalf("expected duplicate seed error, got %v", err)
	}
}

func TestH199_NonFiniteError(t *testing.T) {
	pairs := []AntitheticPair{
		{Seed: 1, Design: "X", A: math.Inf(1), B: 2},
		{Seed: 2, Design: "X", A: 3, B: 4},
	}
	_, err := AnalyzePairs(pairs)
	if err == nil || err.Error() != "nonfinite pair values" {
		t.Fatalf("expected nonfinite error, got %v", err)
	}
}

func TestH199_MinimumPairsError(t *testing.T) {
	pairs := []AntitheticPair{
		{Seed: 1, Design: "X", A: 1, B: 2},
	}
	_, err := AnalyzePairs(pairs)
	if err == nil || err.Error() != "at least two pairs required" {
		t.Fatalf("expected minimum pairs error, got %v", err)
	}
}

func TestH199_MixedDesignError(t *testing.T) {
	pairs := []AntitheticPair{
		{Seed: 1, Design: "X", A: 1, B: 2},
		{Seed: 2, Design: "Y", A: 3, B: 4},
	}
	_, err := AnalyzePairs(pairs)
	if err == nil || err.Error() != "mixed design statuses" {
		t.Fatalf("expected mixed design error, got %v", err)
	}
}

func TestH199_EmptyDesignError(t *testing.T) {
	pairs := []AntitheticPair{
		{Seed: 1, Design: "", A: 1, B: 2},
		{Seed: 2, Design: "", A: 3, B: 4},
	}
	_, err := AnalyzePairs(pairs)
	if err == nil || err.Error() != "empty design status" {
		t.Fatalf("expected empty design error, got %v", err)
	}
}

func TestMatchedAntitheticContract(t *testing.T) {
	p := []AntitheticPair{{1, "d", 1, 2}, {2, "d", 3, 4}}
	ids := []int64{1, 2}
	r, e := MatchedAntithetic("d", true, ids, p)
	if e != nil || r.PairVariance != 2 || r.Ratio != 2 || p[0].A != 1 {
		t.Fatal(r, e)
	}
	if _, e = MatchedAntithetic("d", false, ids, p); e == nil {
		t.Fatal("unverified")
	}
	p[0].Seed = 3
	if _, e = MatchedAntithetic("d", true, ids, p); e == nil {
		t.Fatal("misaligned")
	}
	p[0].Seed = 1
	p[0].A = math.MaxFloat64
	if _, e = MatchedAntithetic("d", true, ids, p); e == nil {
		t.Fatal("overflow")
	}
}

func TestMatchedAntitheticHandCalculation(t *testing.T) {
	p := []AntitheticPair{{1, "d", 1, 2}, {2, "d", 5, 0}, {3, "d", 3, 4}}
	r, e := MatchedAntithetic("d", true, []int64{3, 2, 1}, p)
	if e != nil || r.PairMeanMean != 2.5 || r.MarginalVarA != 4 || r.MarginalVarB != 4 || r.Covariance != -2 || r.PairVariance != 1 || r.Ratio != .5 {
		t.Fatal(r, e)
	}
}
