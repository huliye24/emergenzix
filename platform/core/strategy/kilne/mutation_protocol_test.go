package kilne

import (
	"encoding/json"
	"strings"
	"testing"
)

func proposalJSON(t *testing.T, parent Genome, ops []MutationOperation) []byte {
	t.Helper()
	hash, err := parent.Hash()
	if err != nil {
		t.Fatal(err)
	}
	p := MutationProposal{
		SchemaVersion: MutationSchemaVersion, ParentGenomeSHA256: hash,
		Hypothesis: "increase trend edge weight", FeedbackEvidenceIDs: []string{"khs://evidence/1"},
		Operations: ops,
	}
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func proposalContext() MutationContext {
	return MutationContext{
		ModelVersion: "gpt-oss-20b-test-double", PromptSHA256: strings.Repeat("a", 64),
		Sampling: map[string]string{"temperature": "0.2", "seed": "42"},
	}
}

func TestMutationProtocolValidApplyAuditAndDeterminism(t *testing.T) {
	parent := sampleGenome()
	ph, _ := parent.Hash()
	raw := proposalJSON(t, parent, []MutationOperation{
		{Kind: "adjust_weight", TargetID: "e1", Delta: 0.25},
		{Kind: "adjust_bias", TargetID: "lin", Delta: -0.1},
		{Kind: "change_activation", TargetID: "act", Activation: ActivationReLU},
		{Kind: "replace_feature", TargetID: "input_vol", FeatureID: "trend"},
	})
	c1, a1, err := ApplyProposal(parent, raw, proposalContext(), DefaultMutationConfig())
	if err != nil {
		t.Fatal(err)
	}
	c2, a2, err := ApplyProposal(parent, raw, proposalContext(), DefaultMutationConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := c1.Validate(); err != nil {
		t.Fatal(err)
	}
	if !a1.Accepted || a1.OperationsApplied != 4 || a1.ChildGenomeSHA256 == "" || a1.CanonicalProposalSHA == "" {
		t.Fatalf("bad audit: %+v", a1)
	}
	if a1.RawProposalSHA256 == "" || a1.ModelVersion == "" || a1.PromptSHA256 == "" {
		t.Fatalf("missing audit provenance: %+v", a1)
	}
	h1, _ := c1.Hash()
	h2, _ := c2.Hash()
	if h1 != h2 {
		t.Fatal("proposal apply nondeterministic")
	}
	if ph == h1 {
		t.Fatal("child hash equals parent")
	}
	phAfter, _ := parent.Hash()
	if phAfter != ph {
		t.Fatal("parent mutated")
	}
	if len(c1.ParentIDs) != 1 || c1.ParentIDs[0] != parent.GenomeID {
		t.Fatalf("bad lineage: %+v", c1.ParentIDs)
	}
	if a1.RawProposalSHA256 != a2.RawProposalSHA256 || a1.CanonicalProposalSHA != a2.CanonicalProposalSHA {
		t.Fatal("audit hashes not deterministic")
	}
	ah1, _ := a1.Hash()
	ah2, _ := a2.Hash()
	if ah1 != ah2 {
		t.Fatal("audit hash not deterministic")
	}
}

func TestMutationProtocolRejectsUnknownInvalidAndNoop(t *testing.T) {
	parent := sampleGenome()
	cfg := DefaultMutationConfig()
	ctx := proposalContext()
	bad := []struct {
		name string
		raw  []byte
		ctx  MutationContext
	}{
		{"unknown top field", []byte(`{"schema_version":"kil-ne-mutation.v0","parent_genome_sha256":"` + strings.Repeat("a", 64) + `","hypothesis":"x","feedback_evidence_ids":["e"],"operations":[],"extra":1}`), ctx},
		{"unknown op", proposalJSON(t, parent, []MutationOperation{{Kind: "drop_table", TargetID: "e1"}}), ctx},
		{"zero delta", proposalJSON(t, parent, []MutationOperation{{Kind: "adjust_weight", TargetID: "e1", Delta: 0}}), ctx},
		{"too large delta", proposalJSON(t, parent, []MutationOperation{{Kind: "adjust_weight", TargetID: "e1", Delta: 2.5}}), ctx},
		{"unknown target", proposalJSON(t, parent, []MutationOperation{{Kind: "adjust_weight", TargetID: "missing", Delta: 0.1}}), ctx},
		{"wrong target type", proposalJSON(t, parent, []MutationOperation{{Kind: "adjust_bias", TargetID: "input_trend", Delta: 0.1}}), ctx},
		{"undeclared feature", proposalJSON(t, parent, []MutationOperation{{Kind: "replace_feature", TargetID: "input_trend", FeatureID: "nope"}}), ctx},
		{"same activation", proposalJSON(t, parent, []MutationOperation{{Kind: "change_activation", TargetID: "act", Activation: ActivationTanh}}), ctx},
		{"bad prompt", proposalJSON(t, parent, []MutationOperation{{Kind: "adjust_weight", TargetID: "e1", Delta: 0.1}}), MutationContext{ModelVersion: "m", PromptSHA256: "short"}},
		{"missing model", proposalJSON(t, parent, []MutationOperation{{Kind: "adjust_weight", TargetID: "e1", Delta: 0.1}}), MutationContext{ModelVersion: "", PromptSHA256: strings.Repeat("a", 64)}},
		{"wrong parent hash", func() []byte {
			p := MutationProposal{SchemaVersion: MutationSchemaVersion, ParentGenomeSHA256: strings.Repeat("b", 64), Hypothesis: "h", FeedbackEvidenceIDs: []string{"e"}, Operations: []MutationOperation{{Kind: "adjust_weight", TargetID: "e1", Delta: 0.1}}}
			b, _ := json.Marshal(p)
			return b
		}(), ctx},
		{"bad JSON", []byte(`{not json`), ctx},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			_, audit, err := ApplyProposal(parent, tc.raw, tc.ctx, cfg)
			if err == nil || audit.Accepted {
				t.Fatalf("expected rejection, err=%v audit=%+v", err, audit)
			}
			if audit.RawProposalSHA256 == "" {
				t.Fatal("rejected audit lacks raw proposal hash")
			}
			if audit.RejectReason == "" {
				t.Fatal("rejected audit lacks reason")
			}
		})
	}
	// JSON numeric overflow must be rejected, not silently converted.
	overflow := []byte(`{"schema_version":"kil-ne-mutation.v0","parent_genome_sha256":"` + strings.Repeat("a", 64) + `","hypothesis":"h","feedback_evidence_ids":["e"],"operations":[{"kind":"adjust_weight","target_id":"e1","delta":1e999}]}`)
	if _, err := DecodeMutationProposal(overflow, cfg); err == nil {
		t.Fatal("numeric overflow accepted")
	}
}

func TestMutationProtocolValidationBounds(t *testing.T) {
	parent := sampleGenome()
	cfg := DefaultMutationConfig()
	if err := cfg.validate(); err != nil {
		t.Fatal(err)
	}
	ops := make([]MutationOperation, 9)
	for i := range ops {
		ops[i] = MutationOperation{Kind: "adjust_weight", TargetID: "e1", Delta: 0.1}
	}
	raw := proposalJSON(t, parent, ops)
	if _, err := DecodeMutationProposal(raw, cfg); err == nil {
		t.Fatal("over-budget operations accepted")
	}
	// Duplicate feedback evidence IDs.
	p := MutationProposal{
		SchemaVersion: MutationSchemaVersion, ParentGenomeSHA256: strings.Repeat("a", 64),
		Hypothesis: "h", FeedbackEvidenceIDs: []string{"e", "e"},
		Operations: []MutationOperation{{Kind: "adjust_weight", TargetID: "e1", Delta: 0.1}},
	}
	if err := p.Validate(cfg); err == nil {
		t.Fatal("duplicate evidence accepted")
	}
}
