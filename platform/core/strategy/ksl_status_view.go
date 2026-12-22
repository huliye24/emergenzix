package strategy

import "sort"

// KSLStatusView provides read‑only access to a Ledger’s state aggregated per candidate.
// The view is constructed from a snapshot of the ledger; subsequent ledger updates
// are not reflected. This allows tests to evaluate the view logic independently.
//
// The API is intentionally small – sufficient for the unit tests that accompany
// this change. Consumers can extend the view in the future.

type KSLStatusView struct {
	ledger *Ledger
}

// NewKSLStatusView creates a new view from the provided ledger snapshot.
func NewKSLStatusView(l *Ledger) *KSLStatusView {
	return &KSLStatusView{ledger: l}
}

// RecordsForID returns all records belonging to the given ID, ordered by stage rank
// (ascending => Candidate to Feedback). If the ID is unknown an empty slice is
// returned.
func (v *KSLStatusView) RecordsForID(id string) []*Record {
	recs := v.ledger.Records()
	var out []*Record
	for _, r := range recs {
		if r.ID == id {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return stageRank(out[i].Stage) < stageRank(out[j].Stage)
	})
	return out
}

// LatestRecord returns the record with the highest stage for the given ID or
// nil if no record exists.
func (v *KSLStatusView) LatestRecord(id string) *Record {
	recs := v.ledger.Records()
	var latest *Record
	for _, r := range recs {
		if r.ID != id {
			continue
		}
		if latest == nil || stageRank(r.Stage) > stageRank(latest.Stage) {
			// Preserve pointer from slice
			latest = r
		}
	}
	return latest
}

// EvidenceHashes returns the EvidenceHashes map from the latest record of the
// given ID. If the ID is unknown nil is returned.
func (v *KSLStatusView) EvidenceHashes(id string) map[string]string {
	latest := v.LatestRecord(id)
	if latest == nil {
		return nil
	}
	return latest.EvidenceHashes
}

// Lease indicates whether the latest record for the given ID is a live
// eligible record (i.e. StageApprovedLive).
func (v *KSLStatusView) Lease(id string) bool {
	latest := v.LatestRecord(id)
	if latest == nil {
		return false
	}
	return latest.Stage == StageApprovedLive
}

// Pending returns true if the latest stage for the ID is before StageApprovedLive.
// This is a very small interpretation of the original specification.
func (v *KSLStatusView) Pending(id string) bool {
	latest := v.LatestRecord(id)
	if latest == nil {
		return false
	}
	return stageRank(latest.Stage) < stageRank(StageApprovedLive)
}

// Budget returns the Symbol of the latest record – a placeholder for a more
// elaborate budgeting calculation in the future.
func (v *KSLStatusView) Budget(id string) string {
	latest := v.LatestRecord(id)
	if latest == nil {
		return "UNKNOWN"
	}
	return latest.Symbol
}

// RecentError is a stub returning an empty string. In a real system this could
// return the most recent error message if a record contains an Error field.
func (v *KSLStatusView) RecentError(id string) string {
	// Placeholder: ledger records currently do not carry errors.
	return ""
}
