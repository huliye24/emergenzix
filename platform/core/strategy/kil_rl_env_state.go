package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

// Allowed phases for the KIL RL environment state.
var KILRL07allowedPhases = map[string]bool{
	"generating":         true,
	"pending_evaluation": true,
	"terminal":           true,
}

// KilRLEnvState represents an immutable snapshot of an RL generation environment.
// All fields are read‑only after construction. The constructor performs validation
// consistent with the task description.
//
// The struct is intentionally kept simple; it contains only the data required
// for the specification and no external behaviour.

type KILRL07KilRLEnvState struct {
	EpisodeID          string   `json:"episode_id"`
	Prefix             []string `json:"prefix"`
	StackSummary       string   `json:"stack_summary"`
	GrammarVersion     string   `json:"grammar_version"`
	RemainingSteps     int      `json:"remaining_steps"`
	RemainingWork      int      `json:"remaining_work"`
	ParentPoolHash     string   `json:"parent_pool_hash"`
	DevelopmentSplitID string   `json:"development_split_id"`
	Phase              string   `json:"phase"`
}

// NewKilRLEnvState constructs a new environment state with validation.
func KILRL07NewKilRLEnvState(
	episodeID string,
	prefix []string,
	stackSummary string,
	grammarVersion string,
	remainingSteps int,
	remainingWork int,
	parentPoolHash string,
	developmentSplitID string,
	phase string,
) (*KILRL07KilRLEnvState, error) {
	if episodeID == "" {
		return nil, errors.New("episodeID is required")
	}
	if len(prefix) == 0 {
		return nil, errors.New("prefix cannot be empty")
	}
	// Detect duplicate tokens in the prefix.
	seen := make(map[string]bool)
	for _, t := range prefix {
		if seen[t] {
			return nil, fmt.Errorf("duplicate token %s in prefix", t)
		}
		seen[t] = true
	}
	if grammarVersion == "" {
		return nil, errors.New("grammarVersion is required")
	}
	if remainingSteps < 0 {
		return nil, errors.New("remainingSteps cannot be negative")
	}
	if remainingWork < 0 {
		return nil, errors.New("remainingWork cannot be negative")
	}
	if parentPoolHash == "" {
		return nil, errors.New("parentPoolHash is required")
	}
	if developmentSplitID == "" {
		return nil, errors.New("developmentSplitID is required")
	}
	if !KILRL07allowedPhases[phase] {
		return nil, fmt.Errorf("unknown phase %s", phase)
	}
	if phase == "terminal" && remainingSteps > 0 {
		return nil, errors.New("terminal phase must have zero remainingSteps")
	}
	if phase == "generating" && remainingSteps == 0 {
		return nil, errors.New("generating phase must have >0 remainingSteps")
	}

	// Copy the prefix slice to ensure immutability.
	prefixCopy := make([]string, len(prefix))
	copy(prefixCopy, prefix)

	return &KILRL07KilRLEnvState{
		EpisodeID:          episodeID,
		Prefix:             prefixCopy,
		StackSummary:       stackSummary,
		GrammarVersion:     grammarVersion,
		RemainingSteps:     remainingSteps,
		RemainingWork:      remainingWork,
		ParentPoolHash:     parentPoolHash,
		DevelopmentSplitID: developmentSplitID,
		Phase:              phase,
	}, nil
}

// PrefixHash returns a canonical SHA-256 hex digest of the JSON representation
// of the Prefix slice. This provides a deterministic comparison key for the
// ordered token prefix.
func (s *KILRL07KilRLEnvState) PrefixHash() string {
	b, _ := json.Marshal(s.Prefix)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Hash computes a deterministic SHA-256 hex string of the environment state
// JSON representation. It is useful for equality comparison and storage.
func (s *KILRL07KilRLEnvState) Hash() string {
	b, _ := json.Marshal(s)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// String returns a human‑readable representation.
func (s *KILRL07KilRLEnvState) String() string {
	return fmt.Sprintf("KilRLEnvState{Episode:%s Phase:%s RemainingSteps:%d Hash:%s}", s.EpisodeID, s.Phase, s.RemainingSteps, s.Hash())
}
