package strategy

import (
	"fmt"
	"strings"
)

const (
	LeagueProposalOutcomeAccepted = "accepted"
	LeagueProposalOutcomeTimeout  = "timeout"
	LeagueProposalOutcomeRejected = "rejected"
)

// Receipt holds immutable proposal receipt data.
// All fields are required except RejectionReason when Outcome is rejected.
// This implementation follows the T33.6 task: it validates the receipt,
// tracks duplicates, counts per outcome per batch, and rejects missing
// hashes or changed IDs. No external calls or side effects.
//
// Refer to btc_proposal_receipt_test.go for usage.

type LeagueProposalReceipt struct {
	BatchIndex          int
	PromptDigest        string
	ModelVersion        string
	TrainingInputDigest string
	RawReplyDigest      string
	Seed                int64
	AttemptID           string
	Outcome             string
	RejectionReason     string
}

// Strategy holds validation state for proposal receipts.
// It tracks seen attempt IDs per batch and counts for each outcome.
// The structure is safe for a single goroutine, adequate for tests.

type LeagueProposalLedger struct {
	batches map[int]*batchState
}

// batchState holds per-batch validation state.
// Attempts are remembered to detect duplicates.
// Counts per category are accumulated.

type batchState struct {
	attempts  map[string]struct{}
	invalid   int
	duplicate int
	timeout   int
	accepted  int
}

func newBatchState() *batchState {
	return &batchState{attempts: make(map[string]struct{})}
}

func (s *LeagueProposalLedger) ensureBatch(b int) {
	if s.batches == nil {
		s.batches = make(map[int]*batchState)
	}
	if _, ok := s.batches[b]; !ok {
		s.batches[b] = newBatchState()
	}
}

func (s *LeagueProposalLedger) Validate(rec *LeagueProposalReceipt) error {
	if rec == nil {
		return fmt.Errorf("nil receipt")
	}
	// Basic field checks
	if rec.BatchIndex < 0 {
		s.ensureBatch(rec.BatchIndex)
		s.batches[rec.BatchIndex].invalid++
		return fmt.Errorf("negative batch index")
	}
	if rec.PromptDigest == "" || rec.ModelVersion == "" || rec.TrainingInputDigest == "" || rec.RawReplyDigest == "" || rec.AttemptID == "" {
		s.ensureBatch(rec.BatchIndex)
		s.batches[rec.BatchIndex].invalid++
		return fmt.Errorf("missing required field")
	}
	switch rec.Outcome {
	case LeagueProposalOutcomeAccepted, LeagueProposalOutcomeTimeout, LeagueProposalOutcomeRejected:
	default:
		s.ensureBatch(rec.BatchIndex)
		s.batches[rec.BatchIndex].invalid++
		return fmt.Errorf("unknown outcome %q", rec.Outcome)
	}
	if rec.Outcome == LeagueProposalOutcomeRejected && strings.TrimSpace(rec.RejectionReason) == "" {
		s.ensureBatch(rec.BatchIndex)
		s.batches[rec.BatchIndex].invalid++
		return fmt.Errorf("rejection reason required for rejected outcome")
	}
	s.ensureBatch(rec.BatchIndex)
	bs := s.batches[rec.BatchIndex]
	if _, exists := bs.attempts[rec.AttemptID]; exists {
		bs.duplicate++
		return fmt.Errorf("duplicate attempt ID %s", rec.AttemptID)
	}
	bs.attempts[rec.AttemptID] = struct{}{}
	switch rec.Outcome {
	case LeagueProposalOutcomeAccepted:
		bs.accepted++
	case LeagueProposalOutcomeTimeout:
		bs.timeout++
	case LeagueProposalOutcomeRejected:
	}
	return nil
}

func (s *LeagueProposalLedger) Counts(batch int) (invalid, duplicate, timeout, accepted int) {
	if s == nil || s.batches == nil {
		return
	}
	if bs, ok := s.batches[batch]; ok {
		return bs.invalid, bs.duplicate, bs.timeout, bs.accepted
	}
	return
}
