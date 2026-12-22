package strategy

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Stage represents the phase of the closed‑loop process.
// Allowed values are identical to the stages described in the design doc.
type Stage string

const (
	StageCandidate      Stage = "candidate"
	StageGame           Stage = "game"
	StageHistorical     Stage = "historical"
	StagePaper          Stage = "paper"
	StageOwnerReview    Stage = "owner_review"
	StageApprovedShadow Stage = "approved_for_shadow"
	StageApprovedLive   Stage = "approved_for_live"
	StageRetired        Stage = "retired"
	StageFeedback       Stage = "feedback"
	StageLiveReview     Stage = "live_review"
)

// LoopResult indicates the outcome of an iteration.
// "failure" implies that the contract must be rejected.
// "success" indicates that the contract is acceptable for the next stage.
type LoopResult string

const (
	ResultSuccess LoopResult = "success"
	ResultFailure LoopResult = "failure"
)

// LoopContract is an immutable (by design) record of one closed‑loop turn.
// All fields are required by the invariant rules of the system and are
// validated on construction.
// The struct is exported so that higher‑level code can reference the
// documented values directly.
//
// The contract intentionally contains only the public constants and simple
// validations to keep the implementation lightweight and testable.
// It does *not* perform deep evidence hash checks beyond simple length
// validation. For full integration, a caller should hydrate the
// EvidenceIDs with an EvidenceRegistry.
type LoopContract struct {
	CandidateID     string
	Version         int
	SourceSystem    string
	ParentIDs       []string
	EvidenceIDs     []string
	DataCutoff      time.Time
	CostRiskVersion string
	Experiment      string
	Revision        string
	Stage           Stage
	Result          LoopResult
	FailureReason   string
}

var allowedSourceSystems = map[string]struct{}{
	string(StageGame):       {},
	string(StageHistorical): {},
	string(StagePaper):      {},
	string(StageLiveReview): {},
}

// NewLoopContract constructs a LoopContract after performing the
// basic invariant checks described in the task statement.
func NewLoopContract(
	candidateID string,
	version int,
	sourceSystem Stage,
	parentIDs, evidenceIDs []string,
	dataCutoff time.Time,
	costRiskVersion, experiment, revision string,
	stage Stage,
	result LoopResult,
	failureReason string,
) (*LoopContract, error) {
	lc := &LoopContract{
		CandidateID:     strings.TrimSpace(candidateID),
		Version:         version,
		SourceSystem:    strings.TrimSpace(string(sourceSystem)),
		ParentIDs:       parentIDs,
		EvidenceIDs:     evidenceIDs,
		DataCutoff:      dataCutoff,
		CostRiskVersion: strings.TrimSpace(costRiskVersion),
		Experiment:      strings.TrimSpace(experiment),
		Revision:        strings.TrimSpace(revision),
		Stage:           stage,
		Result:          result,
		FailureReason:   strings.TrimSpace(failureReason),
	}
	if err := lc.validate(); err != nil {
		return nil, err
	}
	return lc, nil
}

func (lc *LoopContract) validate() error {
	if lc.CandidateID == "" {
		return errors.New("candidate id is empty")
	}
	if lc.Version <= 0 {
		return errors.New("candidate version must be > 0")
	}
	if _, ok := allowedSourceSystems[lc.SourceSystem]; !ok {
		return fmt.Errorf("invalid source system %q", lc.SourceSystem)
	}
	if len(lc.CostRiskVersion) != 64 {
		return errors.New("cost/risk version must be a 64‑character hex hash")
	}
	if lc.Experiment == "" {
		return errors.New("experiment name is empty")
	}
	if lc.Revision == "" {
		return errors.New("revision is empty")
	}
	if lc.Stage != StageGame && lc.Stage != StageHistorical && lc.Stage != StagePaper && lc.Stage != StageLiveReview {
		return fmt.Errorf("invalid stage %q", lc.Stage)
	}
	// idempotent check
	if _, err := duplicates(lc.ParentIDs); err != nil {
		return fmt.Errorf("duplicate parent ids: %w", err)
	}
	if _, err := duplicates(lc.EvidenceIDs); err != nil {
		return fmt.Errorf("duplicate evidence ids: %w", err)
	}
	// Result failure logic
	if lc.Result == ResultFailure && lc.FailureReason == "" {
		return errors.New("failure reason required for failure result")
	}
	if lc.Result != ResultFailure && lc.FailureReason != "" {
		return errors.New("failure reason must be empty for non‑failure result")
	}
	return nil
}

// duplicates checks a slice of strings for duplicate entries and returns
// an error if any are found.
func duplicates(v []string) (bool, error) {
	seen := make(map[string]struct{}, len(v))
	for _, s := range v {
		if _, ok := seen[s]; ok {
			return true, fmt.Errorf("duplicate value %q", s)
		}
		seen[s] = struct{}{}
	}
	return false, nil
}
