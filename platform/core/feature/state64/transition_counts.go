package state64

import "sort"

// T21Phase represents one of the eight consensus phases.
// Exported names begin with the unique T21 prefix.

type T21Phase string

const (
	t21_Disagreement  T21Phase = "DISAGREEMENT"
	t21_Seed          T21Phase = "SEED"
	t21_Early         T21Phase = "EARLY"
	t21_Validation    T21Phase = "VALIDATION"
	t21_Reinforcement T21Phase = "REINFORCEMENT"
	t21_Fragile       T21Phase = "FRAGILE"
	t21_Divergence    T21Phase = "DIVERGENCE"
	t21_Unwind        T21Phase = "UNWIND"
)

// T21Record represents a 4h slot for a symbol and its phase.
// Records should be sorted by Symbol then Slot. Duplicate or regressing
// slots are ignored.

type T21Record struct {
	Symbol string
	Slot   int64
	Phase  T21Phase
}

// T21Transition represents a transition from one phase to another.

type T21Transition struct {
	From T21Phase
	To   T21Phase
}

// T21TransitionCounts holds transition counts and maximum run lengths per phase.
// Counts include self transitions.

type T21TransitionCounts struct {
	Counts  map[T21Transition]int
	MaxRuns map[T21Phase]int
}

func NewT21TransitionCounts() T21TransitionCounts {
	return T21TransitionCounts{Counts: make(map[T21Transition]int), MaxRuns: make(map[T21Phase]int)}
}

// T21CountTransitions calculates transition statistics for the provided
// records. Multiple symbols can be present; transitions are counted per symbol.
// A gap in the 4h slot sequence (non‑consecutive slot values) splits the
// stream: no cross‑gap transition is recorded. Duplicate or regressing
// slots are ignored.
// Returns a map from symbol to its transition counts.
func T21CountTransitions(records []T21Record) map[string]T21TransitionCounts {
	// Fast path: if records are already sorted by Symbol then Slot
	if isSorted(records) {
		return fastPath(records)
	}
	// Fallback: buffer and sort per symbol (original behaviour)
	bySym := make(map[string][]T21Record)
	for _, r := range records {
		bySym[r.Symbol] = append(bySym[r.Symbol], r)
	}

	results := make(map[string]T21TransitionCounts)
	for sym, list := range bySym {
		// Ensure sorted by Slot.
		sort.Slice(list, func(i, j int) bool { return list[i].Slot < list[j].Slot })
		// Initialize result entry.
		results[sym] = NewT21TransitionCounts()

		var prev T21Record
		var prevSet bool
		currentRun := 0
		for _, r := range list {
			if prevSet && r.Slot <= prev.Slot {
				// Skip duplicate or regressing slot.
				continue
			}
			// If first record.
			if !prevSet {
				currentRun = 1
			} else if r.Slot == prev.Slot+1 {
				// Consecutive slot. If phase continues, increase run.
				if r.Phase == prev.Phase {
					currentRun++
				} else {
					// Phase changed; reset run for new phase.
					currentRun = 1
				}
				// Record transition (including self).
				trans := T21Transition{From: prev.Phase, To: r.Phase}
				results[sym].Counts[trans]++
			} else {
				// Gap: reset run counter.
				currentRun = 1
			}

			// Update max run for current phase.
			if max, ok := results[sym].MaxRuns[r.Phase]; !ok || currentRun > max {
				results[sym].MaxRuns[r.Phase] = currentRun
			}

			prev = r
			prevSet = true
		}
	}

	return results
}

// isSorted checks whether records are sorted by Symbol ascending, then Slot ascending
func isSorted(records []T21Record) bool {
	if len(records) <= 1 {
		return true
	}
	prev := records[0]
	for i := 1; i < len(records); i++ {
		r := records[i]
		if r.Symbol < prev.Symbol {
			return false
		}
		if r.Symbol == prev.Symbol {
			if r.Slot <= prev.Slot {
				return false
			}
		}
		prev = r
	}
	return true
}

// fastPath processes records assuming they are sorted and slot values per symbol are strictly increasing.
// It streams the data, maintaining the previous record and run length per symbol.
func fastPath(records []T21Record) map[string]T21TransitionCounts {
	results := make(map[string]T21TransitionCounts)
	last := make(map[string]T21Record) // last record per symbol
	run := make(map[string]int)        // current run length per symbol

	for _, r := range records {
		sym := r.Symbol
		if _, exists := results[sym]; !exists {
			results[sym] = NewT21TransitionCounts()
		}
		prev, ok := last[sym]
		if !ok {
			// First record for symbol
			run[sym] = 1
			// Update max run for the phase
			if max, ok1 := results[sym].MaxRuns[r.Phase]; !ok1 || run[sym] > max {
				results[sym].MaxRuns[r.Phase] = run[sym]
			}
			last[sym] = r
			continue
		}

		// Ignore duplicate or regressing slot
		if r.Slot <= prev.Slot {
			continue
		}

		if r.Slot == prev.Slot+1 {
			// Consecutive slot.
			if r.Phase == prev.Phase {
				run[sym]++
			} else {
				run[sym] = 1
			}
			// Record transition (including self).
			t := T21Transition{From: prev.Phase, To: r.Phase}
			results[sym].Counts[t]++
		} else {
			// Gap
			run[sym] = 1
		}

		// Update max run for current phase
		if max, ok1 := results[sym].MaxRuns[r.Phase]; !ok1 || run[sym] > max {
			results[sym].MaxRuns[r.Phase] = run[sym]
		}

		last[sym] = r
	}

	return results
}
