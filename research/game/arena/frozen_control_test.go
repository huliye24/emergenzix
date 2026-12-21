package arena

import "testing"

func TestFrozenControlImmutable(t *testing.T) {
    w := map[string]float64{"a": 1.0}
    fc := fcNewFrozen(w)
    if got := fc.fcWeight("a"); got != 1.0 {
        t.Fatalf("initial weight mismatch: %f", got)
    }
    if err := fc.fcUpdate("a", 2.0); err == nil {
        t.Fatalf("expected error on frozen update")
    }
    if got := fc.fcWeight("a"); got != 1.0 { // unchanged
        t.Fatalf("weight changed on frozen update: %f", got)
    }
}

func TestLearningControlUpdates(t *testing.T) {
    w := map[string]float64{"a": 1.0}
    l := fcNewLearning(w)
    l.fcUpdate("a", 2.0)
    if got := l.weights["a"]; got != 3.0 {
        t.Fatalf("expected weight 3.0, got %f", got)
    }
    if l.fcUpdateCount() != 1 {
        t.Fatalf("update count expected 1, got %d", l.fcUpdateCount())
    }
}

func TestSnapshotIsolation(t *testing.T) {
    w := map[string]float64{"a": 1.0}
    l := fcNewLearning(w)
    snap := l.fcSnapshot()
    // mutate original
    l.fcUpdate("a", 1.0)
    if l.weights["a"] != 2.0 {
        t.Fatalf("expected original to be 2.0 after update, got %f", l.weights["a"])
    }
    // restore from snapshot to new control
    r := fcRestore(snap, l)
    if r.weights["a"] != 1.0 { // should be untouched
        t.Fatalf("restored control weight expected 1.0, got %f", r.weights["a"])
    }
    if r.fcUpdateCount() != snap.ObsCount {
        t.Fatalf("restored update count mismatch: %d vs %d", r.fcUpdateCount(), snap.ObsCount)
    }
}

func TestShamControl(t *testing.T) {
    s := fcNewSham()
    s.fcUpdate("a", 5.0)
    s.fcUpdate("b", 3.0)
    if s.fcUpdateCount() != 2 {
        t.Fatalf("sham update count expected 2, got %d", s.fcUpdateCount())
    }
}

func TestReplayDeterministic(t *testing.T) {
    base := fcNewLearning(map[string]float64{"x": 0.0})
    // create two copies from snapshot
    s1 := fcRestoreState(base.fcSnapshot(), base)
    s2 := fcRestoreState(base.fcSnapshot(), base)
    seq := []struct {
        key   string
        delta float64
    }{
        {"x", 1.0},
        {"x", 2.0},
        {"x", -0.5},
    }
    for _, sp := range seq {
        s1.fcUpdate(sp.key, sp.delta)
        s2.fcUpdate(sp.key, sp.delta)
    }
    if !fcEqual(s1, s2) {
        t.Fatalf("deterministic replay failed: states not equal")
    }
}
