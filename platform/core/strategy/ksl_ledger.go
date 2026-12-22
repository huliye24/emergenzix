package strategy

import (
	"errors"
	"time"
)

// Stage represents the lifecycle stage of an entry.
// The zero value corresponds to the undefined state.
// The order of constants defines a natural progression.
// Values that are used by the ledger are exported for
// test and downstream consumption.
//
// Note: this enum is intentionally small; it can be
// extended if new stages are added in future tasks.

type Stage int

const (
	StageCandidate Stage = iota
	StageGame
	StageHistorical
	StagePaper
	StageOwnerReview
	StageApprovedShadow
	StageApprovedLive
	StageRetired
	StageFeedback
)

// String returns a human readable representation of a Stage.
func (s Stage) String() string {
	switch s {
	case StageCandidate:
		return "candidate"
	case StageGame:
		return "game"
	case StageHistorical:
		return "historical"
	case StagePaper:
		return "paper"
	case StageOwnerReview:
		return "owner_review"
	case StageApprovedShadow:
		return "approved_for_shadow"
	case StageApprovedLive:
		return "approved_for_live"
	case StageRetired:
		return "retired"
	case StageFeedback:
		return "feedback"
	default:
		return "unknown"
	}
}

// Record is an append‑only entry in the ledger.
// Fields that are required by the problem statement are available.
// All fields are exported; however, callers should only modify
// NewRecord and not mutate the slice directly.
//
// The ledger performs validation during creation and guarantees
// immutability of the slice.

type Record struct {
	// ID uniquely identifies a candidate or strategy.
	ID string
	// Version of the candidate/strategy.
	Version string
	// Symbol used for lookup (e.g. token symbol).
	Symbol string
	// EvidenceHashes contains a map of evidence blob names to
	// SHA‑256 hashes. All evidence values must be present.
	EvidenceHashes map[string]string
	// Stage of the workflow.
	Stage Stage
	// Actor represents the entity proposing or reviewing.
	Actor string
	// UTC time when the record was created.
	UTC time.Time
	// Reason contains a textual justification.
	Reason string
	// LiveEligible is computed automatically. Only records
	// that satisfy the approval conditions will have true.
	LiveEligible bool
}

// Ledger is a minimal append‑only ledger.
// It stores all records in memory. In a real system this would
// be persisted to disk or a database.
// The ledger is not thread safe; callers must provide external
// synchronization if required.

type Ledger struct {
	records []*Record
	// idx is a map from ID to record index allowing duplicate lookup.
	idx map[string]int
}

// NewLedger creates an empty ledger.
func NewLedger() *Ledger {
	return &Ledger{idx: make(map[string]int)}
}

// errMissingEvidence signals that the provided evidence map was nil or empty.
var errMissingEvidence = errors.New("missing evidence")

// errDuplicateID signals the provided ID already exists.
var errDuplicateID = errors.New("duplicate id")

// errIllegalTransition signals that the requested stage transition is not valid.
var errIllegalTransition = errors.New("illegal transition")

// errLiveUnavailable signals that a live stage is requested but the candidate is not
// eligible for live slots.
var errLiveUnavailable = errors.New("live not eligible")

// validateStage ensures that a new record follows the allowed progression.
// For simplicity we only enforce that later stages cannot be inserted for a
// different ID exported. Since the ledger is append‑only, duplicates are
// rejected via idx map.
func (l *Ledger) validateStage(id string, newStage Stage) error {
	if idx, ok := l.idx[id]; ok {
		existing := l.records[idx]
		if newStage <= existing.Stage {
			return errIllegalTransition
		}
	}
	return nil
}

// computeLiveEligible returns true when an ID has reached ApprovedShadow stage.
func (l *Ledger) computeLiveEligible(id string) bool {
	if idx, ok := l.idx[id]; ok {
		r := l.records[idx]
		return r.Stage == StageApprovedShadow
	}
	return false
}

// AddRecord implements the append‑only creation semantics.
// It validates evidence presence, detects duplicate IDs, and ensures
// stage transitions are strictly increasing.
// The LiveEligible flag is set automatically for records that
// are eligible for live after approval.
func (l *Ledger) AddRecord(rec *Record) error {
	if rec == nil {
		return errors.New("nil record")
	}

	if rec.EvidenceHashes == nil || len(rec.EvidenceHashes) == 0 {
		return errMissingEvidence
	}

	if _, dup := l.idx[rec.ID]; dup {
		return errDuplicateID
	}

	if err := l.validateStage(rec.ID, rec.Stage); err != nil {
		return err
	}

	// LiveEligible logic
	if rec.Stage == StageApprovedLive {
		if !l.computeLiveEligible(rec.ID) {
			return errLiveUnavailable
		}
		rec.LiveEligible = true
	}

	// Append the immutable record.
	l.records = append(l.records, rec)
	l.idx[rec.ID] = len(l.records) - 1
	return nil
}

// Records returns a copy of the ledger records for inspection.
func (l *Ledger) Records() []*Record {
	out := make([]*Record, len(l.records))
	copy(out, l.records)
	return out
}
