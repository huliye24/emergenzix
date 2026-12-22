package strategy

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

// RawEvidenceInput holds the raw evidence data from any source.
type RawEvidenceInput struct {
	Stage            Stage
	RunID            string
	ArtifactPath     string
	Hash             string // SHA-256 hex
	Symbol           string
	PriceCostVersion string // 64-char hex
	FailureReason    string // for live review
	Sealed           bool
	LiveKey          bool
	Account          bool
	PrivateRival     bool
}

// LoopEvidence aggregates evidence for a candidate after validation.
type LoopEvidence struct {
	ID       string
	Version  int
	Evidence []EvidenceRecord
}

// NewLoopEvidence validates raw evidence inputs and returns a normalized loop evidence.
func NewLoopEvidence(id string, version int, inputs []RawEvidenceInput) (*LoopEvidence, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("candidate id is empty")
	}
	if version <= 0 {
		return nil, errors.New("version must be > 0")
	}
	recs := make([]EvidenceRecord, 0, len(inputs))
	runSeen := make(map[string]struct{}, len(inputs))
	for _, in := range inputs {
		// Basic fields
		if strings.TrimSpace(in.RunID) == "" {
			return nil, errors.New("evidence run_id is required")
		}
		if strings.TrimSpace(in.ArtifactPath) == "" {
			return nil, errors.New("evidence artifact_path is required")
		}
		// Check duplicates
		if _, ok := runSeen[in.RunID]; ok {
			return nil, fmt.Errorf("duplicate evidence run_id: %s", in.RunID)
		}
		runSeen[in.RunID] = struct{}{}
		// Stage check
		switch in.Stage {
		case StageGame, StageHistorical, StagePaper:
			// OK
		case StageLiveReview:
			if in.FailureReason == "" {
				return nil, errors.New("live review requires failure reason")
			}
		default:
			return nil, fmt.Errorf("unknown stage %q", in.Stage)
		}
		// Reject sealed/live/local data
		if in.Sealed || in.LiveKey || in.Account || in.PrivateRival {
			return nil, errors.New("sealed or private evidence not allowed")
		}
		// Validate hash
		if len(in.Hash) != 64 {
			return nil, errors.New("hash length must be 64")
		}
		if _, err := hex.DecodeString(in.Hash); err != nil {
			return nil, fmt.Errorf("hash not hex: %w", err)
		}
		// Validate price/cost version
		if len(in.PriceCostVersion) != 64 {
			return nil, errors.New("price/cost version must be 64 hex")
		}
		if _, err := hex.DecodeString(in.PriceCostVersion); err != nil {
			return nil, fmt.Errorf("price/cost version not hex: %w", err)
		}
		// Validate symbol
		if strings.TrimSpace(in.Symbol) == "" {
			return nil, errors.New("symbol is required")
		}
		// Build EvidenceRecord
		kind := EvidenceHistorical
		switch in.Stage {
		case StageGame:
			kind = EvidenceGame
		case StageHistorical:
			kind = EvidenceHistorical
		case StagePaper:
			kind = EvidencePaper
		}
		recs = append(recs, EvidenceRecord{
			Kind:         kind,
			RunID:        strings.TrimSpace(in.RunID),
			ArtifactPath: strings.TrimSpace(in.ArtifactPath),
			Hash:         in.Hash,
		})
	}
	return &LoopEvidence{ID: strings.TrimSpace(id), Version: version, Evidence: recs}, nil
}
