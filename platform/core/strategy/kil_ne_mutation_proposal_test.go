package strategy

import (
	"encoding/json"
	"math"
	"testing"
)

// helper to generate a valid proposal
func KILNE08makeValidProposal() KILNE08KilNeMutationProposal {
	return KILNE08KilNeMutationProposal{
		Version:                  "kil-ne-mutation.v0",
		CanonicalParentGenomeSHA: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		Hypothesis:               "test hypothesis",
		FalsifiableEvidenceIDs:   []string{"ev1", "ev2"},
		Operation: KILNE08KilNeMutationOperation{
			Kind:      KILNE08KindAdjustWeight,
			TargetID:  "node1",
			Parameter: 0.5,
		},
	}
}

func TestKILNE08ValidProposal(t *testing.T) {
	p := KILNE08makeValidProposal()
	if err := p.Validate(); err != nil {
		t.Fatalf("valid proposal failed validation: %v", err)
	}
	if _, err := p.Digest(); err != nil {
		t.Fatalf("digest error: %v", err)
	}
}

func TestKILNE08InvalidVersion(t *testing.T) {
	p := KILNE08makeValidProposal()
	p.Version = "wrong"
	if err := p.Validate(); err == nil {
		t.Fatalf("expected error for invalid version")
	}
}

func TestKILNE08InvalidSHA(t *testing.T) {
	p := KILNE08makeValidProposal()
	p.CanonicalParentGenomeSHA = "abc"
	if err := p.Validate(); err == nil {
		t.Fatalf("expected error for invalid sha")
	}
}

func TestKILNE08EmptyEvidence(t *testing.T) {
	p := KILNE08makeValidProposal()
	p.FalsifiableEvidenceIDs = []string{}
	if err := p.Validate(); err == nil {
		t.Fatalf("expected error for empty evidence array")
	}
}

func TestKILNE08NonFiniteParameter(t *testing.T) {
	p := KILNE08makeValidProposal()
	p.Operation.Parameter = math.NaN()
	if err := p.Validate(); err == nil {
		t.Fatalf("expected error for NaN parameter")
	}
}

func TestKILNE08DisallowUnknownFields(t *testing.T) {
	raw := `{
        "version":"kil-ne-mutation.v0",
        "canonical_parent_genome_sha":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
        "hypothesis":"hi",
        "falsifiable_evidence_ids":["e1"],
        "operation":{"kind":"adjust_weight","target_id":"t1","parameter":1.0},
        "unknown_field":"oops"
    }`
	var p KILNE08KilNeMutationProposal
	if err := json.Unmarshal([]byte(raw), &p); err == nil {
		t.Fatalf("expected error when unknown field present")
	}
}

func TestKILNE08DuplicateFields(t *testing.T) {
	raw := `{
        "version":"kil-ne-mutation.v0",
        "canonical_parent_genome_sha":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
        "hypothesis":"hi",
        "hypothesis":"duplicate",
        "falsifiable_evidence_ids":["e1"],
        "operation":{"kind":"adjust_weight","target_id":"t1","parameter":1.0}
    }`
	var p KILNE08KilNeMutationProposal
	if err := json.Unmarshal([]byte(raw), &p); err == nil {
		t.Fatalf("expected error when duplicate field present")
	}
}

func TestKILNE08DigestDeterminism(t *testing.T) {
	p := KILNE08makeValidProposal()
	d1, err := p.Digest()
	if err != nil {
		t.Fatalf("digest error: %v", err)
	}
	d2, err := p.Digest()
	if err != nil {
		t.Fatalf("digest error: %v", err)
	}
	if d1 != d2 {
		t.Fatalf("deterministic digest mismatch: %s vs %s", d1, d2)
	}
}
