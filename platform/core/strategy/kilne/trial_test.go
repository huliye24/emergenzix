package kilne

import (
	"errors"
	"strings"
	"testing"
)

func sampleBinding(split SplitName, seed int64) TrialBinding {
	return TrialBinding{
		GenomeSHA256: strings.Repeat("a", 64), DataVersion: "synthetic-v0",
		Split: split, CostRiskVersion: strings.Repeat("b", 64),
		BaselineID: "baseline-zero", Seed: seed, CodeTree: strings.Repeat("c", 40),
		EvaluatorVersion: "kilne-eval-v0",
	}
}

func validFitness() FitnessVector {
	return FitnessVector{NetReturnDelta: 0.2, MaxDrawdown: 0.1, LeftTailLoss: 0.05, WindowStability: 0.8, CostSensitivity: 0.1, SampleSupport: 100, Complexity: 8}
}

func TestTrialBindingAndRegistryAllResults(t *testing.T) {
	b := sampleBinding(SplitSearch, 42)
	id1, err := TrialIDFor(b)
	if err != nil {
		t.Fatal(err)
	}
	id2, _ := TrialIDFor(b)
	if id1 != id2 || len(id1) != len("trial-")+24 {
		t.Fatalf("trial id not deterministic: %s %s", id1, id2)
	}
	changed := b
	changed.Seed = 43
	id3, _ := TrialIDFor(changed)
	if id3 == id1 {
		t.Fatal("seed not bound into trial id")
	}
	bad := b
	bad.CodeTree = "short"
	if _, err := TrialIDFor(bad); err == nil {
		t.Fatal("invalid code tree accepted")
	}
	bad = b
	bad.GenomeSHA256 = "short"
	if _, err := TrialIDFor(bad); err == nil {
		t.Fatal("invalid genome hash accepted")
	}

	reg := NewTrialRegistry()
	rec, err := reg.Register(b)
	if err != nil {
		t.Fatal(err)
	}
	if rec.TrialID != id1 || rec.Result != nil {
		t.Fatalf("bad record: %+v", rec)
	}
	if _, err := reg.Register(b); err != nil {
		t.Fatalf("register not idempotent: %v", err)
	}
	if reg.Count() != 1 {
		t.Fatalf("count=%d", reg.Count())
	}
	// Result before registration is rejected.
	unregistered := sampleBinding(SplitRolling, 1)
	unregistered.GenomeSHA256 = strings.Repeat("d", 64)
	uid, _ := TrialIDFor(unregistered)
	err = reg.RecordResult(TrialResult{TrialID: uid, GenomeSHA256: unregistered.GenomeSHA256, Status: TrialStatusEvaluated, Fitness: validFitness()})
	if err == nil {
		t.Fatal("unregistered result accepted")
	}
	// Evaluate a valid candidate, then a rejected and an invalid/failed one.
	res := TrialResult{TrialID: id1, GenomeSHA256: b.GenomeSHA256, Status: TrialStatusEvaluated, Fitness: validFitness()}
	if err := reg.RecordResult(res); err != nil {
		t.Fatal(err)
	}
	if err := reg.RecordResult(res); err != nil {
		t.Fatal("idempotent receipt rejected")
	}
	res2 := res
	res2.Fitness.NetReturnDelta = 0.3
	if err := reg.RecordResult(res2); err == nil {
		t.Fatal("duplicate different receipt accepted")
	}
	// Rejected and failed results are retained, not hidden.
	b2 := sampleBinding(SplitSealed, 7)
	b2.GenomeSHA256 = strings.Repeat("e", 64)
	r2, _ := reg.Register(b2)
	rej := TrialResult{TrialID: r2.TrialID, GenomeSHA256: b2.GenomeSHA256, Status: TrialStatusRejected, Fitness: validFitness(), FailureClass: FailureRiskViolation, FailureReason: "drawdown"}
	if err := reg.RecordResult(rej); err != nil {
		t.Fatal(err)
	}
	b3 := sampleBinding(SplitSearch, 8)
	b3.GenomeSHA256 = strings.Repeat("f", 64)
	r3, _ := reg.Register(b3)
	failed := TrialResult{TrialID: r3.TrialID, GenomeSHA256: b3.GenomeSHA256, Status: TrialStatusFailed, FailureClass: FailureRuntimeFailure, FailureReason: "evaluator panic"}
	if err := reg.RecordResult(failed); err != nil {
		t.Fatal(err)
	}
	if got := len(reg.All()); got != 3 {
		t.Fatalf("all trials=%d", got)
	}
}

