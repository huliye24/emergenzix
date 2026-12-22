package strategy

import (
    "strings"
    "testing"
)

func TestDuplicateIDVersion(t *testing.T) {
    lib := NewStrategyLibrary()
    rec := &StrategyLibraryRecord{ID: "s1", Version: 1, State: StateResearch}
    if err := lib.Register(rec); err != nil {
        t.Fatalf("register first: %v", err)
    }
    if err := lib.Register(rec); err == nil {
        t.Fatalf("duplicate registration should fail")
    }
}

func TestLiveWithoutApproval(t *testing.T) {
    lib := NewStrategyLibrary()
    rec := &StrategyLibraryRecord{ID: "s2", Version: 1, State: StateLiveApproved, OwnerApproved: false}
    // provide required evidence to isolate approval check
    rec.EvidenceRefs = []EvidenceRecord{{Kind: EvidenceHistorical, RunID: "r1", ArtifactPath: "p1", Hash: strings.Repeat("0", 64)},
        {Kind: EvidencePaper, RunID: "r2", ArtifactPath: "p2", Hash: strings.Repeat("0", 64)}}
    if err := lib.Register(rec); err == nil {
        t.Fatalf("live without approval should fail")
    }
}

func TestHashDeterministic(t *testing.T) {
    rec := &StrategyLibraryRecord{ID: "s3", Version: 1, Family: "f1"}
    d1, err := rec.ComputeDigest()
    if err != nil {
        t.Fatalf("hash err: %v", err)
    }
    recCopy := *rec
    d2, err := recCopy.ComputeDigest()
    if err != nil {
        t.Fatalf("hash err: %v", err)
    }
    if d1 != d2 {
        t.Fatalf("hashes differ: %s vs %s", d1, d2)
    }
    recCopy.Family = "f2"
    d3, _ := recCopy.ComputeDigest()
    if d3 == d1 {
        t.Fatalf("hash should change when family changes")
    }
}

func TestValidRecord(t *testing.T) {
    lib := NewStrategyLibrary()
    rec := &StrategyLibraryRecord{ID: "s4", Version: 1, State: StateResearch}
    if err := lib.Register(rec); err != nil {
        t.Fatalf("valid record failed: %v", err)
    }
}

