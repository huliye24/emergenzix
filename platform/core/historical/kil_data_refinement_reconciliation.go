package historical

import "strings"

// KILDA05Disposition enumerates possible reconciliation outcomes.
const (
	KILDA05DispositionRetained    = "Retained"
	KILDA05DispositionCleaned     = "Cleaned"
	KILDA05DispositionRejected    = "Rejected"
	KILDA05DispositionDuplicate   = "Duplicate"
	KILDA05DispositionQuarantined = "Quarantined"
	KILDA05DispositionUnknown     = "Unknown"
)

// KILDA05Raw represents a raw data row.
type KILDA05Raw struct {
	ID     string
	Data   string
	Source string
}

// KILDA05Receipt represents a refinement receipt.
type KILDA05Receipt struct {
	ID     string
	Data   string
	Reason string
	Source string
}

// KILDA05DispositionDetail contains reconciliation details.
type KILDA05DispositionDetail struct {
	Status   string
	Original string
	New      string
	Reason   string
	Source   string
}

// KILDA05Reconcile compares raw rows with refinement receipts and returns a map
// from row ID to disposition details.
func KILDA05Reconcile(raw []KILDA05Raw, receipts []KILDA05Receipt) map[string]KILDA05DispositionDetail {
	rawMap := make(map[string]KILDA05Raw, len(raw))
	for _, r := range raw {
		rawMap[r.ID] = r
	}
	// Count receipts per ID to detect duplicates.
	receiptCount := make(map[string]int)
	for _, rec := range receipts {
		receiptCount[rec.ID]++
	}
	result := make(map[string]KILDA05DispositionDetail)
	// Process raw rows.
	for id, r := range rawMap {
		// Gather all receipts matching this ID.
		recs := []KILDA05Receipt{}
		for _, rec := range receipts {
			if rec.ID == id {
				recs = append(recs, rec)
			}
		}
		if len(recs) == 0 {
			result[id] = KILDA05DispositionDetail{Status: KILDA05DispositionRejected, Original: r.Data}
			continue
		}
		if len(recs) > 1 {
			result[id] = KILDA05DispositionDetail{Status: KILDA05DispositionDuplicate, Original: r.Data}
			continue
		}
		rec := recs[0]
		if strings.Contains(strings.ToLower(rec.Reason), "quarantine") {
			result[id] = KILDA05DispositionDetail{Status: KILDA05DispositionQuarantined, Original: r.Data, Reason: rec.Reason, Source: rec.Source}
			continue
		}
		if rec.Data == r.Data {
			result[id] = KILDA05DispositionDetail{Status: KILDA05DispositionRetained, Original: r.Data, Source: rec.Source}
		} else {
			reason := rec.Reason
			if reason == "" {
				reason = "value changed"
			}
			result[id] = KILDA05DispositionDetail{Status: KILDA05DispositionCleaned, Original: r.Data, New: rec.Data, Reason: reason, Source: rec.Source}
		}
	}
	// Handle receipts with no matching raw row.
	for _, rec := range receipts {
		if _, ok := rawMap[rec.ID]; ok {
			continue
		}
		status := KILDA05DispositionUnknown
		if receiptCount[rec.ID] > 1 {
			status = KILDA05DispositionDuplicate
		}
		result[rec.ID] = KILDA05DispositionDetail{Status: status, New: rec.Data, Reason: rec.Reason, Source: rec.Source}
	}
	return result
}
