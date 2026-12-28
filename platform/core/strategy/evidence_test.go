package strategy

import (
	"fmt"
	"strings"
	"sync"
	"testing"
)

var testHash = strings.Repeat("a", 64)

func TestEvidenceRegistryLifecycle(t *testing.T) {
	r := NewEvidenceRegistry()
	if err := r.Register("state64", 1); err != nil {
		t.Fatal(err)
	}
	if _, ok := r.Get("state64", 1); !ok {
		t.Fatal("registered strategy missing")
	}
	if err := r.AddEvidence("state64", 1, EvidenceRecord{
		Kind: EvidenceHistorical, RunID: "run-1", ArtifactPath: "reports/historical-1.json", Hash: testHash,
	}); err != nil {
		t.Fatal(err)
	}
	if err := r.Promote("state64", 1, StateHistorical, false); err != nil {
		t.Fatal(err)
	}
	got, _ := r.Get("state64", 1)
	if got.State != StateHistorical || len(got.Records) != 1 {
		t.Fatalf("unexpected historical state: %+v", got)
	}
}

func TestEvidencePromotionRequiresEvidenceAndOwner(t *testing.T) {
	r := NewEvidenceRegistry()
	_ = r.Register("state64", 1)
	if err := r.Promote("state64", 1, StateHistorical, false); err == nil {
		t.Fatal("historical promotion without evidence must fail")
	}
	_ = r.AddEvidence("state64", 1, EvidenceRecord{Kind: EvidenceHistorical, RunID: "h", ArtifactPath: "h.json", Hash: testHash})
	_ = r.AddEvidence("state64", 1, EvidenceRecord{Kind: EvidencePaper, RunID: "p", ArtifactPath: "p.json", Hash: testHash})
	if err := r.Promote("state64", 1, StateHistorical, false); err != nil {
		t.Fatal(err)
	}
	if err := r.Promote("state64", 1, StatePaper, false); err != nil {
		t.Fatal(err)
	}
	if err := r.Promote("state64", 1, StateLiveApproved, false); err == nil {
		t.Fatal("live promotion without owner approval must fail")
	}
	if err := r.Promote("state64", 1, StateLiveApproved, true); err != nil {
		t.Fatal(err)
	}
	got, _ := r.Get("state64", 1)
	if got.State != StateLiveApproved || !got.OwnerApproved {
		t.Fatalf("unexpected live state: %+v", got)
	}
}

func TestEvidenceRejectsBadInputs(t *testing.T) {
	r := NewEvidenceRegistry()
	_ = r.Register("x", 1)
	cases := []EvidenceRecord{
		{Kind: EvidenceHistorical, RunID: "", ArtifactPath: "x", Hash: testHash},
		{Kind: EvidenceHistorical, RunID: "r", ArtifactPath: "", Hash: testHash},
		{Kind: EvidenceHistorical, RunID: "r", ArtifactPath: "x", Hash: "bad"},
		{Kind: EvidenceKind("unknown"), RunID: "r", ArtifactPath: "x", Hash: testHash},
	}
	for _, rec := range cases {
		if err := r.AddEvidence("x", 1, rec); err == nil {
			t.Fatalf("bad evidence accepted: %+v", rec)
		}
	}
	if err := r.AddEvidence("x", 1, EvidenceRecord{Kind: EvidenceHistorical, RunID: "r", ArtifactPath: "x", Hash: testHash}); err != nil {
		return
	}
}

// New tests for duplicate detection and concurrency
func TestDuplicateDifferentKindAllowed(t *testing.T) {
	r := NewEvidenceRegistry()
	_ = r.Register("s", 1)
	rec1 := EvidenceRecord{Kind: EvidenceHistorical, RunID: "run1", ArtifactPath: "p1", Hash: testHash}
	rec2 := EvidenceRecord{Kind: EvidencePaper, RunID: "run1", ArtifactPath: "p2", Hash: testHash}
	if err := r.AddEvidence("s", 1, rec1); err != nil {
		t.Fatal(err)
	}
	if err := r.AddEvidence("s", 1, rec2); err != nil {
		t.Fatalf("should allow different kind: %v", err)
	}
}

func TestDuplicateAcrossVersionAllowed(t *testing.T) {
	r := NewEvidenceRegistry()
	_ = r.Register("s", 1)
	_ = r.Register("s", 2)
	rec := EvidenceRecord{Kind: EvidenceHistorical, RunID: "runX", ArtifactPath: "p", Hash: testHash}
	if err := r.AddEvidence("s", 1, rec); err != nil {
		t.Fatal(err)
	}
	if err := r.AddEvidence("s", 2, rec); err != nil {
		t.Fatal(err)
	}
}

func TestDuplicateAcrossStrategyAllowed(t *testing.T) {
	r := NewEvidenceRegistry()
	_ = r.Register("s1", 1)
	_ = r.Register("s2", 1)
	rec := EvidenceRecord{Kind: EvidenceHistorical, RunID: "runY", ArtifactPath: "p", Hash: testHash}
	if err := r.AddEvidence("s1", 1, rec); err != nil {
		t.Fatal(err)
	}
	if err := r.AddEvidence("s2", 1, rec); err != nil {
		t.Fatal(err)
	}
}

func TestAddEvidenceConcurrent(t *testing.T) {
	r := NewEvidenceRegistry()
	_ = r.Register("c", 1)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				_ = r.AddEvidence("c", 1, EvidenceRecord{Kind: EvidenceHistorical, RunID: fmt.Sprintf("run-%d-%d", idx, j), ArtifactPath: "p", Hash: testHash})
			}
		}(i)
	}
	wg.Wait()
	got, _ := r.Get("c", 1)
	if len(got.Records) != 1000 {
		t.Fatalf("expected 1000 records got %d", len(got.Records))
	}
}

// Benchmarks for AddEvidence performance
func BenchmarkAddEvidence100(b *testing.B) {
	r := NewEvidenceRegistry()
	_ = r.Register("bench", 1)
	b.ResetTimer()
	for i := 0; i < 100; i++ {
		_ = r.AddEvidence("bench", 1, EvidenceRecord{Kind: EvidenceHistorical, RunID: fmt.Sprintf("run-%d", i), ArtifactPath: "p", Hash: testHash})
	}
}

func BenchmarkAddEvidence1k(b *testing.B) {
	r := NewEvidenceRegistry()
	_ = r.Register("bench", 1)
	b.ResetTimer()
	for i := 0; i < 1000; i++ {
		_ = r.AddEvidence("bench", 1, EvidenceRecord{Kind: EvidenceHistorical, RunID: fmt.Sprintf("run-%d", i), ArtifactPath: "p", Hash: testHash})
	}
}

func BenchmarkAddEvidence10k(b *testing.B) {
	r := NewEvidenceRegistry()
	_ = r.Register("bench", 1)
	b.ResetTimer()
	for i := 0; i < 10000; i++ {
		_ = r.AddEvidence("bench", 1, EvidenceRecord{Kind: EvidenceHistorical, RunID: fmt.Sprintf("run-%d", i), ArtifactPath: "p", Hash: testHash})
	}
}
