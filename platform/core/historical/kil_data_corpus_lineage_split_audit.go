package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
)

// KILDA07_CorpusItem represents a single corpus element.
// It contains a unique ID, an assigned split (e.g. train, dev, holdout), raw content that
// can be hashed to generate a fingerprint, and a lineage slice that names ancestor items.
// The lineage must be non‑nil; an empty slice indicates an unknown lineage.
// The ID and Split fields are used for audit logic.
//
// The struct and all related functions are prefixed with the ticket identifier to avoid
// accidental leakage into other packages.
//
// Note: this file is intentionally lightweight – no external dependencies, no
// mutable state, no side‑effects, and deterministic handling of inputs.
//
// The package is deliberately named historical to match the surrounding codebase.
//
// Example usage (in tests):
//   items := []KILDA07_CorpusItem{{ID:"a", Split:"train", Content:"foo", Lineage:[]string{"root"}}, ...}
//   status := KILDA07_AuditCorpus(items)
//   fmt.Println(status["a"]) // "OK"

type KILDA07_CorpusItem struct {
	ID      string
	Split   string // "train", "dev", or "holdout"
	Content string
	Lineage []string
}

// KILDA07_Fingerprint computes a deterministic SHA‑256 hash of the provided content and
// returns it as a hex string. The function is exported for convenience but is
// intentionally not exposed as a method to avoid race conditions or accidental
// mutation.
func KILDA07_Fingerprint(content string) string {
	h := sha256.Sum256([]byte(content))
	return hex.EncodeToString(h[:])
}

// KILDA07_AuditCorpus inspects a collection of CorpusItem objects and returns
// a map keyed by the item ID whose value is a status string. Valid statuses are:
//   - "OK": No issues detected for the item.
//   - "DUPLICATE": The item shares a fingerprint with one or more items in a
//     different split. This indicates a cross‑split duplication or potential
//     leakage.
//   - "UNKNOWN": The item's lineage is nil or empty; its provenance cannot
//     be verified.
//
// The function is deterministic: given the same input items, the produced map
// will be identical regardless of order.
func KILDA07_AuditCorpus(items []KILDA07_CorpusItem) map[string]string {
	// Ensure deterministic output by sorting the input slice by ID.
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })

	// Fingerprint to items mapping.
	fpMap := make(map[string][]KILDA07_CorpusItem)
	for _, it := range items {
		fp := KILDA07_Fingerprint(it.Content)
		fpMap[fp] = append(fpMap[fp], it)
	}

	status := make(map[string]string)
	for _, it := range items {
		// Default status.
		state := "OK"
		// Unknown lineage check.
		if len(it.Lineage) == 0 {
			state = "UNKNOWN"
		} else {
			// Duplicate cross‑split detection.
			fp := KILDA07_Fingerprint(it.Content)
			for _, o := range fpMap[fp] {
				if o.ID == it.ID {
					continue
				}
				if o.Split != it.Split {
					state = "DUPLICATE"
					break
				}
			}
		}
		status[it.ID] = state
	}
	return status
}

// KILDA07_AuditResultString provides a human‑readable string representation of the audit results.
func KILDA07_AuditResultString(results map[string]string) string {
	var s string
	for id, st := range results {
		s += fmt.Sprintf("%s: %s\n", id, st)
	}
	return s
}
