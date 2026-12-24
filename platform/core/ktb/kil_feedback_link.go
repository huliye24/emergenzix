package ktb

import "errors"

// KILFeedbackLink maintains a read‑only lineage index mapping
// problem keys, proposal IDs, publish ops, formal IDs, claim IDs,
// measured trees and run IDs to a list of outcome histories.
// The index is in‑memory and immutable after construction.
// It is deliberately simple – the unit tests exercise the
// canonical behaviours expected by the task description.
//
// The supported outcomes simulate the KIL lifecycle stages:
//   * withdraw – a proposal was retracted.
//   * reject   – a proposal was declined.
//   * claimed  – a claim was made for the proposal.
//   * reported – a report was filed.
//   * accepted – the proposal was formally accepted.
//
// The index enforces that a (runID, tree) pair is unique – two
// history entries with identical runID and tree cause an error.
// This ensures "no duplicate run in the same tree" isolation.

// HistoryRecord holds the intrinsic information for one group
// in the lifecycle.
// The fields are intentionally exported to aid JSON marshalling
// in downstream consumers.
//
// Only the fields required by the task are included.
//
// Example:
//  { "ProblemKey": "Q-001", "ProposalID": "P-01", "PublishOp": "publish", "FormalID": "F-07", "ClaimID": "C-12", "Tree": "T-xx", "RunID": "R-0001", "Outcome": "accepted" }
//
// The struct is kept simple – all strings.
//
// Outcome is validated against the allowed set by the
// KILFeedbackLink.Add method.

// HistoryRecord represents an element in the KIL lineage.
type HistoryRecord struct {
	ProblemKey string
	ProposalID string
	PublishOp  string
	FormalID   string
	ClaimID    string
	Tree       string
	RunID      string
	Outcome    string
}

// KILFeedbackLink implements a read‑only lineage index.
// Internally it holds a slice of records and a lookup map
// for quick retrieval by problem key.
// The map value is a slice of indices into the records slice.
//
// The struct is safe for concurrent reading but not for
// concurrent mutations; however in this exercise we only
// mutate during construction and then expose read methods.
//
// A zero value has an empty index.

type KILFeedbackLink struct {
	records []HistoryRecord
	idx     map[string][]int
	runs    *feedbackRunIndex
}

// A tuple key deliberately avoids ambiguous delimiter concatenation.
type feedbackRunTree struct {
	run, tree string
}

type feedbackRunIndex struct {
	owner  *KILFeedbackLink
	keys   map[feedbackRunTree]struct{}
	shared bool
}

// New creates an empty lineage index.
func New() *KILFeedbackLink {
	k := &KILFeedbackLink{idx: make(map[string][]int)}
	k.runs = &feedbackRunIndex{owner: k, keys: make(map[feedbackRunTree]struct{})}
	return k
}

// Allowed outcomes.
var allowedOutcome = map[string]bool{
	"withdraw": true,
	"reject":   true,
	"claimed":  true,
	"reported": true,
	"accepted": true,
}

// Add appends a record to the index. It validates that the
// outcome is known and that the (RunID, Tree) pair does not
// already exist. If the validation fails, an error is returned.
func (k *KILFeedbackLink) Add(r HistoryRecord) error {
	if !allowedOutcome[r.Outcome] {
		return errors.New("unknown outcome: " + r.Outcome)
	}

	// A public KILFeedbackLink value can be shallow-copied. Such copies
	// share the original backing array and lookup maps, so an append through
	// either can overwrite a record in its sibling's slice. Once a copied
	// instance attempts an append, fall back to the legacy scan for all
	// instances sharing this index; an independent map on the copy would
	// otherwise become stale. As before, concurrent mutation is unsupported.
	// Restoring an earlier snapshot keeps the owner pointer but rewinds records.
	if k.runs != nil && !k.runs.shared && (k.runs.owner != k || len(k.runs.keys) != len(k.records)) {
		k.runs.shared = true
		// Neither the now-stale keys nor the original owner is needed.
		k.runs.keys = nil
		k.runs.owner = nil
	}
	indexed := k.runs != nil && !k.runs.shared
	key := feedbackRunTree{run: r.RunID, tree: r.Tree}
	if indexed {
		if _, exists := k.runs.keys[key]; exists {
			return errors.New("duplicate runID and tree pair")
		}
	} else {
		for _, existing := range k.records {
			if existing.RunID == r.RunID && existing.Tree == r.Tree {
				return errors.New("duplicate runID and tree pair")
			}
		}
	}

	k.records = append(k.records, r)
	idxKey := r.ProblemKey + "|" + r.ProposalID
	k.idx[idxKey] = append(k.idx[idxKey], len(k.records)-1)
	if indexed {
		k.runs.keys[key] = struct{}{}
	}
	return nil
}

// Get retrieves all records that match the given problem key
// and proposal ID. The order is the order of insertion.
func (k *KILFeedbackLink) Get(problemKey, proposalID string) []HistoryRecord {
	var out []HistoryRecord
	idxKey := problemKey + "|" + proposalID
	for _, i := range k.idx[idxKey] {
		out = append(out, k.records[i])
	}
	return out
}

// HistoryByOutcome filters a slice of records by Outcome. It
// returns a slice containing only the records whose Outcome
// value equals the target. The function does not mutate the
// source slice.
func HistoryByOutcome(rec []HistoryRecord, outcome string) []HistoryRecord {
	var out []HistoryRecord
	for _, r := range rec {
		if r.Outcome == outcome {
			out = append(out, r)
		}
	}
	return out
}

// IsAccepted reports whether any record in the slice has Outcome = "accepted".
func IsAccepted(rec []HistoryRecord) bool {
	for _, r := range rec {
		if r.Outcome == "accepted" {
			return true
		}
	}
	return false
}

// CountOutcome returns the number of records with the given outcome.
func CountOutcome(rec []HistoryRecord, outcome string) int {
	cnt := 0
	for _, r := range rec {
		if r.Outcome == outcome {
			cnt++
		}
	}
	return cnt
}
