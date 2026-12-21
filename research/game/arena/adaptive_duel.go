package arena

// AdaptiveDuel implements a very small learning agent that predicts the next
// sign based on the majority of past observations for a given cue. It only
// takes an action after it has seen at least two prior labels for the cue.
// The agent starts with a fixed number of lots that are consumed each time it
// takes an action.
// The implementation is intentionally minimal and deterministic to keep the
// logic testable and suitable for a toy experiment.

// AdaptiveDuel keeps track of how often each "next" label has been seen
// for every cue and controls the amount of lots left.
//
// The exported type is the minimal interface required by the table‑test:
//  * NewAdaptiveDuel() - creates a fresh instance.
//  * Record(cue, next)   - feeds observation.
//  * NextAction(cue) -> (pred int, act bool, residual int) – returns the
//    majority prediction for the cue, whether an action was taken and how
//    many lots remain.
// Initialize with two lots available.

type AdaptiveDuel struct {
    // cueCounts maps a cue to a map of observed next labels and their counts.
    cueCounts map[int]map[int]int
    // lots remaining for the agent. Each successful action consumes one lot.
    lots int
    // maximum lots that can be consumed.
    maxLots int
}

// NewAdaptiveDuel returns a fresh adaptive duel with a default of two lots.
func NewAdaptiveDuel() *AdaptiveDuel {
    return &AdaptiveDuel{cueCounts: make(map[int]map[int]int), lots: 2, maxLots: 2}
}

// Record updates the internal history for a cue with the observed next sign.
func (a *AdaptiveDuel) Record(cue, next int) {
    if _, ok := a.cueCounts[cue]; !ok {
        a.cueCounts[cue] = make(map[int]int)
    }
    a.cueCounts[cue][next]++
}

// nextMajority returns the majority next label for a cue if at least two
// observations exist; otherwise zero.
func (a *AdaptiveDuel) nextMajority(cue int) (int, bool) {
    counts, ok := a.cueCounts[cue]
    if !ok {
        return 0, false
    }
    total := 0
    major := 0
    max := 0
    for n, c := range counts {
        total += c
        if c > max {
            max = c
            major = n
        }
    }
    if total < 2 { // need at least two prior labels before acting
        return 0, false
    }
    // If a tie, return zero (no prediction)
    if max > total-max {
        return major, true
    }
    return 0, false
}

// NextAction returns the current prediction for the cue. An action is taken
// only if a majority has been seen and the agent still has lots remaining.
// The residual lots are returned for observation.
func (a *AdaptiveDuel) NextAction(cue int) (prediction int, acted bool, residual int) {
    pred, ok := a.nextMajority(cue)
    if !ok || a.lots <= 0 {
        // No action available
        return 0, false, a.lots
    }
    // Consume one lot and act.
    a.lots--
    return pred, true, a.lots
}

// ResidualLots returns the current number of lots left.
func (a *AdaptiveDuel) ResidualLots() int { return a.lots }

