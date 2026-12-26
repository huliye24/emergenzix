package strategy

import "testing"

func TestAdmitSuccess(t *testing.T) {
	inp := AdmissionInput{
		CandidateID:      "cand1",
		Version:          1,
		World:            "world1",
		Cohort:           "cohortA",
		Cost:             "costX",
		EvalManifestHash: "64charhash00000000000000000000000000000000000000000000000000000000",
		BaselineHash:     "64charhash11111111111111111111111111111111111111111111111111111111",
		Source:           SourceSynthetic,
	}
	res := Admit(inp)
	if !res.Eligible {
		t.Fatalf("expected eligible, got %v: %s", res.Eligible, res.Reason)
	}
}

func TestAdmitWorldMismatch(t *testing.T) {
	inp := AdmissionInput{CandidateID: "c1", Version: 1, World: "world2", Cohort: "cohortA", Cost: "costX", EvalManifestHash: "64charhash00000000000000000000000000000000000000000000000000000000", BaselineHash: "64charhash11111111111111111111111111111111111111111111111111111111", Source: SourceSynthetic}
	res := Admit(inp)
	if res.Eligible {
		t.Fatalf("expected not eligible for world mismatch, got %s", res.Reason)
	}
}

func TestAdmitMixedSources(t *testing.T) {
	// Mixing sources by passing invalid value
	inp := AdmissionInput{CandidateID: "c1", Version: 1, World: "world1", Cohort: "cohortA", Cost: "costX", EvalManifestHash: "64charhash00000000000000000000000000000000000000000000000000000000", BaselineHash: "64charhash11111111111111111111111111111111111111111111111111111111", Source: "synthetic,real"}
	res := Admit(inp)
	if res.Eligible {
		t.Fatalf("expected not eligible for mixed sources, got %s", res.Reason)
	}
}

func TestAdmitMissingEvidence(t *testing.T) {
	inp := AdmissionInput{CandidateID: "c1", Version: 1, World: "world1", Cohort: "cohortA", Cost: "costX", EvalManifestHash: "64charhash00000000000000000000000000000000000000000000000000000000", BaselineHash: "", Source: SourceSynthetic}
	res := Admit(inp)
	if res.Eligible {
		t.Fatalf("expected not eligible for missing evidence, got %s", res.Reason)
	}
}

func TestAdmitInvalidHashLength(t *testing.T) {
	inp := AdmissionInput{CandidateID: "c1", Version: 1, World: "world1", Cohort: "cohortA", Cost: "costX", EvalManifestHash: "shorthash", BaselineHash: "64charhash11111111111111111111111111111111111111111111111111111111", Source: SourceSynthetic}
	res := Admit(inp)
	if res.Eligible {
		t.Fatalf("expected not eligible for short hash, got %s", res.Reason)
	}
}
