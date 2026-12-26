package ktb

import (
	"testing"
	"time"
)

func buildSnapshot(ts time.Time, tasks ...Task) *Snapshot {
	return &Snapshot{CapturedAt: ts, Complete: true, Tasks: tasks}
}

func TestEqualAggregateSwappedStatuses(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := buildSnapshot(ts1, Task{"id1", "ready"}, Task{"id2", "blocked"})
	curr := buildSnapshot(ts2, Task{"id1", "blocked"}, Task{"id2", "ready"})
	res, err := CompareSnapshots(prev, curr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Unchanged != 0 || res.Added != 0 || res.Removed != 0 {
		t.Errorf("expected no unchanged/added/removed, got unchanged=%d added=%d removed=%d", res.Unchanged, res.Added, res.Removed)
	}
	if len(res.Transitions) != 2 {
		t.Fatalf("expected 2 transitions, got %d", len(res.Transitions))
	}
	if res.Transitions["ready->blocked"] != 1 || res.Transitions["blocked->ready"] != 1 {
		t.Errorf("unexpected transition counts: %+v", res.Transitions)
	}
}

func TestAddedRemoved(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := buildSnapshot(ts1, Task{"id1", "ready"})
	curr := buildSnapshot(ts2, Task{"id1", "ready"}, Task{"id2", "backlog"})
	res, _ := CompareSnapshots(prev, curr)
	if res.Unchanged != 1 || res.Added != 1 || res.Removed != 0 {
		t.Errorf("unexpected counts: unchanged=%d added=%d removed=%d", res.Unchanged, res.Added, res.Removed)
	}
	if len(res.Transitions) != 0 {
		t.Errorf("expected no transitions, got %v", res.Transitions)
	}
}

func TestBlockedToReady(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := buildSnapshot(ts1, Task{"id1", "blocked"})
	curr := buildSnapshot(ts2, Task{"id1", "ready"})
	res, _ := CompareSnapshots(prev, curr)
	if res.Transitions["blocked->ready"] != 1 {
		t.Errorf("expected blocked->ready transition, got %+v", res.Transitions)
	}
}

func TestReportedToDone(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := buildSnapshot(ts1, Task{"id1", "reported"})
	curr := buildSnapshot(ts2, Task{"id1", "done"})
	res, _ := CompareSnapshots(prev, curr)
	if res.Transitions["reported->done"] != 1 {
		t.Errorf("expected reported->done transition, got %+v", res.Transitions)
	}
}

func TestNeedsFixTransitions(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := buildSnapshot(ts1, Task{"id1", "needs_fix"}, Task{"id2", "needs_fix"})
	curr := buildSnapshot(ts2, Task{"id1", "running"}, Task{"id2", "reported"})
	res, _ := CompareSnapshots(prev, curr)
	if res.Transitions["needs_fix->running"] != 1 || res.Transitions["needs_fix->reported"] != 1 {
		t.Errorf("unexpected transitions: %+v", res.Transitions)
	}
}

func TestInvalidTimestamps(t *testing.T) {
	ts1 := time.Now().Add(time.Minute * 10)
	ts2 := time.Now()
	prev := buildSnapshot(ts1, Task{"id1", "ready"})
	curr := buildSnapshot(ts2, Task{"id1", "ready"})
	if _, err := CompareSnapshots(prev, curr); err == nil {
		t.Errorf("expected error due to invalid timestamp order")
	}
}

func TestDuplicateIDs(t *testing.T) {
	ts := time.Now()
	prev := buildSnapshot(ts, Task{"id1", "ready"}, Task{"id1", "blocked"})
	if _, err := CompareSnapshots(prev, &Snapshot{CapturedAt: ts.Add(time.Minute), Tasks: []Task{}}); err == nil {
		t.Errorf("expected error due to duplicate IDs in previous snapshot")
	}
}

func TestBlankID(t *testing.T) {
	ts := time.Now()
	prev := buildSnapshot(ts, Task{"", "ready"})
	if _, err := CompareSnapshots(prev, &Snapshot{CapturedAt: ts.Add(time.Minute), Tasks: []Task{}}); err == nil {
		t.Errorf("expected error due to blank ID")
	}
}

func TestEmptyValidSnapshot(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := buildSnapshot(ts1)
	curr := buildSnapshot(ts2)
	res, _ := CompareSnapshots(prev, curr)
	if res.Unchanged != 0 || res.Added != 0 || res.Removed != 0 || res.Unknown != 0 || len(res.Transitions) != 0 {
		t.Errorf("expected all zero counts for empty snapshots, got %+v", res)
	}
}

func TestShuffleInvariance(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := buildSnapshot(ts1, Task{"id1", "ready"}, Task{"id2", "blocked"})
	curr := buildSnapshot(ts2, Task{"id2", "blocked"}, Task{"id1", "ready"})
	res1, _ := CompareSnapshots(prev, curr)
	revPrev, revCurr := buildSnapshot(ts1, curr.Tasks...), buildSnapshot(ts2, prev.Tasks...)
	res2, err := CompareSnapshots(revPrev, revCurr)
	if err != nil {
		t.Fatal(err)
	}
	if len(res1.Transitions) != len(res2.Transitions) {
		t.Fatalf("expected same number of transitions, got %d vs %d", len(res1.Transitions), len(res2.Transitions))
	}
	for k, v := range res1.Transitions {
		if res2.Transitions[k] != v {
			t.Errorf("transition %s differ: %d vs %d", k, v, res2.Transitions[k])
		}
	}
}

func TestPF1Incomplete(t *testing.T) {
	a := buildSnapshot(time.Unix(1, 0), Task{"a", "reported"}, Task{"b", "bad"})
	b := buildSnapshot(time.Unix(2, 0), Task{"b", "ready"}, Task{"a", "done"})
	r, e := CompareSnapshots(a, b)
	if e != nil || r.Matched != 2 || r.Unknown != 1 || r.Transitions["reported->done"] != 1 {
		t.Fatal(r, e)
	}
	a.Complete = false
	for _, p := range []*Snapshot{nil, a} {
		r, e = CompareSnapshots(p, b)
		if e != nil || r.Comparable || r.Unknown != 2 || r.Added != 0 || len(r.Keys) != 0 {
			t.Fatal(r, e)
		}
	}
}
