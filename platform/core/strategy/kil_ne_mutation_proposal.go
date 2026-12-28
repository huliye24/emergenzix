package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
)

// KilNeMutationProposal is an immutable offline AI/research change request for a neural genome mutation.
// It is data only: it cannot write execution state, call a model on the decision path or authorize live trading.
// The JSON representation is strictly bounded: only the fields defined below are allowed, in the specified order.
// The version must be exactly "kil-ne-mutation.v0".
// CanonicalParentGenomeSHA must be a 64‑character hex string (sha256 hash).
// Hypothesis and FalsifiableEvidenceIDs are required.
// Operation specifies the mutation to apply and is restricted to approved kinds and a finite parameter.
// Using UnmarshalJSON with Decoder set to DisallowUnknownFields ensures duplicate or unknown fields are rejected.
// Validation checks that all constraints are satisfied.
// Digest returns a deterministic sha256 hex string of the marshaled JSON.
// Note: No model calls, risk, or live execution logic is present.

type KILNE08OperationKind string

const (
	KILNE08KindAdjustWeight    KILNE08OperationKind = "adjust_weight"
	KILNE08KindAdjustBias      KILNE08OperationKind = "adjust_bias"
	KILNE08KindAddEdge         KILNE08OperationKind = "add_edge"
	KILNE08KindRemoveEdge      KILNE08OperationKind = "remove_edge"
	KILNE08KindSplitEdge       KILNE08OperationKind = "split_edge"
	KILNE08KindReplaceActivate KILNE08OperationKind = "replace_activation"
)

// KilNeMutationOperation defines the type of mutation.
// It must use one of the supported OperationKind values.
// TargetID references a node or edge identifier. Parameter value is numeric and must be finite.
// The Parameter range for safety is [-10.0, 10.0] inclusive.
// This struct is embedded for clarity.
type KILNE08KilNeMutationOperation struct {
	Kind      KILNE08OperationKind `json:"kind"`
	TargetID  string               `json:"target_id"`
	Parameter float64              `json:"parameter"`
}

// KilNeMutationProposal holds the mutation request.
// All exported fields are part of the JSON payload.
// The struct has a single operation field.
// genesis patch may add more fields later but for this card we only support one operation.
type KILNE08KilNeMutationProposal struct {
	Version                  string                        `json:"version"`
	CanonicalParentGenomeSHA string                        `json:"canonical_parent_genome_sha"`
	Hypothesis               string                        `json:"hypothesis"`
	FalsifiableEvidenceIDs   []string                      `json:"falsifiable_evidence_ids"`
	Operation                KILNE08KilNeMutationOperation `json:"operation"`
}

// UnmarshalJSON ensures only the defined fields are present and no duplicates.
func (p *KILNE08KilNeMutationProposal) UnmarshalJSON(data []byte) error {
	// Use a decoder to detect unknowns and duplicate keys.
	dec := json.NewDecoder(strings.NewReader(string(data)))
	dec.DisallowUnknownFields()
	// Read start of object
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '{' {
		return fmt.Errorf("expected object token")
	}

	// Track seen field names and validate against allowed set.
	allowed := map[string]struct{}{
		"version":                     {},
		"canonical_parent_genome_sha": {},
		"hypothesis":                  {},
		"falsifiable_evidence_ids":    {},
		"operation":                   {},
	}
	seen := make(map[string]bool)
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return err
		}
		key, ok := keyTok.(string)
		if !ok {
			return fmt.Errorf("expected string key")
		}
		if _, ok := allowed[key]; !ok {
			return fmt.Errorf("unknown field %s", key)
		}
		if seen[key] {
			return fmt.Errorf("duplicate field %s", key)
		}
		seen[key] = true
		// Consume the value token entirely.
		if err := dec.Decode(&struct{}{}); err != nil {
			return err
		}
	}
	// Expect end of object
	if tok, err = dec.Token(); err != nil {
		return err
	}
	if delim, ok := tok.(json.Delim); !ok || delim != '}' {
		return fmt.Errorf("expected end object token")
	}
	// Now normal unmarshal into struct
	if err := json.Unmarshal(data, p); err != nil {
		return err
	}
	return nil
}

// Validate checks all constraints: required fields, format, bounds.
func (p *KILNE08KilNeMutationProposal) Validate() error {
	if p == nil {
		return errors.New("nil proposal")
	}
	if strings.TrimSpace(p.Version) != "kil-ne-mutation.v0" {
		return fmt.Errorf("invalid version %q", p.Version)
	}
	// SHA must be 64 hex chars
	if len(p.CanonicalParentGenomeSHA) != 64 || !KILNE08isHex(p.CanonicalParentGenomeSHA) {
		return fmt.Errorf("invalid canonical_parent_genome_sha %q", p.CanonicalParentGenomeSHA)
	}
	if strings.TrimSpace(p.Hypothesis) == "" {
		return errors.New("hypothesis is required")
	}
	if len(p.FalsifiableEvidenceIDs) == 0 {
		return errors.New("at least one falsifiable evidence id required")
	}
	for _, id := range p.FalsifiableEvidenceIDs {
		if strings.TrimSpace(id) == "" {
			return errors.New("evidence id cannot be empty")
		}
	}
	// Operation validation
	if err := KILNE08validateOperation(p.Operation); err != nil {
		return err
	}
	return nil
}

func KILNE08isHex(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

func KILNE08validateOperation(op KILNE08KilNeMutationOperation) error {
	switch op.Kind {
	case KILNE08KindAdjustWeight, KILNE08KindAdjustBias, KILNE08KindAddEdge, KILNE08KindRemoveEdge, KILNE08KindSplitEdge, KILNE08KindReplaceActivate:
		// allowed
	default:
		return fmt.Errorf("unsupported operation kind %q", op.Kind)
	}
	if strings.TrimSpace(op.TargetID) == "" {
		return errors.New("operation target_id is required")
	}
	if math.IsNaN(op.Parameter) || math.IsInf(op.Parameter, 0) {
		return errors.New("operation parameter must be a finite number")
	}
	if op.Parameter < -10.0 || op.Parameter > 10.0 {
		return fmt.Errorf("operation parameter %v out of bounds [-10,10]", op.Parameter)
	}
	return nil
}

// Digest returns a deterministic SHA256 hex string of the canonical JSON representation.
func (p *KILNE08KilNeMutationProposal) Digest() (string, error) {
	if p == nil {
		return "", errors.New("nil proposal")
	}
	data, err := json.Marshal(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
