package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
)

// WorldManifest binds a frozen KHS market cohort with scenario, execution assumptions, benchmark, and seed namespace.
// It is content-addressed: the Hash method returns a deterministic identifier for the manifest.
// All fields are required; constructor validates presence.
// It does not perform any I/O or network operations.
// The design follows the constraints of this repository: pure Go stdlib, no external dependencies.

// WorldManifest represents a canonical, immutable experiment configuration.
// All string fields are required and must be non-empty.
// The identifiers are presumed to be stable hashes (e.g., SHA256) provided by callers.
// The struct intentionally contains only the minimal fields required for the tests.
// Additional attributes can be added later without breaking hash immutability.
type WorldManifest struct {
	DataID            string `json:"data_id"`
	UniverseID        string `json:"universe_id"`
	Cutoff            string `json:"cutoff"`
	Cost              string `json:"cost"`
	Execution         string `json:"execution"`
	Margin            string `json:"margin"`
	Funding           string `json:"funding"`
	Slippage          string `json:"slippage"`
	Benchmark         string `json:"benchmark"`
	Scenario          string `json:"scenario"`
	Seed              string `json:"seed"`
	MarketEventStream string `json:"market_event_stream"`
}

// NewWorldManifest validates input fields and returns a new manifest.
// It returns an error if any field is empty. Caller should supply strings
// that are already sanitized and stable; the function does not verify
// semantic correctness beyond non-empty values.
func NewWorldManifest(
	dataID, universeID, cutoff, cost, execution, margin, funding, slippage, benchmark, scenario, seed, marketEventStream string,
) (*WorldManifest, error) {
	m := &WorldManifest{
		DataID:            dataID,
		UniverseID:        universeID,
		Cutoff:            cutoff,
		Cost:              cost,
		Execution:         execution,
		Margin:            margin,
		Funding:           funding,
		Slippage:          slippage,
		Benchmark:         benchmark,
		Scenario:          scenario,
		Seed:              seed,
		MarketEventStream: marketEventStream,
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return m, nil
}

// Validate checks that all fields are non-empty.
func (m *WorldManifest) Validate() error {
	if m.DataID == "" {
		return errors.New("DataID is required")
	}
	if m.UniverseID == "" {
		return errors.New("UniverseID is required")
	}
	if m.Cutoff == "" {
		return errors.New("Cutoff is required")
	}
	if m.Cost == "" {
		return errors.New("Cost is required")
	}
	if m.Execution == "" {
		return errors.New("Execution is required")
	}
	if m.Margin == "" {
		return errors.New("Margin is required")
	}
	if m.Funding == "" {
		return errors.New("Funding is required")
	}
	if m.Slippage == "" {
		return errors.New("Slippage is required")
	}
	if m.Benchmark == "" {
		return errors.New("Benchmark is required")
	}
	if m.Scenario == "" {
		return errors.New("Scenario is required")
	}
	if m.Seed == "" {
		return errors.New("Seed is required")
	}
	if m.MarketEventStream == "" {
		return errors.New("MarketEventStream is required")
	}
	return nil
}

// Hash returns a SHA256 hex string of the canonical JSON representation.
func (m *WorldManifest) Hash() (string, error) {
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

// String returns the JSON representation for debugging.
func (m *WorldManifest) String() string {
	b, _ := json.MarshalIndent(m, "", "  ")
	return string(b)
}
