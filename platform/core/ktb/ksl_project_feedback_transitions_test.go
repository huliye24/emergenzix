package ktb

import (
	"testing"
	"time"
)

func KSLProjectFeedbackbuildSnapshot(ts time.Time, tasks ...KSLProjectFeedbackTask) *KSLProjectFeedbackSnapshot {
	return &KSLProjectFeedbackSnapshot{CapturedAt: ts, Complete: true, Tasks: tasks}
}

func TestKSLProjectFeedbackEqualAggregateSwappedStatuses(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := KSLProjectFeedbackbuildSnapshot(ts1, KSLProjectFeedbackTask{"id1", "ready"}, KSLProjectFeedbackTask{"id2", "blocked"})
	curr := KSLProjectFeedbackbuildSnapshot(ts2, KSLProjectFeedbackTask{"id1", "blocked"}, KSLProjectFeedbackTask{"id2", "ready"})
	res, err := KSLProjectFeedbackCompareSnapshots(prev, curr)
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

func TestKSLProjectFeedbackAddedRemoved(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := KSLProjectFeedbackbuildSnapshot(ts1, KSLProjectFeedbackTask{"id1", "ready"})
	curr := KSLProjectFeedbackbuildSnapshot(ts2, KSLProjectFeedbackTask{"id1", "ready"}, KSLProjectFeedbackTask{"id2", "backlog"})
	res, _ := KSLProjectFeedbackCompareSnapshots(prev, curr)
	if res.Unchanged != 1 || res.Added != 1 || res.Removed != 0 {
		t.Errorf("unexpected counts: unchanged=%d added=%d removed=%d", res.Unchanged, res.Added, res.Removed)
	}
	if len(res.Transitions) != 0 {
		t.Errorf("expected no transitions, got %v", res.Transitions)
	}
}

func TestKSLProjectFeedbackBlockedToReady(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := KSLProjectFeedbackbuildSnapshot(ts1, KSLProjectFeedbackTask{"id1", "blocked"})
	curr := KSLProjectFeedbackbuildSnapshot(ts2, KSLProjectFeedbackTask{"id1", "ready"})
	res, _ := KSLProjectFeedbackCompareSnapshots(prev, curr)
	if res.Transitions["blocked->ready"] != 1 {
		t.Errorf("expected blocked->ready transition, got %+v", res.Transitions)
	}
}

func TestKSLProjectFeedbackReportedToDone(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := KSLProjectFeedbackbuildSnapshot(ts1, KSLProjectFeedbackTask{"id1", "reported"})
	curr := KSLProjectFeedbackbuildSnapshot(ts2, KSLProjectFeedbackTask{"id1", "done"})
	res, _ := KSLProjectFeedbackCompareSnapshots(prev, curr)
	if res.Transitions["reported->done"] != 1 {
		t.Errorf("expected reported->done transition, got %+v", res.Transitions)
	}
}

func TestKSLProjectFeedbackNeedsFixTransitions(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := KSLProjectFeedbackbuildSnapshot(ts1, KSLProjectFeedbackTask{"id1", "needs_fix"}, KSLProjectFeedbackTask{"id2", "needs_fix"})
	curr := KSLProjectFeedbackbuildSnapshot(ts2, KSLProjectFeedbackTask{"id1", "running"}, KSLProjectFeedbackTask{"id2", "reported"})
	res, _ := KSLProjectFeedbackCompareSnapshots(prev, curr)
	if res.Transitions["needs_fix->running"] != 1 || res.Transitions["needs_fix->reported"] != 1 {
		t.Errorf("unexpected transitions: %+v", res.Transitions)
	}
}

func TestKSLProjectFeedbackInvalidTimestamps(t *testing.T) {
	ts1 := time.Now().Add(time.Minute * 10)
	ts2 := time.Now()
	prev := KSLProjectFeedbackbuildSnapshot(ts1, KSLProjectFeedbackTask{"id1", "ready"})
	curr := KSLProjectFeedbackbuildSnapshot(ts2, KSLProjectFeedbackTask{"id1", "ready"})
	if _, err := KSLProjectFeedbackCompareSnapshots(prev, curr); err == nil {
		t.Errorf("expected error due to invalid timestamp order")
	}
}

func TestKSLProjectFeedbackDuplicateIDs(t *testing.T) {
	ts := time.Now()
	prev := KSLProjectFeedbackbuildSnapshot(ts, KSLProjectFeedbackTask{"id1", "ready"}, KSLProjectFeedbackTask{"id1", "blocked"})
	if _, err := KSLProjectFeedbackCompareSnapshots(prev, &KSLProjectFeedbackSnapshot{CapturedAt: ts.Add(time.Minute), Tasks: []KSLProjectFeedbackTask{}}); err == nil {
		t.Errorf("expected error due to duplicate IDs in previous snapshot")
	}
}

func TestKSLProjectFeedbackBlankID(t *testing.T) {
	ts := time.Now()
	prev := KSLProjectFeedbackbuildSnapshot(ts, KSLProjectFeedbackTask{"", "ready"})
	if _, err := KSLProjectFeedbackCompareSnapshots(prev, &KSLProjectFeedbackSnapshot{CapturedAt: ts.Add(time.Minute), Tasks: []KSLProjectFeedbackTask{}}); err == nil {
		t.Errorf("expected error due to blank ID")
	}
}

func TestKSLProjectFeedbackEmptyValidSnapshot(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := KSLProjectFeedbackbuildSnapshot(ts1)
	curr := KSLProjectFeedbackbuildSnapshot(ts2)
	res, _ := KSLProjectFeedbackCompareSnapshots(prev, curr)
	if res.Unchanged != 0 || res.Added != 0 || res.Removed != 0 || res.Unknown != 0 || len(res.Transitions) != 0 {
		t.Errorf("expected all zero counts for empty snapshots, got %+v", res)
	}
}

func TestKSLProjectFeedbackShuffleInvariance(t *testing.T) {
	ts1 := time.Now()
	ts2 := ts1.Add(time.Minute * 5)
	prev := KSLProjectFeedbackbuildSnapshot(ts1, KSLProjectFeedbackTask{"id1", "ready"}, KSLProjectFeedbackTask{"id2", "blocked"})
	curr := KSLProjectFeedbackbuildSnapshot(ts2, KSLProjectFeedbackTask{"id2", "blocked"}, KSLProjectFeedbackTask{"id1", "ready"})
	res1, _ := KSLProjectFeedbackCompareSnapshots(prev, curr)
	revPrev := KSLProjectFeedbackbuildSnapshot(ts1, KSLProjectFeedbackTask{"id2", "blocked"}, KSLProjectFeedbackTask{"id1", "ready"})
	revCurr := KSLProjectFeedbackbuildSnapshot(ts2, KSLProjectFeedbackTask{"id1", "ready"}, KSLProjectFeedbackTask{"id2", "blocked"})
	res2, _ := KSLProjectFeedbackCompareSnapshots(revPrev, revCurr)
	if len(res1.Transitions) != len(res2.Transitions) {
		t.Fatalf("expected same number of transitions, got %d vs %d", len(res1.Transitions), len(res2.Transitions))
	}
	for k, v := range res1.Transitions {
		if res2.Transitions[k] != v {
			t.Errorf("transition %s differ: %d vs %d", k, v, res2.Transitions[k])
		}
	}
}
