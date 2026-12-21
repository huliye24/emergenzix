package arena

import (
    "errors"
    "math/rand"
    "sort"
)

// Agent represents a synthetic opponent in the evolving pool.
// ID must be unique. Generation indicates the age of the agent, and Parent points to the
// agent from which this one was spawned. Only ImitationLag and Memory are mutable
// through evolution; they must stay within [1,8].
type Agent struct {
    ID              int64
    Generation      int
    Parent          *Agent
    ImitationLag    int
    Memory          int
    NetBP           float64
    DrawdownPenalty float64
}

// Score computes the ranking key: training-only net BP minus non‑negative drawdown penalty.
func (a *Agent) Score() float64 {
    return a.NetBP - a.DrawdownPenalty
}

// EvolvePool performs a single generation step. Existing agents must all have the same Generation; otherwise ErrMixedGeneration is returned.
// The population size must be even. The top half (by Score, ties broken by stable ID) are kept, and the bottom half are replaced by children of the kept agents.
// Children inherit their parent's parameters except for one of ImitationLag or Memory which is mutated by exactly ±1 (bounded to [1,8]).
// The mutation step uses the supplied rand.Rand instance to allow deterministic testing.
func EvolvePool(pop []*Agent, seed int64) ([]*Agent, error) {
    n := len(pop)
    if n%2 != 0 {
        return nil, ErrUnevenPopulation
    }
    if n == 0 {
        return nil, nil
    }
    // Ensure same generation
    gen := pop[0].Generation
    for _, a := range pop {
        if a.Generation != gen {
            return nil, ErrMixedGeneration
        }
    }
    // sort by score descending, ties by ID ascending
    sort.SliceStable(pop, func(i, j int) bool {
        if pop[i].Score() == pop[j].Score() {
            return pop[i].ID < pop[j].ID
        }
        return pop[i].Score() > pop[j].Score()
    })
    half := n / 2
    parents := pop[:half]
    rng := rand.New(rand.NewSource(seed))
    children := make([]*Agent, 0, half)
    for _, p := range parents {
        child := &Agent{
            ID:              nextID(),
            Generation:      p.Generation + 1,
            Parent:          p,
            ImitationLag:    p.ImitationLag,
            Memory:          p.Memory,
            NetBP:           p.NetBP,          // placeholder, unchanged
            DrawdownPenalty: p.DrawdownPenalty, // placeholder
        }
        // mutate one of ImitationLag or Memory by ±1
        if rng.Intn(2) == 0 {
            delta := 1
            if rng.Intn(2) == 0 {
                delta = -1
            }
            child.ImitationLag = clamp(p.ImitationLag+delta, 1, 8)
        } else {
            delta := 1
            if rng.Intn(2) == 0 {
                delta = -1
            }
            child.Memory = clamp(p.Memory+delta, 1, 8)
        }
        children = append(children, child)
    }
    newPop := append(parents, children...)
    return newPop, nil
}

// Helper functions
var idCounter int64 = 1000000

func nextID() int64 {
    idCounter++
    return idCounter
}

func clamp(v, lo, hi int) int {
    if v < lo {
        return lo
    }
    if v > hi {
        return hi
    }
    return v
}

// Errors
var (
    ErrMixedGeneration  = errors.New("agents have mixed generations")
    ErrUnevenPopulation = errors.New("population size must be even")
)
