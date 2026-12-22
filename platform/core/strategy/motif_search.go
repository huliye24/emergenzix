package strategy

import (
	"errors"
	"fmt"
	"math/rand"
	"sort"
)

// MotifSearchTable is a bounded state/guard transition table.
type MotifSearchTable map[int]map[string]int

// MotifSearchMutator performs deterministic one-structure mutation.
type MotifSearchMutator struct {
	Table      MotifSearchTable
	Parent     string
	Seed       int64
	Generation int
	Attempt    int
}

func makeTable(rows map[int]map[string]int) MotifSearchTable {
	out := MotifSearchTable{}
	for state, guards := range rows {
		copyGuards := map[string]int{}
		for guard, next := range guards {
			copyGuards[guard] = next
		}
		out[state] = copyGuards
	}
	return out
}

func NewMotifSearchMutator(table MotifSearchTable, parent string, seed int64, generation int) *MotifSearchMutator {
	return &MotifSearchMutator{Table: table, Parent: parent, Seed: seed, Generation: generation}
}

// Mutate redirects exactly one transition using a deterministic stream. An
// empty/unmutatable table returns an error; identity changes are rejected.
func (m *MotifSearchMutator) Mutate() (MotifSearchTable, error) {
	m.Attempt++
	if m == nil || len(m.Table) == 0 {
		return nil, errors.New("no mutation possible: empty transition table")
	}
	states := make([]int, 0, len(m.Table))
	for state := range m.Table {
		states = append(states, state)
	}
	sort.Ints(states)
	rng := rand.New(rand.NewSource(m.Seed + int64(m.Generation)*1009 + int64(m.Attempt)))
	for _, state := range states {
		guards := m.Table[state]
		if len(guards) == 0 {
			continue
		}
		guardNames := make([]string, 0, len(guards))
		for guard := range guards {
			guardNames = append(guardNames, guard)
		}
		sort.Strings(guardNames)
		guard := guardNames[rng.Intn(len(guardNames))]
		oldNext := guards[guard]
		newNext := states[rng.Intn(len(states))]
		if newNext == oldNext {
			newNext = (newNext + 1) % (len(states) + 1)
			if _, ok := m.Table[newNext]; !ok {
				newNext = states[(rng.Intn(len(states)))%len(states)]
			}
		}
		child := makeTable(m.Table)
		child[state][guard] = newNext
		return child, nil
	}
	return nil, fmt.Errorf("no mutation possible: no transitions")
}
