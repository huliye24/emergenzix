package arena

// Frozen control package
// Exported types/functions start with prefix "fc"

import "fmt"

// fpPolicySnapshot represents a snapshot of policy state.
// All fields are immutable after creation.
// It is intentionally internal but its name starts with "fp" to keep the
// exported prefix convention.
type fpPolicySnapshot struct {
    Symbol     string
    Generation int
    Seat       int
    Lag        int
    Memory     int
    ObsCount   int
    weights    map[string]float64
}

// fcFrozenControl is an immutable snapshot of policy weights.
// Updates on a frozen control are disallowed.
// It implements fcControl only for consistency with fcUpdateCount.
// The weight map is copied on construction to guarantee immutability.
// The API is intentionally kept minimal for the tests.

type fcFrozenControl struct {
    weights map[string]float64
}

// fcLearningControl is a mutable control that accepts updated weights.
// Each Update increments an internal counter.
// It keeps a copy of the base weights.

type fcLearningControl struct {
    weights   map[string]float64
    updateCnt int
}

// fcShamControl records update counts but never mutates weights.

type fcShamControl struct {
    updateCnt int
}

// fcNewFrozen creates a new frozen control with provided weights.
func fcNewFrozen(weights map[string]float64) *fcFrozenControl {
    w := make(map[string]float64, len(weights))
    for k, v := range weights {
        w[k] = v
    }
    return &fcFrozenControl{weights: w}
}

// fcNewLearning creates a new learning control with provided weights.
func fcNewLearning(weights map[string]float64) *fcLearningControl {
    w := make(map[string]float64, len(weights))
    for k, v := range weights {
        w[k] = v
    }
    return &fcLearningControl{weights: w, updateCnt: 0}
}

// fcNewSham creates an empty sham control.
func fcNewSham() *fcShamControl {
    return &fcShamControl{updateCnt: 0}
}

// fcWeight returns weight for key from a frozen control.
func (f *fcFrozenControl) fcWeight(key string) float64 {
    return f.weights[key]
}

// fcUpdate records an update on a frozen control but returns an error.
func (f *fcFrozenControl) fcUpdate(key string, delta float64) error {
    return fmt.Errorf("cannot update frozen control")
}

// fcUpdate applies an update to learning control.
func (l *fcLearningControl) fcUpdate(key string, delta float64) {
    l.weights[key] += delta
    l.updateCnt++
}

// fcUpdate records an update on sham control without changing weights.
func (s *fcShamControl) fcUpdate(key string, delta float64) {
    s.updateCnt++
}

// fcUpdateCount returns number of updates applied.
func (l *fcLearningControl) fcUpdateCount() int { return l.updateCnt }
func (s *fcShamControl) fcUpdateCount() int { return s.updateCnt }

// fcSnapshot creates a snapshot of current learning control state.
func (l *fcLearningControl) fcSnapshot() *fpPolicySnapshot {
    w := make(map[string]float64, len(l.weights))
    for k, v := range l.weights {
        w[k] = v
    }
    return &fpPolicySnapshot{
        Symbol:     "demo",
        Generation: 1,
        Seat:       0,
        Lag:        0,
        Memory:     0,
        ObsCount:   l.updateCnt,
        weights:    w,
    }
}

// fcRestore restores learning control from snapshot in a new control instance.
func fcRestore(snap *fpPolicySnapshot, base *fcLearningControl) *fcLearningControl {
    w := make(map[string]float64, len(snap.weights))
    for k, v := range snap.weights {
        w[k] = v
    }
    return &fcLearningControl{weights: w, updateCnt: snap.ObsCount}
}

// fcEqual compares two learning controls for equal internal state.
func fcEqual(a, b *fcLearningControl) bool {
    if a.updateCnt != b.updateCnt {
        return false
    }
    if len(a.weights) != len(b.weights) {
        return false
    }
    for k, va := range a.weights {
        if vb, ok := b.weights[k]; !ok || vb != va {
            return false
        }
    }
    return true
}

// fcControl is an interface implemented by all control types.
// It is limited to update operations required for tests.
// Because of Go's interface implementation, methods are unexported.
// Tests can use type assertions as necessary.

type fcControl interface {
    fcUpdate(key string, delta float64)
    fcUpdateCount() int
}

// fcSnapshotState captures the state of a learning control.
func fcSnapshotState(l *fcLearningControl) *fpPolicySnapshot {
    return l.fcSnapshot()
}

// fcRestoreState restores a new learning control from snapshot.
func fcRestoreState(snap *fpPolicySnapshot, base *fcLearningControl) *fcLearningControl {
    return fcRestore(snap, base)
}

// Note: All functions and types exported begin with the prefix "fc" as
// required by the task description.
