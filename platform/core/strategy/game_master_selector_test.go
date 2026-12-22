package strategy

import (
	"strings"
	"testing"
)

func generateHash(val byte) string {
	return strings.Repeat(string(val), 64)
}

func baseRecord(id string, symbol string, featureMask uint64) *StrategyLibraryRecord {
	return &StrategyLibraryRecord{
		ID:              id,
		Version:         1,
		Family:          "family",
		Symbols:         []string{symbol},
		FeatureMask:     featureMask,
		ConsensusPhases: []string{"phase1"},
		DivergenceMin:   0,
		DivergenceMax:   10,
		LanguageEvents:  []string{"event1"},
		Reflexivity:     []string{"stage1"},
		RiskUSDT:        100, // dummy
		MaxTranches:     1,
		State:           StatePaper,
		OwnerApproved:   true,
		EvidenceRefs: []EvidenceRecord{
			{Kind: EvidenceHistorical, RunID: "run1", ArtifactPath: "path", Hash: generateHash('a')},
			{Kind: EvidencePaper, RunID: "run2", ArtifactPath: "path", Hash: generateHash('b')},
		},
	}
}

func TestSelectField(t *testing.T) {
	lib := NewStrategyLibrary()
	r := baseRecord("policyA", "AAPL", 0x1)
	if err := lib.Register(r); err != nil {
		t.Fatalf("register failed: %v", err)
	}
	ctx := GameMasterContext{"AAPL", "dec", 0, 0x1, "phase1", 5, []string{"event1"}, "stage1", 0, "", nil, nil, "", false, true}
	res := Select(ctx, lib)
	if res.Status != "FIELD" {
		t.Fatalf("expected FIELD got %s", res.Status)
	}
	if res.ID != "policyA" || res.Version != 1 {
		t.Fatalf("wrong id/vers: %s/%d", res.ID, res.Version)
	}
}

func TestSelectHold(t *testing.T) {
	lib := NewStrategyLibrary()
	r := baseRecord("policyA", "MSFT", 0x0) // symbol mismatch
	if err := lib.Register(r); err != nil {
		t.Fatalf("register failed: %v", err)
	}
	ctx := GameMasterContext{"AAPL", "dec", 0, 0x1, "phase1", 5, []string{"event1"}, "stage1", 0, "", nil, nil, "", false, true}
	res := Select(ctx, lib)
	if res.Status != "HOLD" {
		t.Fatalf("expected HOLD got %s", res.Status)
	}
}

func TestSelectUnknownKillSwitch(t *testing.T) {
	lib := NewStrategyLibrary()
	r := baseRecord("policyA", "AAPL", 0x1)
	if err := lib.Register(r); err != nil {
		t.Fatalf("register failed: %v", err)
	}
	ctx := GameMasterContext{"AAPL", "dec", 0, 0x1, "phase1", 5, []string{"event1"}, "stage1", 0, "", nil, nil, "", true, true}
	res := Select(ctx, lib)
	if res.Status != "UNKNOWN" {
		t.Fatalf("expected UNKNOWN got %s", res.Status)
	}
}

func TestSelectTieBreaker(t *testing.T) {
	lib := NewStrategyLibrary()
	r1 := baseRecord("policyA", "AAPL", 0x1)
	r2 := baseRecord("policyB", "AAPL", 0x1)
	if err := lib.Register(r1); err != nil {
		t.Fatalf("register r1 failed: %v", err)
	}
	if err := lib.Register(r2); err != nil {
		t.Fatalf("register r2 failed: %v", err)
	}
	ctx := GameMasterContext{"AAPL", "dec", 0, 0x1, "phase1", 5, []string{"event1"}, "stage1", 0, "", nil, nil, "", false, true}
	res := Select(ctx, lib)
	if res.ID != "policyA" {
		t.Fatalf("expected policyA due to tie breaker got %s", res.ID)
	}
}
