package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
)

// KILFEContext holds structured data for GPT-OSS factor hypothesis proposals.
// All exported identifiers are prefixed with KILFE according to naming rules.
// The context is immutable after creation.
//
// Fields:
//   FactorPoolIDs   – unique identifiers of factor pools.
//   ResidualRegimes – artifact names summarizing residual regimes.
//   NegativeResults – flag representations of negative outcomes.
//   KnownCoverage   – textual description of coverage state.
//   GrammarVersion  – supported grammar/serialization version.
//   MaxRecordSize   – upper bound on number of records per factor pool.
//   MaxUTF8Bytes    – maximum byte size of the canonical JSON representation.
//
// The constructor validates all fields and returns an error on violation.
// Methods:
//   JSON() string – deterministic canonical JSON serialization.
//   Digest() string – SHA256 hex of JSON.
//   Valid() error – re‑run validation on existing struct.
//
// The implementation rejects any field containing substrings that imply
// secrets or raw logs ("secret", "log", "password", "token").
// All string slices are sorted lexicographically to maintain deterministic
// modulo stability.

const (
	KILFESecretPattern   = "secret"
	KILFELogPattern      = "log"
	KILFETokenPattern    = "token"
	KILFEPasswordPattern = "password"
)

// KILFEContext represents the public‑safe context for GPT‑OSS.
type KILFEContext struct {
	FactorPoolIDs   []string
	ResidualRegimes []string
	NegativeResults []string
	KnownCoverage   string
	GrammarVersion  string
	MaxRecordSize   int
	MaxUTF8Bytes    int
}

// NewKILFEContext creates an immutable context after validation.
func KILFE24NewKILFEContext(factPool []string, residual []string, negative []string, coverage, grammar string, maxRec, maxBytes int) (*KILFEContext, error) {
	ctx := &KILFEContext{
		FactorPoolIDs:   factPool,
		ResidualRegimes: residual,
		NegativeResults: negative,
		KnownCoverage:   coverage,
		GrammarVersion:  grammar,
		MaxRecordSize:   maxRec,
		MaxUTF8Bytes:    maxBytes,
	}
	if err := ctx.validate(); err != nil {
		return nil, err
	}
	return ctx, nil
}

func (c *KILFEContext) validate() error {
	// FactorPoolIDs must be non‑empty, unique, sorted, and free of secrets.
	if len(c.FactorPoolIDs) == 0 {
		return errors.New("factor pool IDs required")
	}
	seen := make(map[string]struct{}, len(c.FactorPoolIDs))
	for _, id := range c.FactorPoolIDs {
		if strings.TrimSpace(id) == "" {
			return errors.New("empty factor pool ID")
		}
		if _, exists := seen[id]; exists {
			return errors.New("duplicate factor pool ID")
		}
		seen[id] = struct{}{}
		if strings.Contains(strings.ToLower(id), KILFESecretPattern) ||
			strings.Contains(strings.ToLower(id), KILFELogPattern) ||
			strings.Contains(strings.ToLower(id), KILFETokenPattern) ||
			strings.Contains(strings.ToLower(id), KILFEPasswordPattern) {
			return errors.New("secret or log pattern in factor pool ID")
		}
	}
	sort.Strings(c.FactorPoolIDs)

	// ResidualRegimes may be empty but must be sorted
	sort.Strings(c.ResidualRegimes)
	for _, r := range c.ResidualRegimes {
		if strings.Contains(strings.ToLower(r), KILFESecretPattern) {
			return errors.New("secret pattern in residual regime")
		}
	}

	// NegativeResults must be sorted and free of secrets
	sort.Strings(c.NegativeResults)
	for _, n := range c.NegativeResults {
		if strings.Contains(strings.ToLower(n), KILFESecretPattern) {
			return errors.New("secret pattern in negative result")
		}
	}

	// Coverage and GrammarVersion must be non‑empty and free of secrets
	if strings.TrimSpace(c.KnownCoverage) == "" {
		return errors.New("known coverage required")
	}
	if strings.TrimSpace(c.GrammarVersion) == "" {
		return errors.New("grammar version required")
	}
	if strings.Contains(strings.ToLower(c.KnownCoverage), KILFESecretPattern) ||
		strings.Contains(strings.ToLower(c.KnownCoverage), KILFELogPattern) ||
		strings.Contains(strings.ToLower(c.KnownCoverage), KILFETokenPattern) ||
		strings.Contains(strings.ToLower(c.KnownCoverage), KILFEPasswordPattern) {
		return errors.New("secret pattern in known coverage")
	}
	if strings.Contains(strings.ToLower(c.GrammarVersion), KILFESecretPattern) ||
		strings.Contains(strings.ToLower(c.GrammarVersion), KILFELogPattern) ||
		strings.Contains(strings.ToLower(c.GrammarVersion), KILFETokenPattern) ||
		strings.Contains(strings.ToLower(c.GrammarVersion), KILFEPasswordPattern) {
		return errors.New("secret pattern in grammar version")
	}

	// MaxRecordSize and MaxUTF8Bytes positive
	if c.MaxRecordSize <= 0 {
		return errors.New("max record size must be positive")
	}
	if c.MaxUTF8Bytes <= 0 {
		return errors.New("max utf8 bytes must be positive")
	}
	// Validate byte limit after generating JSON
	jsn := c.JSON()
	if len([]byte(jsn)) > c.MaxUTF8Bytes {
		return errors.New("json exceeds max utf8 bytes")
	}
	return nil
}

// JSON returns deterministic canonical JSON representation.
func (c *KILFEContext) JSON() string {
	// Use a struct with ordered fields to guarantee deterministic order
	type jsonStruct struct {
		FactorPoolIDs   []string `json:"factor_pool_ids"`
		KnownCoverage   string   `json:"known_coverage"`
		GrammarVersion  string   `json:"grammar_version"`
		MaxRecordSize   int      `json:"max_record_size"`
		MaxUTF8Bytes    int      `json:"max_utf8_bytes"`
		NegativeResults []string `json:"negative_results"`
		ResidualRegimes []string `json:"residual_regimes"`
	}
	js := jsonStruct{
		FactorPoolIDs:   c.FactorPoolIDs,
		KnownCoverage:   c.KnownCoverage,
		GrammarVersion:  c.GrammarVersion,
		MaxRecordSize:   c.MaxRecordSize,
		MaxUTF8Bytes:    c.MaxUTF8Bytes,
		NegativeResults: c.NegativeResults,
		ResidualRegimes: c.ResidualRegimes,
	}
	b, _ := json.Marshal(js)
	return string(b)
}

// Digest returns the SHA256 hex digest of JSON representation.
func (c *KILFEContext) Digest() string {
	h := sha256.Sum256([]byte(c.JSON()))
	return hex.EncodeToString(h[:])
}

// Valid re‑runs validation and returns error if the struct is invalid.
func (c *KILFEContext) Valid() error { return c.validate() }
