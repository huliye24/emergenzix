package strategy

import (
	"time"
)

// KSLStatusView provides a read‑only projection of the KSL ledger and
// associated runtime state for a single owner. It aggregates stage
// counts, identifies the most advanced candidate, collects evidence
// hashes, and exposes remaining live‑side state for display.
//
// The struct is intentionally simple and immutable after construction to
// keep the view consistent for a snapshot of the ledger.

type KSLStatusView struct {
	// Ledger contains the underlying append‑only records.
	Ledger *Ledger

	// StageCounts is a map of Stage to the number of records seen.
	StageCounts map[Stage]int

	// ActiveCandidate is the record with the highest stage rank.
	ActiveCandidate *Record

	// EvidenceHashes aggregates the evidence hashes from all records.
	EvidenceHashes map[string]string

	// LeaseHeartbeat represents the last heartbeat observed from the
	// owner lease. It is left zero for read‑only view (built by the
	// caller).
	LeaseHeartbeat time.Time

	// OwnerQueue holds the ids of candidate records awaiting owner
	// review. For a read‑only view it is empty.
	OwnerQueue []string

	// RiskBudget is the maximum risk capacity for the owner.
	RiskBudget float64

	// LastError is the last error string seen during processing.
	LastError string
}

// NewKSLStatusView constructs a KSLStatusView from a ledger and a risk
// budget. It pre‑computes the aggregated information for quick read‑only
// consumption.
func NewKSLStatusView(ledger *Ledger, riskBudget float64) *KSLStatusView {
	if ledger == nil {
		ledger = NewLedger()
	}

	sv := &KSLStatusView{
		Ledger:         ledger,
		StageCounts:    make(map[Stage]int),
		EvidenceHashes: make(map[string]string),
		LeaseHeartbeat: time.Time{},
		OwnerQueue:     nil,
		RiskBudget:     riskBudget,
		LastError:      "",
	}

	// Count stages and aggregate evidence hashes.
	for _, rec := range ledger.Records() {
		sv.StageCounts[rec.Stage]++
		for k, v := range rec.EvidenceHashes {
			sv.EvidenceHashes[k] = v
		}
	}

	// Determine the most advanced candidate.
	var best *Record
	maxRank := -1
	for _, rec := range ledger.Records() {
		rank := stageRank(rec.Stage)
		if rank > maxRank {
			maxRank = rank
			best = rec
		}
	}
	sv.ActiveCandidate = best

	return sv
}
