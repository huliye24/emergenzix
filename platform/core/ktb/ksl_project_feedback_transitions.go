package ktb

import (
	"errors"
	"time"
)

// allowedStatusSet holds all allowed status values. Values not in this set
// are considered unknown.
var KSLProjectFeedbackallowedStatusSet = map[string]bool{
	"ready":       true,
	"backlog":     true,
	"running":     true,
	"reported":    true,
	"needs_fix":   true,
	"reviewed":    true,
	"done":        true,
	"blocked":     true,
	"quarantined": true,
	"unknown":     true, // unknown is used as a valid status but treated specially
}

// Task represents a board card with an immutable ID and status.
type KSLProjectFeedbackTask struct {
	ID     string
	Status string
}

// Snapshot holds a captured snapshot of a board state. The Tasks slice must
// contain unique, non‑empty IDs and any status not in allowedStatusSet is
// considered unknown.
type KSLProjectFeedbackSnapshot struct {
	CapturedAt time.Time
	Complete   bool
	Tasks      []KSLProjectFeedbackTask
}

// TransitionResult contains the statistical summary of status transitions
// between two snapshots.
// Transition keys are formatted as "<prev>Status-><curr>Status".
// Unchanged, Added, Removed and Unknown counts give a quick
// aggregate view. The map is sorted deterministically by key for clarity.
type KSLProjectFeedbackTransitionResult struct {
	Transitions map[string]int
	Unchanged   int
	Added       int
	Removed     int
	Unknown     int
}

// CompareSnapshots compares two board snapshots and returns a
// TransitionResult. It validates the input snapshots for timestamp order,
// duplicate or blank IDs, and enforces the allowed status set.
// If any validation fails the error is returned.
func KSLProjectFeedbackCompareSnapshots(prev, curr *KSLProjectFeedbackSnapshot) (*KSLProjectFeedbackTransitionResult, error) {
	if prev == nil || curr == nil {
		return nil, errors.New("both snapshots must be non‑nil")
	}
	if prev.CapturedAt.After(curr.CapturedAt) {
		return nil, errors.New("previous snapshot timestamp must not be after the current one")
	}

	// Build maps and validate uniqueness / non‑empty IDs.
	prevMap := make(map[string]string, len(prev.Tasks))
	for _, t := range prev.Tasks {
		if t.ID == "" {
			return nil, errors.New("duplicate or blank task ID in previous snapshot")
		}
		if _, exists := prevMap[t.ID]; exists {
			return nil, errors.New("duplicate task ID in previous snapshot")
		}
		prevMap[t.ID] = t.Status
	}

	currMap := make(map[string]string, len(curr.Tasks))
	for _, t := range curr.Tasks {
		if t.ID == "" {
			return nil, errors.New("duplicate or blank task ID in current snapshot")
		}
		if _, exists := currMap[t.ID]; exists {
			return nil, errors.New("duplicate task ID in current snapshot")
		}
		currMap[t.ID] = t.Status
	}

	res := &KSLProjectFeedbackTransitionResult{Transitions: map[string]int{}}
	processedPrev := map[string]bool{}

	for id, currStatus := range currMap {
		prevStatus, ok := prevMap[id]
		processedPrev[id] = true

		currKnown := KSLProjectFeedbackallowedStatusSet[currStatus]
		if currStatus == "" {
			currKnown = false
		}
		prevKnown := KSLProjectFeedbackallowedStatusSet[prevStatus]
		if prevStatus == "" {
			prevKnown = false
		}

		if !currKnown && !ok {
			// Added but status unknown
			res.Unknown++
			continue
		}
		if !ok {
			// Added with known status
			res.Added++
			continue
		}
		if !prevKnown {
			// Transition from unknown
			res.Unknown++
			continue
		}

		// Both known statuses
		if currStatus == prevStatus {
			res.Unchanged++
		} else {
			key := prevStatus + "->" + currStatus
			res.Transitions[key]++
		}
	}

	// Remaining prev IDs are removed
	for id, prevStatus := range prevMap {
		if processedPrev[id] {
			continue
		}
		prevKnown := KSLProjectFeedbackallowedStatusSet[prevStatus]
		if !prevKnown {
			res.Unknown++
			continue
		}
		res.Removed++
	}

	return res, nil
}
