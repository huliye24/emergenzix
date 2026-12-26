package kilne

import (
	"strings"
	"testing"
)

func candidateFor(t *testing.T, genomeID string, seed int64, f FitnessVector) Candidate {
	t.Helper()
	g := sampleGenome()
	g.GenomeID = genomeID
	g.Generation = 1
	if err := g.Validate(); err != nil {
		t.Fatal(err)
	}
	h, err := g.Hash()
	if err != nil {
		t.Fatal(err)
	}
	b := TrialBinding{
		GenomeSHA256: h, DataVersion: "synthetic-v0", Split: SplitSearch,
		CostRiskVersion: strings.Repeat("b", 64), BaselineID: "zero", Seed: seed,
		CodeTree: strings.Repeat("c", 40), EvaluatorVersion: "eval-v0",
	}
	id, err := TrialIDFor(b)
	if err != nil {
		t.Fatal(err)
	}
	res := TrialResult{TrialID: id, GenomeSHA256: h, Status: TrialStatusEvaluated, Fitness: f}
	if err := res.Validate(); err != nil {
		t.Fatal(err)
	}
	return Candidate{Genome: g, TrialID: id, Result: res}
}

func TestParetoDominanceAndRanks(t *testing.T) {
	a := candidateFor(t, "g-a", 1, FitForTest(0.2, 0.1, 0.05, 0.8, 0.1, 100, 8))
	b := candidateFor(t, "g-b", 2, FitForTest(0.3, 0.2, 0.05, 0.8, 0.1, 100, 8))
	c := candidateFor(t, "g-c", 3, FitForTest(0.1, 0.2, 0.05, 0.8, 0.1, 100, 8))
	if Dominates(c, a) {
		t.Fatal("c should not dominate a")
	}
	if !Dominates(a, c) {
		t.Fatal("expected a to dominate c")
	}
	front := ParetoFront([]Candidate{a, b, c})
	if len(front) != 2 {
		t.Fatalf("front size=%d", len(front))
	}
	ranks := ParetoRanks([]Candidate{a, b, c})
	ah, _ := a.Genome.Hash()
	bh, _ := b.Genome.Hash()
	ch, _ := c.Genome.Hash()
	if ranks[ah] != 1 || ranks[bh] != 1 || ranks[ch] != 2 {
		t.Fatalf("bad ranks: %+v", ranks)
	}
}

func TestMAPElitesArchiveRetainsDiversityAndDeterministicEvictions(t *testing.T) {
	rules := DefaultSelectionRules()
	archive, err := NewMAPArchive(rules)
	if err != nil {
		t.Fatal(err)
	}
	a := candidateFor(t, "g-a", 1, FitForTest(0.2, 0.1, 0.05, 0.8, 0.1, 100, 8))
	b := candidateFor(t, "g-b", 2, FitForTest(0.3, 0.1, 0.05, 0.8, 0.1, 100, 8)) // dominates a
	c := candidateFor(t, "g-c", 3, FitForTest(0.1, 0.2, 0.05, 0.8, 0.1, 100, 8)) // worse in same niche
	descTrend := BehaviorDescriptor{MarketState: "trend", HoldingBucket: 1, TurnoverBucket: 2}
	descRange := BehaviorDescriptor{MarketState: "range", HoldingBucket: 2, TurnoverBucket: 3}
	u1, err := archive.Update(a, descTrend)
	if err != nil || u1.Action != "insert" {
		t.Fatalf("u1=%+v err=%v", u1, err)
	}
	u2, err := archive.Update(b, descTrend)
	if err != nil || u2.Action != "replace" || u2.EvictedSHA256 == "" {
		t.Fatalf("u2=%+v err=%v", u2, err)
	}
	u3, err := archive.Update(c, descTrend)
	if err != nil || u3.Action != "keep" {
		t.Fatalf("u3=%+v err=%v", u3, err)
	}
	u4, err := archive.Update(c, descRange)
	if err != nil || u4.Action != "insert" {
		t.Fatalf("u4=%+v err=%v", u4, err)
	}
	if archive.Coverage() != 2 {
		t.Fatalf("coverage=%d", archive.Coverage())
	}
	if len(archive.Updates) != 4 {
		t.Fatalf("updates=%d", len(archive.Updates))
	}
	// Duplicate descriptors remain stable.
	u5, err := archive.Update(b, descTrend)
	if err != nil {
		t.Fatal(err)
	}
	if u5.Action != "keep" {
		t.Fatalf("duplicate update action=%s", u5.Action)
	}
}

func TestSelectIgnoresInvalidAndUpdatesArchive(t *testing.T) {
	rules := DefaultSelectionRules()
	a := candidateFor(t, "g-a", 1, FitForTest(0.2, 0.1, 0.05, 0.8, 0.1, 100, 8))
	b := candidateFor(t, "g-b", 2, FitForTest(0.25, 0.15, 0.05, 0.8, 0.1, 100, 9))
	invalid := candidateFor(t, "g-bad", 3, FitForTest(0.1, 0.1, 0.05, 0.8, 0.1, 100, 8))
	invalid.Result.Status = TrialStatusRejected
	invalid.Result.FailureClass = FailureRiskViolation
	invalid.Result.FailureReason = "drawdown"
	ah, _ := a.Genome.Hash()
	bh, _ := b.Genome.Hash()
	descs := map[string]BehaviorDescriptor{
		ah: {MarketState: "trend", HoldingBucket: 1, TurnoverBucket: 1},
		bh: {MarketState: "trend", HoldingBucket: 1, TurnoverBucket: 1},
	}
	archive, _ := NewMAPArchive(rules)
	res, err := Select([]Candidate{a, b, invalid}, descs, rules, archive)
	if err != nil {
		t.Fatal(err)
	}
	if res.InvalidCount != 1 || len(res.Pareto) == 0 || res.Archive.Coverage() != 1 {
		t.Fatalf("unexpected selection: %+v", res)
	}
	if len(res.Updates) == 0 {
		t.Fatal("missing archive updates")
	}
}

func FitForTest(net, dd, tail, stab, cost float64, sample, complexity int) FitnessVector {
	return FitnessVector{NetReturnDelta: net, MaxDrawdown: dd, LeftTailLoss: tail, WindowStability: stab, CostSensitivity: cost, SampleSupport: sample, Complexity: complexity}
}
