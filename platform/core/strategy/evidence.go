package strategy

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// EvidenceKind identifies the provenance of a strategy evidence record.
type EvidenceKind string

const (
	EvidenceHistorical EvidenceKind = "historical"
	EvidencePaper      EvidenceKind = "paper"
	EvidenceGame       EvidenceKind = "game"
)

// PromotionState is the factual state of a strategy version. Promotion is
// always an explicit audit action; it never places orders.
type PromotionState string

const (
	StateResearch     PromotionState = "research"
	StateHistorical   PromotionState = "historical"
	StatePaper        PromotionState = "paper"
	StateLiveApproved PromotionState = "live_approved"
	StateRetired      PromotionState = "retired"
)

// EvidenceRecord links a strategy version to an immutable run artifact.
type EvidenceRecord struct {
	Kind         EvidenceKind `json:"kind"`
	RunID        string       `json:"run_id"`
	ArtifactPath string       `json:"artifact_path"`
	Hash         string       `json:"hash"`
}

// StrategyEvidence is the auditable state of one strategy version.
type StrategyEvidence struct {
	ID            string           `json:"id"`
	Version       int              `json:"version"`
	State         PromotionState   `json:"state"`
	OwnerApproved bool             `json:"owner_approved"`
	Records       []EvidenceRecord `json:"records"`
	// evidenceIndex maps a composite key of Kind and RunID to a dummy struct
	// for fast duplicate detection. It is maintained under the same mutex.
	evidenceIndex map[string]struct{}
}

// EvidenceRegistry stores versioned strategy evidence. It is deliberately
// independent of execution and never grants automatic live permission.
type EvidenceRegistry struct {
	mu    sync.RWMutex
	items map[string]*StrategyEvidence
}

func NewEvidenceRegistry() *EvidenceRegistry {
	return &EvidenceRegistry{items: map[string]*StrategyEvidence{}}
}

func evidenceKey(id string, version int) string {
	return fmt.Sprintf("%s@%d", strings.TrimSpace(id), version)
}

func (r *EvidenceRegistry) Register(id string, version int) error {
	id = strings.TrimSpace(id)
	if id == "" {
		return errors.New("strategy id is empty")
	}
	if version <= 0 {
		return errors.New("strategy version must be > 0")
	}
	k := evidenceKey(id, version)

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.items[k]; exists {
		return fmt.Errorf("strategy evidence already exists for %s", k)
	}

	// Create a new strategy evidence with an empty index map
	reg := &StrategyEvidence{ID: id, Version: version, State: StateResearch, evidenceIndex: map[string]struct{}{}}
	r.items[k] = reg
	return nil
}

func validKind(kind EvidenceKind) bool {
	return kind == EvidenceHistorical || kind == EvidencePaper || kind == EvidenceGame
}

func validHash(hash string) bool {
	if len(hash) != sha256HexLen {
		return false
	}
	_, err := hex.DecodeString(hash)
	return err == nil
}

const sha256HexLen = 64

func (r *EvidenceRegistry) AddEvidence(id string, version int, record EvidenceRecord) error {
	if strings.TrimSpace(record.RunID) == "" {
		return errors.New("evidence run_id is required")
	}
	if strings.TrimSpace(record.ArtifactPath) == "" {
		return errors.New("evidence artifact_path is required")
	}
	if !validKind(record.Kind) {
		return fmt.Errorf("unsupported evidence kind %q", record.Kind)
	}
	if !validHash(record.Hash) {
		return errors.New("evidence hash must be a 64-character SHA-256 hex string")
	}
	k := evidenceKey(id, version)

	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[k]
	if !ok {
		return fmt.Errorf("strategy %s is not registered", k)
	}

	// Composite key for duplicate detection
	dupKey := string(record.Kind) + "\x00" + record.RunID
	if _, exists := item.evidenceIndex[dupKey]; exists {
		return fmt.Errorf("duplicate evidence %s for %s", record.RunID, k)
	}

	item.Records = append(item.Records, record)
	item.evidenceIndex[dupKey] = struct{}{}
	return nil
}

func hasKind(records []EvidenceRecord, kind EvidenceKind) bool {
	for _, record := range records {
		if record.Kind == kind {
			return true
		}
	}
	return false
}

func (r *EvidenceRegistry) Promote(id string, version int, state PromotionState, ownerApproved bool) error {
	k := evidenceKey(id, version)

	r.mu.Lock()
	defer r.mu.Unlock()
	item, ok := r.items[k]
	if !ok {
		return fmt.Errorf("strategy %s is not registered", k)
	}

	switch state {
	case StateResearch, StateRetired:
		// Allowed without further evidence; retired is terminal by policy.
	case StateHistorical:
		if !hasKind(item.Records, EvidenceHistorical) {
			return fmt.Errorf("historical promotion requires historical evidence for %s", k)
		}
	case StatePaper:
		if !hasKind(item.Records, EvidenceHistorical) || !hasKind(item.Records, EvidencePaper) {
			return fmt.Errorf("paper promotion requires historical and paper evidence for %s", k)
		}
	case StateLiveApproved:
		if !ownerApproved {
			return fmt.Errorf("live promotion requires explicit owner approval for %s", k)
		}
		if !hasKind(item.Records, EvidenceHistorical) || !hasKind(item.Records, EvidencePaper) {
			return fmt.Errorf("live promotion requires historical and paper evidence for %s", k)
		}
	default:
		return fmt.Errorf("unsupported promotion state %q", state)
	}
	item.State = state
	item.OwnerApproved = ownerApproved
	return nil
}

func (r *EvidenceRegistry) Get(id string, version int) (StrategyEvidence, bool) {

	r.mu.RLock()
	defer r.mu.RUnlock()
	item, ok := r.items[evidenceKey(id, version)]
	if !ok {
		return StrategyEvidence{}, false
	}
	out := *item
	out.Records = append([]EvidenceRecord(nil), item.Records...)
	return out, true
}