func TestFitnessHardGatesCannotBeOffsetByProfit(t *testing.T) {
	limits := DefaultFitnessLimits()
	good := validFitness()
	if status, fc, reason := GateFitness(good, limits); status != TrialStatusEvaluated || fc != FailureNone || reason != "" {
		t.Fatalf("valid fitness rejected: %s %s %s", status, fc, reason)
	}
	cases := []struct {
		name string
		mut  func(*FitnessVector)
		fc   FailureClass
	}{
		{"nan", func(f *FitnessVector) { f.NetReturnDelta = 0; f.NetReturnDelta = f.NetReturnDelta / 0 }, FailureModelInvalid},
		{"drawdown", func(f *FitnessVector) { f.MaxDrawdown = 0.9; f.NetReturnDelta = 100 }, FailureRiskViolation},
		{"tail", func(f *FitnessVector) { f.LeftTailLoss = 0.9 }, FailureRiskViolation},
		{"cost", func(f *FitnessVector) { f.CostSensitivity = 2 }, FailureCostErosion},
		{"sample", func(f *FitnessVector) { f.SampleSupport = 1 }, FailureInsufficientData},
		{"complexity", func(f *FitnessVector) { f.Complexity = 1000 }, FailureRiskViolation},
		{"stability", func(f *FitnessVector) { f.WindowStability = 0.1 }, FailureModelInvalid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := good
			tc.mut(&f)
			status, fc, reason := GateFitness(f, limits)
			if status != TrialStatusRejected && status != TrialStatusInvalid {
				t.Fatalf("status=%s", status)
			}
			if fc != tc.fc || reason == "" {
				t.Fatalf("got fc=%s reason=%q want %s", fc, reason, tc.fc)
			}
		})
	}
	// Non-finite detection uses a direct NaN assignment safely.
	f := good
	f.MaxDrawdown = nan()
	if status, fc, _ := GateFitness(f, limits); status != TrialStatusInvalid || fc != FailureModelInvalid {
		t.Fatalf("NaN failed with status=%s fc=%s", status, fc)
	}
}

func TestSplitFirewallRejectsDecisionTimeLeak(t *testing.T) {
	valid := []SplitDatum{
		{ID: "s1", Split: SplitSearch, DecisionTime: 100, SnapshotAvailable: 100, LabelStart: 100, LabelEnd: 200, LabelTime: 150},
		{ID: "r1", Split: SplitRolling, DecisionTime: 200, SnapshotAvailable: 199, LabelStart: 200, LabelEnd: 300, LabelTime: 250},
		{ID: "t1", Split: SplitSealed, DecisionTime: 300, SnapshotAvailable: 250, LabelStart: 300, LabelEnd: 400, LabelTime: 350},
	}
	if err := ValidateSplitFirewall(valid); err != nil {
		t.Fatal(err)
	}
	leak := append([]SplitDatum(nil), valid...)
	// Snapshot available after decision but before label end is still future data.
	leak[0].SnapshotAvailable = 101
	if err := ValidateSplitFirewall(leak); !errors.Is(err, ErrTemporalLeak) {
		t.Fatalf("expected temporal leak, got %v", err)
	}
	overlap := append([]SplitDatum(nil), valid...)
	overlap[1].LabelStart = 150
	overlap[1].LabelEnd = 250
	if err := ValidateSplitFirewall(overlap); err == nil {
		t.Fatal("overlapping split windows accepted")
	}
	dup := append([]SplitDatum(nil), valid...)
	dup[1].ID = dup[0].ID
	if err := ValidateSplitFirewall(dup); err == nil {
		t.Fatal("duplicate datum id accepted")
	}
	badLabel := append([]SplitDatum(nil), valid...)
	badLabel[0].LabelTime = badLabel[0].LabelEnd
	if err := ValidateSplitFirewall(badLabel); err == nil {
		t.Fatal("label at end accepted")
	}
	badSplit := append([]SplitDatum(nil), valid...)
	badSplit[0].Split = "dev"
	if err := ValidateSplitFirewall(badSplit); err == nil {
		t.Fatal("invalid split accepted")
	}
}

func nan() float64 {
	var zero float64
	return zero / zero
}
