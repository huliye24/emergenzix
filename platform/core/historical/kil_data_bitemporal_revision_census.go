package historical

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

// KILDA04Revision represents an immutable revision record.
// All fields are required and must satisfy the invariant rules
// enforced during NewKILDA04RevisionCensus. The type is kept simple
// to keep test fixtures portable.
//
// The event interval [EventStart, EventEnd) is half‑open by convention.
// ObservedAt is when the record was observed; AvailableAt is when
// the record became public. A revision is considered valid only after
// its AvailableAt.
// ContentID uniquely identifies the payload; Predecessor points to
// the previous revision ContentID (empty string for the first).
// Reason documents the correction cause.
type KILDA04Revision struct {
	Source      string
	Instrument  string
	Field       string
	EventStart  time.Time
	EventEnd    time.Time
	ObservedAt  time.Time
	AvailableAt time.Time
	ContentID   string
	Predecessor string
	Reason      string
}

// kilda04RevisionKey uniquely identifies a series of revisions.
func kilda04RevisionKey(r KILDA04Revision) string {
	return fmt.Sprintf("%s|%s|%s|%s|%s", r.Source, r.Instrument, r.Field, r.EventStart.UTC(), r.EventEnd.UTC())
}

// KILDA04RevisionCensus aggregates immutable revisions and allows queries.
// All exported symbols are prefixed with KILDA04.
//
// The constructor validates the series for monotonic Observed/Available
// timestamps, correct Predecessor links, and unique ContentID values.
// It is deterministic; series slices are sorted by ObservedAt.
//
// After construction the state is immutable.
type KILDA04RevisionCensus struct {
	series map[string][]KILDA04Revision
}

// NewKILDA04RevisionCensus builds the census from a slice of revisions.
func NewKILDA04RevisionCensus(revs []KILDA04Revision) (*KILDA04RevisionCensus, error) {
	if len(revs) == 0 {
		return nil, errors.New("no revisions provided")
	}

	series := make(map[string][]KILDA04Revision)
	contentSet := make(map[string]struct{})

	for _, r := range revs {
		// Basic field validation
		if r.EventStart.IsZero() || r.EventEnd.IsZero() || r.ObservedAt.IsZero() || r.AvailableAt.IsZero() {
			return nil, errors.New("timestamp fields cannot be zero")
		}
		if !r.EventStart.Before(r.EventEnd) {
			return nil, errors.New("event interval must be non‑empty")
		}
		if r.ObservedAt.After(r.AvailableAt) {
			return nil, errors.New("observed time must be <= available time")
		}

		k := kilda04RevisionKey(r)
		list := series[k]

		// Unique ContentID globally
		if _, ok := contentSet[r.ContentID]; ok {
			return nil, fmt.Errorf("duplicate content id %s", r.ContentID)
		}
		contentSet[r.ContentID] = struct{}{}

		// Validate series ordering and predecessor
		if len(list) > 0 {
			last := list[len(list)-1]
			if !r.ObservedAt.After(last.ObservedAt) {
				return nil, fmt.Errorf("non‑monotonic observed time for revision %s", r.ContentID)
			}
			if r.AvailableAt.Before(last.AvailableAt) {
				return nil, fmt.Errorf("non‑monotonic available time for revision %s", r.ContentID)
			}
			if r.Predecessor != last.ContentID {
				return nil, fmt.Errorf("predecessor mismatch: expected %s got %s", last.ContentID, r.Predecessor)
			}
		} else {
			if r.Predecessor != "" {
				return nil, fmt.Errorf("first revision of series %s must have empty predecessor", k)
			}
		}

		series[k] = append(list, r)
	}

	// Ensure each series is sorted by ObservedAt
	for _, list := range series {
		sort.Slice(list, func(i, j int) bool { return list[i].ObservedAt.Before(list[j].ObservedAt) })
	}

	return &KILDA04RevisionCensus{series: series}, nil
}

// Timeline returns all revisions sorted by AvailableAt globally.
func (c *KILDA04RevisionCensus) Timeline() []KILDA04Revision {
	all := make([]KILDA04Revision, 0, c.totalCount())
	for _, list := range c.series {
		all = append(all, list...)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].AvailableAt.Before(all[j].AvailableAt) })
	return all
}

func (c *KILDA04RevisionCensus) totalCount() int {
	cnt := 0
	for _, list := range c.series {
		cnt += len(list)
	}
	return cnt
}

// EligibleVersionProof returns the revision available at or before the
// provided cutoff.  If multiple revisions share the same AvailableAt
// timestamp the function reports a conflict.  The method is deterministic.
func (c *KILDA04RevisionCensus) EligibleVersionProof(cutoff time.Time) (*KILDA04Revision, error) {
	// Gather all revisions with AvailableAt <= cutoff
	var candidates []KILDA04Revision
	var latestAt time.Time
	for _, list := range c.series {
		for _, rev := range list {
			if !rev.AvailableAt.After(cutoff) {
				if rev.AvailableAt.After(latestAt) {
					latestAt = rev.AvailableAt
					candidates = []KILDA04Revision{rev}
				} else if rev.AvailableAt.Equal(latestAt) {
					candidates = append(candidates, rev)
				}
			}
		}
	}

	if len(candidates) == 0 {
		return nil, errors.New("no eligible revision at given cutoff")
	}
	if len(candidates) > 1 {
		return nil, errors.New("conflict: multiple revisions share identical available timestamp")
	}
	return &candidates[0], nil
}

// Series returns a copy of the slice of revisions for a given series key.
func (c *KILDA04RevisionCensus) Series(key string) []KILDA04Revision {
	list, ok := c.series[key]
	if !ok {
		return nil
	}
	copied := make([]KILDA04Revision, len(list))
	copied = append(copied[:len(list)], list...)
	return copied
}

// Helper for test construction
func kilda04NewRevision(src, inst, field string, evStart, evEnd, obs, avail time.Time, cid, pred, reason string) KILDA04Revision {
	return KILDA04Revision{Source: src, Instrument: inst, Field: field, EventStart: evStart, EventEnd: evEnd, ObservedAt: obs, AvailableAt: avail, ContentID: cid, Predecessor: pred, Reason: reason}
}
