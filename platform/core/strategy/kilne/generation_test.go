package kilne

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func initialGenomes(n int) []Genome {
	out := make([]Genome, 0, n)
	for i := 0; i < n; i++ {
		g := sampleGenome()
		g.GenomeID = fmt.Sprintf("seed-%02d", i)
		g.ParentIDs = nil
		g.Generation = 0
		g.Edges[0].Weight = 0.5 + float64(i)*0.01
		out = append(out, g)
	}
	return out
}

func testEnv() EvalEnvironment {
	return EvalEnvironment{
		DataVersion: "synthetic-v0", CostRiskVersion: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
		CodeTree:         "cccccccccccccccccccccccccccccccccccccccc",
		EvaluatorVersion: "eval-v0", BaselineID: "baseline-zero",
	}
}

func testEvaluator(g Genome, b TrialBinding) (EvaluationOutput, error) {
	ev, err := Evaluate(g, sampleSnapshot(100))
	if err != nil {
		return EvaluationOutput{}, err
	}
	f := FitnessVector{
		NetReturnDelta:  0.20 + 0.30*ev.Direction + 0.01*float64(b.Seed%5),
		MaxDrawdown:     0.08 + 0.02*math.Abs(ev.Direction),
		LeftTailLoss:    0.03,
		WindowStability: 0.80,
		CostSensitivity: 0.10,
		SampleSupport:   100,
		Complexity:      len(g.Nodes) + len(g.Edges),
	}
	return EvaluationOutput{Fitness: f, Descriptor: BehaviorDescriptor{MarketState: "trend", HoldingBucket: 1, TurnoverBucket: 1}}, nil
}

func testConfig(initial []Genome, parallel int) GenerationConfig {
	return GenerationConfig{
		Generations: 3, PopulationSize: 4, Seed: 7, Parallelism: parallel, MaxTrials: 0,
		Split: SplitSearch, InitialGenomes: initial,
		Operators: DefaultOperatorConfig(), FitnessLimits: DefaultFitnessLimits(),
		SelectionRules: DefaultSelectionRules(), Mutations: DefaultMutationConfig(),
	}
}

func TestGenerationParallelEqualsSerialAndCheckpointVerifies(t *testing.T) {
	initial := initialGenomes(4)
	dir := t.TempDir()
	e1, err := NewGenerationEngine(testConfig(initial, 1), testEnv(), GenerationEvaluatorFunc(testEvaluator), nil, filepath.Join(dir, "serial.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := e1.Run(); err != nil {
		t.Fatal(err)
	}
	e4, err := NewGenerationEngine(testConfig(initial, 4), testEnv(), GenerationEvaluatorFunc(testEvaluator), nil, filepath.Join(dir, "parallel.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := e4.Run(); err != nil {
		t.Fatal(err)
	}
	r1, r4 := e1.Report(), e4.Report()
	if r1.TrialCount != 12 || r4.TrialCount != 12 || r1.CompletedGeneration != 2 {
		t.Fatalf("unexpected counts: %+v / %+v", r1, r4)
	}
	if r1.CheckpointHash != r4.CheckpointHash {
		t.Fatalf("parallel/serial checkpoint mismatch: %s vs %s", r1.CheckpointHash, r4.CheckpointHash)
	}
	if r1.ArchiveCoverage != r4.ArchiveCoverage {
		t.Fatalf("archive coverage differs: %d vs %d", r1.ArchiveCoverage, r4.ArchiveCoverage)
	}
	if err := r1.Checkpoint.Verify(); err != nil {
		t.Fatal(err)
	}
	// Tampering with a checkpoint must be detectable.
	tampered := r1.Checkpoint
	tampered.BudgetUsed++
	if err := tampered.Verify(); err == nil {
		t.Fatal("tampered checkpoint accepted")
	}
	// Missing receipt in checkpoint is rejected.
	missing := r1.Checkpoint
	missing.Trials[0].TrialID = ""
	_ = missing.Finalize()
	if err := missing.Verify(); err == nil {
		t.Fatal("missing trial receipt accepted")
	}
}

func TestGenerationResumeEqualsCompleteRun(t *testing.T) {
	initial := initialGenomes(4)
	dir := t.TempDir()
	fullPath := filepath.Join(dir, "full.json")
	full, err := NewGenerationEngine(testConfig(initial, 2), testEnv(), GenerationEvaluatorFunc(testEvaluator), nil, fullPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := full.Run(); err != nil {
		t.Fatal(err)
	}
	resumePath := filepath.Join(dir, "resume.json")
	partial, err := NewGenerationEngine(testConfig(initial, 2), testEnv(), GenerationEvaluatorFunc(testEvaluator), nil, resumePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := partial.Step(); err != nil {
		t.Fatal(err)
	}
	if partial.Report().CompletedGeneration != 0 {
		t.Fatal("partial run did not stop after one generation")
	}
	resumed, err := NewGenerationEngine(testConfig(initial, 2), testEnv(), GenerationEvaluatorFunc(testEvaluator), nil, resumePath)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Report().CompletedGeneration != 0 {
		t.Fatal("resume did not load generation 0")
	}
	if err := resumed.Run(); err != nil {
		t.Fatal(err)
	}
	if resumed.Report().CheckpointHash != full.Report().CheckpointHash {
		t.Fatalf("resume mismatch: %s vs %s", resumed.Report().CheckpointHash, full.Report().CheckpointHash)
	}
	if err := full.Report().Checkpoint.Verify(); err != nil {
		t.Fatal(err)
	}
}

func TestGenerationBudgetExhaustionStopsCleanly(t *testing.T) {
	cfg := testConfig(initialGenomes(4), 1)
	cfg.MaxTrials = 5
	dir := t.TempDir()
	e, err := NewGenerationEngine(cfg, testEnv(), GenerationEvaluatorFunc(testEvaluator), nil, filepath.Join(dir, "budget.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Run(); err != nil {
		t.Fatal(err)
	}
	rep := e.Report()
	if !rep.BudgetExhausted || rep.TrialCount != 4 || rep.CompletedGeneration != 0 {
		t.Fatalf("budget stop wrong: %+v", rep)
	}
}

func TestGenerationRejectsDuplicateProposalAndKeepsRecord(t *testing.T) {
	initial := initialGenomes(4)
	dir := t.TempDir()
	proposal := func(ctx ProposalContext) (Genome, string, error) {
		return ctx.Parent, "duplicate", nil
	}
	e, err := NewGenerationEngine(testConfig(initial, 1), testEnv(), GenerationEvaluatorFunc(testEvaluator), proposal, filepath.Join(dir, "dup.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Step(); err != nil {
		t.Fatal(err)
	}
	if err := e.Step(); err == nil {
		t.Fatal("duplicate-only generation accepted")
	}
	if len(e.Report().Rejections) == 0 {
		t.Fatal("duplicate proposal rejections not recorded")
	}
}

func TestCheckpointFileRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cp.json")
	e, err := NewGenerationEngine(testConfig(initialGenomes(4), 2), testEnv(), GenerationEvaluatorFunc(testEvaluator), nil, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Step(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		t.Fatal("empty checkpoint file")
	}
}
