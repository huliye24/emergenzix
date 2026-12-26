package kilne

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

const MutationSchemaVersion = "kil-ne-mutation.v0"

type MutationOperation struct {
	Kind       string     `json:"kind"`
	TargetID   string     `json:"target_id"`
	Delta      float64    `json:"delta,omitempty"`
	Activation Activation `json:"activation,omitempty"`
	FeatureID  string     `json:"feature_id,omitempty"`
}

type MutationProposal struct {
	SchemaVersion       string              `json:"schema_version"`
	ParentGenomeSHA256  string              `json:"parent_genome_sha256"`
	Hypothesis          string              `json:"hypothesis"`
	FeedbackEvidenceIDs []string            `json:"feedback_evidence_ids"`
	Operations          []MutationOperation `json:"operations"`
}

type MutationConfig struct {
	MaxOperations   int
	MaxAbsDelta     float64
	MaxHypothesis   int
	MaxEvidenceIDs  int
	MaxOperationLen int
}

func DefaultMutationConfig() MutationConfig {
	return MutationConfig{MaxOperations: 8, MaxAbsDelta: 2.0, MaxHypothesis: 1000, MaxEvidenceIDs: 32, MaxOperationLen: 128}
}

func (c MutationConfig) validate() error {
	if c.MaxOperations < 1 || c.MaxOperations > 32 || !finite(c.MaxAbsDelta) || c.MaxAbsDelta <= 0 ||
		c.MaxHypothesis < 1 || c.MaxEvidenceIDs < 1 || c.MaxOperationLen < 1 {
		return errors.New("invalid mutation config")
	}
	return nil
}

func (p MutationProposal) CanonicalBytes() ([]byte, error) {
	type canonical struct {
		SchemaVersion       string              `json:"schema_version"`
		ParentGenomeSHA256  string              `json:"parent_genome_sha256"`
		Hypothesis          string              `json:"hypothesis"`
		FeedbackEvidenceIDs []string            `json:"feedback_evidence_ids"`
		Operations          []MutationOperation `json:"operations"`
	}
	c := canonical{
		SchemaVersion: p.SchemaVersion, ParentGenomeSHA256: p.ParentGenomeSHA256,
		Hypothesis: p.Hypothesis, FeedbackEvidenceIDs: append([]string(nil), p.FeedbackEvidenceIDs...),
		Operations: append([]MutationOperation(nil), p.Operations...),
	}
	sort.Strings(c.FeedbackEvidenceIDs)
	return json.Marshal(c)
}

func (p MutationProposal) Validate(cfg MutationConfig) error {
	if err := cfg.validate(); err != nil {
		return err
	}
	if p.SchemaVersion != MutationSchemaVersion {
		return fmt.Errorf("unsupported mutation schema %q", p.SchemaVersion)
	}
	if !isHex64(p.ParentGenomeSHA256) {
		return errors.New("parent_genome_sha256 must be 64 hex")
	}
	if strings.TrimSpace(p.Hypothesis) == "" || len(p.Hypothesis) > cfg.MaxHypothesis {
		return errors.New("hypothesis missing or too long")
	}
	if len(p.FeedbackEvidenceIDs) == 0 || len(p.FeedbackEvidenceIDs) > cfg.MaxEvidenceIDs {
		return fmt.Errorf("feedback_evidence_ids count outside 1..%d", cfg.MaxEvidenceIDs)
	}
	seenEv := map[string]struct{}{}
	for _, id := range p.FeedbackEvidenceIDs {
		if strings.TrimSpace(id) == "" || len(id) > cfg.MaxOperationLen {
			return errors.New("empty or too-long feedback evidence id")
		}
		if _, ok := seenEv[id]; ok {
			return fmt.Errorf("duplicate feedback evidence id %q", id)
		}
		seenEv[id] = struct{}{}
	}
	if len(p.Operations) == 0 || len(p.Operations) > cfg.MaxOperations {
		return fmt.Errorf("operations count outside 1..%d", cfg.MaxOperations)
	}
	for i, op := range p.Operations {
		if strings.TrimSpace(op.TargetID) == "" || len(op.TargetID) > cfg.MaxOperationLen {
			return fmt.Errorf("operation %d has invalid target_id", i)
		}
		switch op.Kind {
		case "adjust_weight", "adjust_bias":
			if !finite(op.Delta) || math.Abs(op.Delta) > cfg.MaxAbsDelta || op.Delta == 0 {
				return fmt.Errorf("operation %d has invalid delta", i)
			}
			if op.Activation != "" || op.FeatureID != "" {
				return fmt.Errorf("operation %d has irrelevant fields", i)
			}
		case "change_activation":
			if !validActivation(op.Activation) || op.Delta != 0 || op.FeatureID != "" {
				return fmt.Errorf("operation %d has invalid activation fields", i)
			}
		case "replace_feature":
			if strings.TrimSpace(op.FeatureID) == "" || len(op.FeatureID) > cfg.MaxOperationLen || op.Delta != 0 || op.Activation != "" {
				return fmt.Errorf("operation %d has invalid feature fields", i)
			}
		default:
			return fmt.Errorf("operation %d has unknown kind %q", i, op.Kind)
		}
	}
	return nil
}

func isHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func decodeStrictMap(raw []byte, allowed map[string]bool, name string) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var obj map[string]json.RawMessage
	if err := dec.Decode(&obj); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if obj == nil {
		return nil, fmt.Errorf("%s must be an object", name)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%s has trailing JSON", name)
	}
	for key := range obj {
		if !allowed[key] {
			return nil, fmt.Errorf("%s has unknown field %q", name, key)
		}
	}
	return obj, nil
}

// DecodeMutationProposal performs strict JSON decoding. Kinds are validated
// again after decoding and unknown fields at every level are rejected.
func DecodeMutationProposal(raw []byte, cfg MutationConfig) (MutationProposal, error) {
	if err := cfg.validate(); err != nil {
		return MutationProposal{}, err
	}
	var out MutationProposal
	top, err := decodeStrictMap(raw, map[string]bool{
		"schema_version": true, "parent_genome_sha256": true, "hypothesis": true,
		"feedback_evidence_ids": true, "operations": true,
	}, "mutation proposal")
	if err != nil {
		return out, err
	}
	required := []string{"schema_version", "parent_genome_sha256", "hypothesis", "feedback_evidence_ids", "operations"}
	for _, k := range required {
		if _, ok := top[k]; !ok {
			return out, fmt.Errorf("missing required field %q", k)
		}
	}
	if err := json.Unmarshal(top["schema_version"], &out.SchemaVersion); err != nil {
		return out, err
	}
	if err := json.Unmarshal(top["parent_genome_sha256"], &out.ParentGenomeSHA256); err != nil {
		return out, err
	}
	if err := json.Unmarshal(top["hypothesis"], &out.Hypothesis); err != nil {
		return out, err
	}
	if err := json.Unmarshal(top["feedback_evidence_ids"], &out.FeedbackEvidenceIDs); err != nil {
		return out, err
	}
	var opRaws []json.RawMessage
	if err := json.Unmarshal(top["operations"], &opRaws); err != nil {
		return out, err
	}
	for i, opRaw := range opRaws {
		var head struct {
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal(opRaw, &head); err != nil {
			return out, err
		}
		allowed := map[string]bool{"kind": true, "target_id": true}
		switch head.Kind {
		case "adjust_weight", "adjust_bias":
			allowed["delta"] = true
		case "change_activation":
			allowed["activation"] = true
		case "replace_feature":
			allowed["feature_id"] = true
		default:
			return out, fmt.Errorf("operation %d: unknown kind %q", i, head.Kind)
		}
		obj, err := decodeStrictMap(opRaw, allowed, fmt.Sprintf("operation %d", i))
		if err != nil {
			return out, err
		}
		var op MutationOperation
		op.Kind = head.Kind
		if err := json.Unmarshal(obj["target_id"], &op.TargetID); err != nil {
			return out, err
		}
		switch head.Kind {
		case "adjust_weight", "adjust_bias":
			rawDelta, ok := obj["delta"]
			if !ok {
				return out, fmt.Errorf("operation %d missing delta", i)
			}
			var d float64
			if err := json.Unmarshal(rawDelta, &d); err != nil {
				return out, err
			}
			if !finite(d) {
				return out, fmt.Errorf("operation %d non-finite delta", i)
			}
			op.Delta = d
		case "change_activation":
			if err := json.Unmarshal(obj["activation"], &op.Activation); err != nil {
				return out, err
			}
		case "replace_feature":
			if err := json.Unmarshal(obj["feature_id"], &op.FeatureID); err != nil {
				return out, err
			}
		}
		out.Operations = append(out.Operations, op)
	}
	if err := out.Validate(cfg); err != nil {
		return out, err
	}
	return out, nil
}

// MutationContext captures audit metadata supplied by the caller (not the
// untrusted proposal). PromptSHA256 should be the hash of the prompt summary.
type MutationContext struct {
	ModelVersion string            `json:"model_version"`
	PromptSHA256 string            `json:"prompt_sha256"`
	Sampling     map[string]string `json:"sampling,omitempty"`
}

func (c MutationContext) validate() error {
	if strings.TrimSpace(c.ModelVersion) == "" {
		return errors.New("model_version is required")
	}
	if !isHex64(c.PromptSHA256) {
		return errors.New("prompt_sha256 must be 64 hex")
	}
	for k, v := range c.Sampling {
		if strings.TrimSpace(k) == "" || strings.TrimSpace(v) == "" {
			return errors.New("sampling keys/values must be non-empty")
		}
	}
	return nil
}

type MutationAudit struct {
	AuditVersion         string            `json:"audit_version"`
	RawProposalSHA256    string            `json:"raw_proposal_sha256"`
	CanonicalProposalSHA string            `json:"canonical_proposal_sha256"`
	ParentGenomeSHA256   string            `json:"parent_genome_sha256"`
	ChildGenomeID        string            `json:"child_genome_id,omitempty"`
	ChildGenomeSHA256    string            `json:"child_genome_sha256,omitempty"`
	ModelVersion         string            `json:"model_version"`
	PromptSHA256         string            `json:"prompt_sha256"`
	Sampling             map[string]string `json:"sampling,omitempty"`
	Accepted             bool              `json:"accepted"`
	RejectReason         string            `json:"reject_reason,omitempty"`
	OperationsApplied    int               `json:"operations_applied"`
}

func (a MutationAudit) Hash() (string, error) {
	b, err := json.Marshal(a)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func rawSHA(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// ApplyProposal validates and applies a GPT-OSS structured mutation proposal.
// Invalid/rejected proposals still return an audit with Accepted=false and a
// reason; the parent is never mutated. This function never executes code.
func ApplyProposal(parent Genome, raw []byte, ctx MutationContext, cfg MutationConfig) (Genome, MutationAudit, error) {
	audit := MutationAudit{
		AuditVersion: "kil-ne-mutation-audit.v0", RawProposalSHA256: rawSHA(raw),
		ParentGenomeSHA256: parent.GenomeID, ModelVersion: ctx.ModelVersion,
		PromptSHA256: ctx.PromptSHA256, Sampling: ctx.Sampling,
	}
	reject := func(err error) (Genome, MutationAudit, error) {
		audit.Accepted = false
		audit.RejectReason = err.Error()
		return Genome{}, audit, err
	}
	if err := parent.Validate(); err != nil {
		return reject(err)
	}
	ph, err := parent.Hash()
	if err != nil {
		return reject(err)
	}
	audit.ParentGenomeSHA256 = ph
	if err := ctx.validate(); err != nil {
		return reject(err)
	}
	if err := cfg.validate(); err != nil {
		return reject(err)
	}
	proposal, err := DecodeMutationProposal(raw, cfg)
	if err != nil {
		return reject(err)
	}
	canonical, err := proposal.CanonicalBytes()
	if err != nil {
		return reject(err)
	}
	audit.CanonicalProposalSHA = rawSHA(canonical)
	if proposal.ParentGenomeSHA256 != ph {
		return reject(errors.New("parent_genome_sha256 mismatch"))
	}
	if parent.Generation >= MaxGeneration {
		return reject(errors.New("generation limit reached"))
	}

	child := parent.Clone()
	for i, op := range proposal.Operations {
		if err := applyProposalOperation(&child, op, cfg); err != nil {
			return reject(fmt.Errorf("operation %d: %w", i, err))
		}
		audit.OperationsApplied++
	}
	child.SchemaVersion = parent.SchemaVersion
	child.ParentIDs = []string{parent.GenomeID}
	child.Generation = parent.Generation + 1
	child.GenomeID = "g-llm-" + audit.CanonicalProposalSHA[:20]
	if err := child.Validate(); err != nil {
		return reject(err)
	}
	ch, err := child.Hash()
	if err != nil {
		return reject(err)
	}
	if ch == ph {
		return reject(errors.New("proposal produced an identical genome"))
	}
	audit.Accepted = true
	audit.ChildGenomeID = child.GenomeID
	audit.ChildGenomeSHA256 = ch
	return child, audit, nil
}

func findEdgeIndex(g *Genome, id string) int {
	for i := range g.Edges {
		if g.Edges[i].ID == id {
			return i
		}
	}
	return -1
}

func findNodeIndex(g *Genome, id string) int {
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			return i
		}
	}
	return -1
}

func applyProposalOperation(child *Genome, op MutationOperation, cfg MutationConfig) error {
	switch op.Kind {
	case "adjust_weight":
		idx := findEdgeIndex(child, op.TargetID)
		if idx < 0 {
			return fmt.Errorf("unknown edge target %q", op.TargetID)
		}
		nw := child.Edges[idx].Weight + op.Delta
		nw = clamp(nw, -MaxAbsWeight, MaxAbsWeight)
		if nw == child.Edges[idx].Weight {
			return errors.New("weight adjustment no-op")
		}
		child.Edges[idx].Weight = nw
		return nil
	case "adjust_bias":
		idx := findNodeIndex(child, op.TargetID)
		if idx < 0 || child.Nodes[idx].Kind != NodeLinear {
			return fmt.Errorf("unknown linear target %q", op.TargetID)
		}
		nb := clamp(child.Nodes[idx].Bias+op.Delta, -MaxAbsBias, MaxAbsBias)
		if nb == child.Nodes[idx].Bias {
			return errors.New("bias adjustment no-op")
		}
		child.Nodes[idx].Bias = nb
		return nil
	case "change_activation":
		idx := findNodeIndex(child, op.TargetID)
		if idx < 0 || child.Nodes[idx].Kind != NodeActivation {
			return fmt.Errorf("unknown activation target %q", op.TargetID)
		}
		if child.Nodes[idx].Activation == op.Activation {
			return errors.New("activation unchanged")
		}
		child.Nodes[idx].Activation = op.Activation
		return nil
	case "replace_feature":
		idx := findNodeIndex(child, op.TargetID)
		if idx < 0 || child.Nodes[idx].Kind != NodeInput {
			return fmt.Errorf("unknown input target %q", op.TargetID)
		}
		declared := false
		for _, f := range child.Features {
			if f.ID == op.FeatureID {
				declared = true
				break
			}
		}
		if !declared {
			return fmt.Errorf("feature %q is not declared", op.FeatureID)
		}
		if child.Nodes[idx].FeatureID == op.FeatureID {
			return errors.New("feature unchanged")
		}
		child.Nodes[idx].FeatureID = op.FeatureID
		return nil
	default:
		return fmt.Errorf("unknown operation %q", op.Kind)
	}
}
