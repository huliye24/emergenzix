package strategy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
)

// StrategyLibraryRecord is an immutable strategy-library/player record.
// State is reused from the strategy evidence lifecycle.
type StrategyLibraryRecord struct {
	ID              string           `json:"id"`
	Version         int              `json:"version"`
	Family          string           `json:"family"`
	Symbols         []string         `json:"symbols,omitempty"`
	FeatureMask     uint64           `json:"feature_mask,omitempty"`
	ConsensusPhases []string         `json:"consensus_phases,omitempty"`
	DivergenceMin   float64          `json:"divergence_min,omitempty"`
	DivergenceMax   float64          `json:"divergence_max,omitempty"`
	LanguageEvents  []string         `json:"language_events,omitempty"`
	Reflexivity     []string         `json:"reflexivity_stages,omitempty"`
	RiskUSDT        float64          `json:"risk_usdt,omitempty"`
	MaxTranches     int              `json:"max_tranches,omitempty"`
	State           PromotionState   `json:"state"`
	OwnerApproved   bool             `json:"owner_approved"`
	RosterRole      string           `json:"roster_role,omitempty"`
	PreviousVersion int              `json:"previous_version,omitempty"`
	EvidenceRefs    []EvidenceRecord `json:"evidence_refs,omitempty"`
}

// StrategyLibrary stores immutable strategy/player records by id@version.
// It never promotes records or places orders.
type StrategyLibrary struct {
	mu      sync.RWMutex
	records map[string]*StrategyLibraryRecord
}

func NewStrategyLibrary() *StrategyLibrary {
	return &StrategyLibrary{records: map[string]*StrategyLibraryRecord{}}
}

func libraryKey(id string, version int) string {
	return fmt.Sprintf("%s@%d", strings.TrimSpace(id), version)
}

func (r *StrategyLibraryRecord) ComputeDigest() (string, error) {
	if r == nil {
		return "", errors.New("nil strategy library record")
	}
	copyRecord := *r
	copyRecord.EvidenceRefs = append([]EvidenceRecord(nil), r.EvidenceRefs...)
	data, err := json.Marshal(copyRecord)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func validLibraryState(state PromotionState) bool {
	switch state {
	case StateResearch, StateHistorical, StatePaper, StateLiveApproved, StateRetired:
		return true
	default:
		return false
	}
}

func hasEvidenceKind(records []EvidenceRecord, kind EvidenceKind) bool {
	for _, record := range records {
		if record.Kind == kind {
			return true
		}
	}
	return false
}

func (l *StrategyLibrary) Register(record *StrategyLibraryRecord) error {
	if record == nil {
		return errors.New("nil strategy library record")
	}
	id := strings.TrimSpace(record.ID)
	if id == "" {
		return errors.New("strategy id is empty")
	}
	if record.Version <= 0 {
		return errors.New("strategy version must be > 0")
	}
	if !validLibraryState(record.State) {
		return fmt.Errorf("unsupported strategy lifecycle state %q", record.State)
	}
	switch record.State {
	case StatePaper:
		if !hasEvidenceKind(record.EvidenceRefs, EvidenceHistorical) || !hasEvidenceKind(record.EvidenceRefs, EvidencePaper) {
			return fmt.Errorf("paper strategy %s requires historical and paper evidence", libraryKey(id, record.Version))
		}
	case StateLiveApproved:
		if !record.OwnerApproved {
			return fmt.Errorf("live strategy %s requires explicit owner approval", libraryKey(id, record.Version))
		}
		if !hasEvidenceKind(record.EvidenceRefs, EvidenceHistorical) || !hasEvidenceKind(record.EvidenceRefs, EvidencePaper) {
			return fmt.Errorf("live strategy %s requires historical and paper evidence", libraryKey(id, record.Version))
		}
	}
	if record.FeatureMask != 0 && len(record.Symbols) == 0 {
		return errors.New("feature-mask strategy requires at least one allowed symbol")
	}
	key := libraryKey(id, record.Version)
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, exists := l.records[key]; exists {
		return fmt.Errorf("strategy library record already exists for %s", key)
	}
	copyRecord := *record
	copyRecord.EvidenceRefs = append([]EvidenceRecord(nil), record.EvidenceRefs...)
	copyRecord.Symbols = append([]string(nil), record.Symbols...)
	copyRecord.ConsensusPhases = append([]string(nil), record.ConsensusPhases...)
	copyRecord.LanguageEvents = append([]string(nil), record.LanguageEvents...)
	copyRecord.Reflexivity = append([]string(nil), record.Reflexivity...)
	copyRecord.ID = id
	l.records[key] = &copyRecord
	return nil
}

// Get returns a defensive copy of one strategy-library record.
func (l *StrategyLibrary) Get(id string, version int) (StrategyLibraryRecord, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	record, ok := l.records[libraryKey(id, version)]
	if !ok {
		return StrategyLibraryRecord{}, false
	}
	out := *record
	out.EvidenceRefs = append([]EvidenceRecord(nil), record.EvidenceRefs...)
	out.Symbols = append([]string(nil), record.Symbols...)
	out.ConsensusPhases = append([]string(nil), record.ConsensusPhases...)
	out.LanguageEvents = append([]string(nil), record.LanguageEvents...)
	out.Reflexivity = append([]string(nil), record.Reflexivity...)
	return out, true
}

// List returns defensive copies in insertion order.
func (l *StrategyLibrary) List() []StrategyLibraryRecord {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]StrategyLibraryRecord, 0, len(l.records))
	for _, record := range l.records {
		copyRecord := *record
		copyRecord.EvidenceRefs = append([]EvidenceRecord(nil), record.EvidenceRefs...)
		copyRecord.Symbols = append([]string(nil), record.Symbols...)
		copyRecord.ConsensusPhases = append([]string(nil), record.ConsensusPhases...)
		copyRecord.LanguageEvents = append([]string(nil), record.LanguageEvents...)
		copyRecord.Reflexivity = append([]string(nil), record.Reflexivity...)
		out = append(out, copyRecord)
	}
	return out
}
