package state64

import (
	"fmt"
)

// precomputed labels for 0-63 states to avoid per-loop formatting
var precomputedLabels [64]string

func init() {
	for i := 0; i < 64; i++ {
		precomputedLabels[i] = fmt.Sprintf("%06b", i)
	}
}

// StateSupportRuleTable represents the reachability of all 64 states
// indexed by the state value (0-63). true means the state is reachable.
// The table can be provided explicitly; for convenience a helper
// function AllReachable generates a table where every state is reachable.
// It is exported with a StateSupport prefix to satisfy the
// project’s naming convention.
//
// Note: this type is intentionally simple and zero‑based indexed.
//
//

// StateSupportRuleTable provides the reachability map for all 64 states.
// It satisfies the requirement of having a unique StateSupport prefix.
// It is a fixed-size array for performance and compile‑time safety.
// Using a fixed array avoids accidental resize and guarantees the
// presence of all 64 entries. Indexing uses the integer state value.
// Zero value means all states are unreachable.

type StateSupportRuleTable [64]bool

// AllReachable returns a StateSupportRuleTable where every state is
// marked reachable. This is convenient for tests that require all
// states to pass the reachability check.
func AllReachable() StateSupportRuleTable {
	var t StateSupportRuleTable
	for i := range t {
		t[i] = true
	}
	return t
}

// StateSupportClass is an exported type that describes the classification
// of a state after applying the rule table and observation counts.
// The zero value is an unknown classification.
// It is prefixed with StateSupport according to the guidelines.
type StateSupportClass string

// Possible classification values for a state.
const (
	StateSupportUnreachable         StateSupportClass = "unreachable"
	StateSupportReachableUnobserved StateSupportClass = "reach_unobs"
	StateSupportBelowMin            StateSupportClass = "below_min"
	StateSupportSupported           StateSupportClass = "supported"
)

// StateSupportResult holds the classification data for a single 6‑bit
// state value. The Label field is the zero‑padded binary string.
// The Result struct is exported with a StateSupport prefix.

// StateSupportResult is the result of classifying a state. The
// classification is represented by a StateSupportClass.
//
//   State: binary integer value 0‑63.
//   Label: 6‑digit binary string.
//   Count: number of observations.
//   Class: classification result.

type StateSupportResult struct {
	State uint8
	Label string
	Count int
	Class StateSupportClass
}

// StateSupportClassifier holds a rule table and a minimum observation
// threshold used to produce StateSupportResults. All exported names
// use the StateSupport prefix as required.

type StateSupportClassifier struct {
	rules StateSupportRuleTable
	min   int
}

// NewStateSupport creates a new classifier given a rule table and a
// observation minimum threshold. The minimum must be greater than
// zero; otherwise a zero value will classify any positive count as
// supported.
func NewStateSupport(rules StateSupportRuleTable, min int) StateSupportClassifier {
	return StateSupportClassifier{rules: rules, min: min}
}

// Classify classifies the supplied observation counts based on the
// classifier’s rule table and minimum threshold. The counts map may
// contain entries for any state value 0‑63; missing keys are treated
// as zero observations.
//
// The function returns a slice of StateSupportResult sorted by state
// value. If a contradiction is detected (e.g., an unreachable state
// has positive observations or a negative observation count) the
// function returns an error.
//
// The result slice is pre‑allocated to capacity 64 and populated with
// immutable canonical label values to avoid repeated allocations and
// string formatting.
func (c StateSupportClassifier) Classify(counts map[uint8]int) ([]StateSupportResult, error) {
	results := make([]StateSupportResult, 0, 64)
	for state := 0; state < 64; state++ {
		val := uint8(state)
		count, ok := counts[val]
		if ok && count < 0 {
			return nil, fmt.Errorf("negative count for state %06b", state)
		}
		if !ok {
			count = 0
		}

		reachable := c.rules[state]
		if !reachable && count > 0 {
			return nil, fmt.Errorf("state %06b is unreachable but has %d observations", state, count)
		}

		var class StateSupportClass
		if !reachable {
			class = StateSupportUnreachable
		} else if count == 0 {
			class = StateSupportReachableUnobserved
		} else if count < c.min {
			class = StateSupportBelowMin
		} else {
			class = StateSupportSupported
		}
		results = append(results, StateSupportResult{State: val, Label: precomputedLabels[val], Count: count, Class: class})
	}
	return results, nil
}

// PhaseCounts classifies phase counts against the supplied reachable list.
// The reachable list contains state values that are considered reachable
// for this classification. States not listed are treated as unreachable.
// The function behaves identically to Classify but uses the provided
// reachable slice rather than the classifier’s rule table.
func PhaseCounts(counts map[uint8]int, reachable []uint8, min int) ([]StateSupportResult, error) {
	reach := StateSupportRuleTable{}
	for _, s := range reachable {
		if s >= 64 {
			return nil, fmt.Errorf("state %d out of bounds", s)
		}
		reach[s] = true
	}
	c := NewStateSupport(reach, min)
	// Phase counts are a projection: observations outside the phase's reachable
	// set are classified as unreachable rather than making the whole projection fail.
	filtered := make(map[uint8]int, len(counts))
	for s, n := range counts {
		if int(s) < 64 && reach[s] {
			filtered[s] = n
		}
	}
	return c.Classify(filtered)
}
