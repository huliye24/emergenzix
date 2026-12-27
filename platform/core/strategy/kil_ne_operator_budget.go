package strategy

import (
	"errors"
	"sort"
)

// OperatorResult represents a preregistered development-set mutation
// outcome receipt. For the purpose of budgeting we only need to know
// the kind of outcome it represents.
// The Kind field must be one of the allowlisted values defined in
// allowedKinds. Undefined or empty kinds are treated as invalid and
// ignored for budget allocation.
//
// The type is intentionally minimal so tests can construct test
// data without pulling in any heavier dependencies.
//
// Example valid kinds: "valid", "invalid", "no-op", "eligible",
// "improved", "failed".
//
// Accepted values are stored in the exported map AllowedKinds.
// They are in alphabetical order for deterministic iteration.
//
// The contract of the budgeting function is to count the valid
// occurrences of each allowed kind and allocate a bounded budget to
// each, ensuring a minimum floor, respecting per-kind caps, and
// respecting a global total cap.
//
// The deterministic rounding behaviour is: If the proportional
// allocation would result in a fractional integer, we round down.
// When scaling to meet a global total cap, reductions are applied
// starting with the kind that has the largest remaining allocation.
// Ties are broken by the kind name in lexicographic order.

type KILNE13OperatorResult struct {
	Kind string
}

// AllowedKinds enumerates the operation kind strings that are
// recognised for budgeting. The map keys are the kind strings; the
// values are simply empty structs to preserve memory.
var KILNE13AllowedKinds = map[string]struct{}{
	"eligible": {},
	"failed":   {},
	"improved": {},
	"invalid":  {},
	"no-op":    {},
	"valid":    {},
}

// countKinds tallies the number of OperatorResults per allowed kind.
func KILNE13countKinds(results []KILNE13OperatorResult) map[string]int {
	counts := make(map[string]int)
	for _, r := range results {
		k := r.Kind
		if _, ok := KILNE13AllowedKinds[k]; ok {
			counts[k]++
		}
	}
	return counts
}

// AllocateOperatorBudget processes a slice of OperatorResult and
// returns a mapping from kind to an integer budget. The function will
// allocate at least `floor` resources per kind that appears, cap the
// allocation at `capPerKind`, and finally ensure the sum of all
// allocations does not exceed `totalCap`. The allocation is
// deterministic: when a major round‑off is required the kind with
// the largest remaining allocation is reduced first; ties are
// resolved lexicographically.
//
// If an OperatorResult contains an unknown Kind the function
// returns an error.
func KILNE13AllocateOperatorBudget(results []KILNE13OperatorResult, floor, capPerKind, totalCap int) (map[string]int, error) {
	if floor < 0 || capPerKind < 0 || totalCap < 0 {
		return nil, errors.New("budget parameters must be non‑negative")
	}

	// First we validate kinds and count.
	counts := make(map[string]int)
	for _, r := range results {
		k := r.Kind
		if _, ok := KILNE13AllowedKinds[k]; !ok {
			return nil, errors.New("unknown operator kind: " + k)
		}
		counts[k]++
	}

	// Allocate per kind respecting floor and cap.
	alloc := make(map[string]int, len(counts))
	for kind, n := range counts {
		val := n
		if val < floor {
			val = floor
		}
		if val > capPerKind {
			val = capPerKind
		}
		alloc[kind] = val
	}

	// Enforce global total cap.
	// Compute current sum.
	sum := 0
	for _, v := range alloc {
		sum += v
	}

	if sum <= totalCap {
		return alloc, nil
	}

	// Need to reduce sum to totalCap.
	// Prepare a sorted slice of kinds by descending allocation, then
	// ascending kind name for ties.
	types := make([]string, 0, len(alloc))
	for k := range alloc {
		types = append(types, k)
	}
	sort.Slice(types, func(i, j int) bool {
		if alloc[types[i]] != alloc[types[j]] {
			return alloc[types[i]] > alloc[types[j]]
		}
		return types[i] < types[j]
	})

	// Reduce the largest allocations until sum <= totalCap.
	for sum > totalCap {
		for _, k := range types {
			if alloc[k] > 0 {
				alloc[k]--
				sum--
				if sum == totalCap {
					break
				}
			}
		}
	}

	return alloc, nil
}
