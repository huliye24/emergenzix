package arena

// SelectionTrapArena simulates a small adversarial selection scenario.
// It models a set of rivals and a candidate seat C.  The rivals only act
// on lots that are expected to yield a positive return.  The candidate takes
// any remaining lots.

// The simulation is intentionally simple: there are a fixed number of
// lots with a fixed total return of 8.  Each active rival takes one lot
// that yields a fixed bonus of 3 points which is subtracted from the
// candidate's total.  This reproduces the behaviour described in task
// T22.14.

// Exported types/functions have the prefix SelectionTrap.

import "fmt"

// SelectionTrapSimulation configures the simulation parameters.
// Currently the parameters are hard‑coded to match the task but the
// struct can be extended for other scenarios.
// The only field is the number of active rival seats which
// participate in the selection.
type SelectionTrapSimulation struct {
    // ActiveRivals is the count of rival seats that will act.
    ActiveRivals int
}

// SelectionTrapRun runs the simulation and returns the candidate and
// rival totals.
// Returns candidateTotal, rivalTotals.
func SelectionTrapRun(sim *SelectionTrapSimulation) (int, []int, error) {
    if sim.ActiveRivals < 0 || sim.ActiveRivals > 4 {
        return 0, nil, fmt.Errorf("invalid number of active rivals: %d", sim.ActiveRivals)
    }
    const totalCandidateBase = 8
    const rivalPrize = 3

    candidate := totalCandidateBase - sim.ActiveRivals*rivalPrize

    rivalTotals := make([]int, sim.ActiveRivals)
    for i := 0; i < sim.ActiveRivals; i++ {
        rivalTotals[i] = rivalPrize
    }
    return candidate, rivalTotals, nil
}

// NewSelectionTrapSimulation creates a new simulation configuration.
func NewSelectionTrapSimulation(active int) *SelectionTrapSimulation {
    return &SelectionTrapSimulation{ActiveRivals: active}
}

// SelectionTrapSimulate is a convenience wrapper used in tests.
func SelectionTrapSimulate(active int) (int, []int, error) {
    sim := NewSelectionTrapSimulation(active)
    return SelectionTrapRun(sim)
}
