package arena

import (
    "errors"
    "fmt"
    "sort"
)

// Scenario represents a one-axis scenario from the allowlisted training pool.
// ID is a stable integer identifier.
// Axis identifies the axis of the scenario.
// Erosion is the paired erosion in integer bp.
// Erosion is assumed to be non-negative.
//
// The DirectorBudget selects unseen scenarios deterministically according to the
// specification in the task description.
// 
// Exported names are prefixed with DirectorBudget to avoid clashes.

type Scenario struct {
    ID      int
    Axis    string
    Erosion int
}

// DirectorBudget tracks the state of scenario selection, including already seen
// scenarios, per-axis sample counts, and budget.
//
// All exported fields are unexported; interaction is through methods.
// The type and methods are purposely simple and do not expose
// internal state to avoid accidental misuse.
//
// Public API is limited to NewDirectorBudget and Next.

type DirectorBudget struct {
    pool          []Scenario
    seen          map[int]bool
    axisCount     map[string]int
    attempts      int
    budget        int
    proposalCount int // number of accepted proposals
}

// NewDirectorBudget initializes a DirectorBudget with a copy of the given
// pool and a fixed budget for the number of attempts. The budget acts as a
// hard limit: once it reaches zero, Next will return an error.
func NewDirectorBudget(pool []Scenario, budget, attempts int) *DirectorBudget {
    // create shallow copy of pool so caller can mutate input without side‑effects
    p := make([]Scenario, len(pool))
    copy(p, pool)
    return &DirectorBudget{
        pool:          p,
        seen:          make(map[int]bool),
        axisCount:     make(map[string]int),
        attempts:      attempts,
        budget:        budget,
        proposalCount: 0,
    }
}

// Next returns the next unseen scenario according to the criteria.
// It consumes one attempt and one budget unit.
// Errors include when the budget is exhausted or there are no unseen
// scenarios left.
func (db *DirectorBudget) Next() (Scenario, error) {
    if db.budget <= 0 {
        return Scenario{}, errors.New("budget exhausted")
    }

    db.attempts++
    // Collect unseen scenarios
    var unseen []Scenario
    for _, s := range db.pool {
        if !db.seen[s.ID] {
            unseen = append(unseen, s)
        }
    }
    if len(unseen) == 0 {
        return Scenario{}, errors.New("no unseen scenarios")
    }

    var chosen Scenario
    if db.proposalCount%4 == 3 { // every fourth accepted proposal
        // exploration: choose least sampled axis, tie by smallest ID
        minCount := -1
        for _, s := range unseen {
            cnt := db.axisCount[s.Axis]
            if minCount == -1 || cnt < minCount || (cnt == minCount && s.ID < chosen.ID) {
                minCount = cnt
                chosen = s
            }
        }
    } else {
        // best erosion
        var best *Scenario
        for _, s := range unseen {
            if best == nil || s.Erosion > best.Erosion || (s.Erosion == best.Erosion && s.ID < best.ID) {
                best = &s
            }
        }
        chosen = *best
    }

    // record selection
    db.seen[chosen.ID] = true
    db.axisCount[chosen.Axis]++
    db.proposalCount++
    db.budget--

    return chosen, nil
}

// Remaining returns the number of unseen scenarios left.
func (db *DirectorBudget) Remaining() int {
    count := 0
    for _, s := range db.pool {
        if !db.seen[s.ID] {
            count++
        }
    }
    return count
}

// SortPoolByErosion sorts the pool in descending order of erosion and
// ascending order of ID for deterministic ordering.
func SortPoolByErosion(pool []Scenario) {
    sort.SliceStable(pool, func(i, j int) bool {
        if pool[i].Erosion == pool[j].Erosion {
            return pool[i].ID < pool[j].ID
        }
        return pool[i].Erosion > pool[j].Erosion
    })
}

// ToString returns a human readable representation of the scenario.
func (s Scenario) ToString() string {
    return fmt.Sprintf("id=%d axis=%s erosion=%d", s.ID, s.Axis, s.Erosion)
}

