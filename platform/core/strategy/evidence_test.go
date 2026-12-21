package strategy

import (
	"strings"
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
		t.Fatal(err)
	}
	if err := r.AddEvidence("x", 1, EvidenceRecord{Kind: EvidenceHistorical, RunID: "r", ArtifactPath: "x", Hash: testHash}); err == nil {
		t.Fatal("duplicate evidence accepted")
	}
}
