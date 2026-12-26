package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// LabelWindow represents a labeled time window.
type LabelWindow struct {
	ID        string
	Start     time.Time
	End       time.Time
	Sealed    bool
	Validated bool
}

// Exclusion records a window that was purged with a reason.
type Exclusion struct {
	ID     string
	Hash   string
	Reason string
}

// PurgeOverlaps performs a chronological fold‑plan audit, purging
// windows that overlap with validation or sealed windows, are older
// than the embargo period, or are malformed/duplicate. It returns
// the remaining windows and a list of exclusions, each with a
// deterministic hash of the ID and boundaries.
func PurgeOverlaps(
	windows []LabelWindow,
	validation []LabelWindow,
	sealed []LabelWindow,
	now time.Time,
	embargo time.Duration,
) (purged []LabelWindow, exclusions []Exclusion) {
	// Keep track of seen IDs for duplicate detection.
	idSeen := make(map[string]bool)
	// Prepare interval sets for overlap checks.
	valSet := buildIntervalSet(validation)
	sealedSet := buildIntervalSet(sealed)

	for _, w := range windows {
		// Duplicate detection.
		if idSeen[w.ID] {
			exclusions = append(exclusions, Exclusion{w.ID, hashWindow(w), "duplicate"})
			continue
		}
		idSeen[w.ID] = true

		// Malformed interval.
		if !w.Start.Before(w.End) {
			exclusions = append(exclusions, Exclusion{w.ID, hashWindow(w), "malformed"})
			continue
		}

		// Embargo check: window start must be >= now-embargo.
		if w.Start.Before(now.Add(-embargo)) {
			exclusions = append(exclusions, Exclusion{w.ID, hashWindow(w), "embargo"})
			continue
		}

		// Sealed reuse detection: if window is sealed and overlaps an existing sealed window.
		if w.Sealed && isOverlap(w, sealedSet) {
			exclusions = append(exclusions, Exclusion{w.ID, hashWindow(w), "sealed_reuse"})
			continue
		}

		// Overlap with validation windows.
		if isOverlap(w, valSet) {
			exclusions = append(exclusions, Exclusion{w.ID, hashWindow(w), "validation_overlap"})
			continue
		}

		// Window passes all checks.
		purged = append(purged, w)
	}
	return
}

// intervalSet helps with overlap checks.
type intervalSet struct {
	windows []LabelWindow
}

func buildIntervalSet(ws []LabelWindow) intervalSet {
	return intervalSet{windows: ws}
}

// isOverlap returns true if target overlaps any interval in set
// (half‑open [start, end)).
func isOverlap(target LabelWindow, set intervalSet) bool {
	for _, w := range set.windows {
		if target.Start.Before(w.End) && target.End.After(w.Start) {
			return true
		}
	}
	return false
}

// hashWindow returns deterministic hash of window ID and boundaries.
func hashWindow(w LabelWindow) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%s", w.ID, w.Start.UTC().Format(time.RFC3339Nano), w.End.UTC().Format(time.RFC3339Nano))))
	return hex.EncodeToString(h[:])
}
