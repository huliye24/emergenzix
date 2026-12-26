package ktb

import (
	"errors"
	"sort"
	"strings"
	"time"
)

// allowedStatusSet holds all allowed status values. Values not in this set
// are considered unknown.
var allowedStatusSet = map[string]bool{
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
type Task struct {
	ID     string
	Status string
}

// Snapshot holds a captured snapshot of a board state. The Tasks slice must
// contain unique, non‑empty IDs and any status not in allowedStatusSet is
// considered unknown.
type Snapshot struct {
	CapturedAt time.Time
	Complete   bool
	Tasks      []Task
}

// TransitionResult contains the statistical summary of status transitions
// between two snapshots.
// Transition keys are formatted as "<prev>Status-><curr>Status".
// Unchanged, Added, Removed and Unknown counts give a quick
// aggregate view. The map is sorted deterministically by key for clarity.
type TransitionResult struct {
	Matched     int
	Comparable  bool
	Keys        []string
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
func CompareSnapshots(prev, curr *Snapshot) (*TransitionResult, error) {
	if curr == nil || curr.CapturedAt.IsZero() {
		return nil, errors.New("missing current snapshot")
	}
	res := &TransitionResult{Transitions: map[string]int{}}
	if prev == nil {
		prev = &Snapshot{}
	} else if prev.CapturedAt.IsZero() || !prev.CapturedAt.Before(curr.CapturedAt) {
		return nil, errors.New("invalid snapshot order")
	}
	// Build maps and validate uniqueness / non‑empty IDs.
	prevMap := make(map[string]string, len(prev.Tasks))
	for _, t := range prev.Tasks {
		if strings.TrimSpace(t.ID) == "" {
			return nil, errors.New("duplicate or blank task ID in previous snapshot")
		}
		if _, exists := prevMap[t.ID]; exists {
			return nil, errors.New("duplicate task ID in previous snapshot")
		}
		prevMap[t.ID] = t.Status
	}

	currMap := make(map[string]string, len(curr.Tasks))
	for _, t := range curr.Tasks {
		if strings.TrimSpace(t.ID) == "" {
			return nil, errors.New("duplicate or blank task ID in current snapshot")
		}
		if _, exists := currMap[t.ID]; exists {
			return nil, errors.New("duplicate task ID in current snapshot")
		}
		currMap[t.ID] = t.Status
	}

	if !prev.Complete || !curr.Complete {
		res.Unknown = len(currMap)
		for id := range prevMap {
			if _, ok := currMap[id]; !ok {
				res.Unknown++
			}
		}
		return res, nil
	}
	res.Comparable = true
	for id, now := range currMap {
		old, ok := prevMap[id]
		if !ok {
			res.Added++
			continue
		}
		res.Matched++
		if old == "unknown" || now == "unknown" || !allowedStatusSet[old] || !allowedStatusSet[now] {
			res.Unknown++
			continue
		}
		if old == now {
			res.Unchanged++
			continue
		}
		res.Transitions[old+"->"+now]++
	}
	res.Removed = len(prevMap) - res.Matched
	for k := range res.Transitions {
		res.Keys = append(res.Keys, k)
	}
	sort.Strings(res.Keys)
	return res, nil
}
