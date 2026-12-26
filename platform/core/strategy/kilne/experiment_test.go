package kilne

import (
	"os"
	"testing"
)

func smallExperimentConfig() ExperimentConfig {
	return ExperimentConfig{
		Generations: 2, PopulationSize: 4, Seeds: []int64{1, 2},
		StepsPerMechanism: 40, Parallelism: 2,
	}
}

func TestExperimentSyntheticThreeArmsSmall(t *testing.T) {
	cfg := smallExperimentConfig()
	dir := t.TempDir()
	rep1, err := RunExperiment(cfg, dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep1.Arms) != 3 {
		t.Fatalf("arms=%d", len(rep1.Arms))
	}
	for _, arm := range experimentArms {
		a, ok := rep1.Arms[arm]
		if !ok {
			t.Fatalf("missing arm %s", arm)
		}
		if a.TotalTrials == 0 || len(a.Seeds) != len(cfg.Seeds) {
			t.Fatalf("bad arm report %s: %+v", arm, a)
		}
		for _, seedRep := range a.Seeds {
			if len(seedRep.Generations) != cfg.Generations {
				t.Fatalf("generation metrics missing: %+v", seedRep)
			}
			if seedRep.CheckpointHash == "" {
				t.Fatalf("missing checkpoint hash: %+v", seedRep)
			}
		}
	}
	rep2, err := RunExperiment(cfg, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if rep1.EvidenceHash == "" || rep1.EvidenceHash != rep2.EvidenceHash {
		t.Fatalf("experiment evidence hash not deterministic: %s vs %s", rep1.EvidenceHash, rep2.EvidenceHash)
	}
	if !rep1.ResourceUsage.GPTSyntheticTestDouble || rep1.ResourceUsage.GPTNetworkCalls != 0 || rep1.ResourceUsage.GPTTokens != 0 {
		t.Fatalf("experiment falsely claims real GPT-OSS: %+v", rep1.ResourceUsage)
	}
	if rep1.Arms["C_typed_neuroevolution_gpt_oss"].GPTCalls == 0 {
		t.Fatal("C arm did not attempt structured mutations")
	}
}

func TestExperimentConfigValidation(t *testing.T) {
	if err := DefaultExperimentConfig().Validate(); err != nil {
		t.Fatal(err)
	}
	bad := DefaultExperimentConfig()
	bad.Seeds = []int64{1, 1}
	if err := bad.Validate(); err == nil {
		t.Fatal("duplicate seeds accepted")
	}
	bad = DefaultExperimentConfig()
	bad.PopulationSize = 1
	if err := bad.Validate(); err == nil {
		t.Fatal("too-small population accepted")
	}
}

// TestKILNEFullExperimentReport is opt-in so the routine suite is fast. It
// runs the requested 32 candidates x 10 generations x 8 seeds equal-budget
// synthetic experiment and writes the report when KILNE_REPORT_PATH is set.
func TestKILNEFullExperimentReport(t *testing.T) {
	if os.Getenv("KILNE_FULL") != "1" {
		t.Skip("set KILNE_FULL=1 to run the full 32x10x8 synthetic experiment")
	}
	cfg := DefaultExperimentConfig()
	reportPath := os.Getenv("KILNE_REPORT_PATH")
	if reportPath == "" {
		t.Fatal("KILNE_REPORT_PATH is required for full experiment")
	}
	checkpointDir := os.Getenv("KILNE_CHECKPOINT_DIR")
	if checkpointDir == "" {
		checkpointDir = t.TempDir()
	}
	rep, err := RunExperiment(cfg, checkpointDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteExperimentReport(reportPath, rep); err != nil {
		t.Fatal(err)
	}
	t.Logf("KILNE full experiment: evidence=%s arms=%d elapsed_ms=%d", rep.EvidenceHash, len(rep.Arms), rep.ResourceUsage.ElapsedMS)
}
