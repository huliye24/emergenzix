package ktb

import (
	"sort"
	"strings"
)

// PatchSet represents a set of patch identifiers as a sorted slice.
type PatchSet []string

// minimalConflictResult holds the result of computing minimal conflict sets.
// Minimal contains all failure sets that are minimal w.r.t. inclusion.
// Missing contains all strict subsets of minimal sets that are not present among the input failures.
type minimalConflictResult struct {
	Minimal []PatchSet
	Missing []PatchSet
}

func (ps PatchSet) sorted() PatchSet {
	s := make(PatchSet, len(ps))
	copy(s, ps)
	sort.Strings(s)
	return s
}

func isSubset(a, b PatchSet) bool {
	if len(a) >= len(b) {
		return false
	}
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			i++
			j++
		} else if a[i] > b[j] {
			j++
		} else {
			return false
		}
	}
	return i == len(a)
}

func generateAllStrictSubsets(s PatchSet) []PatchSet {
	n := len(s)
	subsets := []PatchSet{}
	total := 1 << n
	for mask := 1; mask < total-1; mask++ {
		subset := PatchSet{}
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				subset = append(subset, s[i])
			}
		}
		subsets = append(subsets, subset.sorted())
	}
	return subsets
}

func containsSet(ss []PatchSet, target PatchSet) bool {
	for _, s := range ss {
		if len(s) == len(target) {
			eq := true
			for i := range s {
				if s[i] != target[i] {
					eq = false
					break
				}
			}
			if eq {
				return true
			}
		}
	}
	return false
}

func KILMinimalConflict(failures [][]string) minimalConflictResult {
	norm := []PatchSet{}
	for _, f := range failures {
		ps := PatchSet(f).sorted()
		if !containsSet(norm, ps) {
			norm = append(norm, ps)
		}
	}

	minimal := []PatchSet{}
DISJ:
	for i, a := range norm {
		for j, b := range norm {
			if i == j {
				continue
			}
			if isSubset(b, a) {
				continue DISJ
			}
		}
		minimal = append(minimal, a)
	}

	missing := []PatchSet{}
	for _, ms := range minimal {
		subs := generateAllStrictSubsets(ms)
		for _, sub := range subs {
			if !containsSet(norm, sub) && !containsSet(missing, sub) {
				missing = append(missing, sub)
			}
		}
	}
	return minimalConflictResult{Minimal: minimal, Missing: missing}
}

// Helper to compare sets ignoring order.
func eqSetSlice(a, b []PatchSet) bool {
	if len(a) != len(b) {
		return false
	}
	m := map[string]bool{}
	for _, s := range a {
		key := strings.Join(s, ",")
		m[key] = true
	}
	for _, s := range b {
		key := strings.Join(s, ",")
		if !m[key] {
			return false
		}
	}
	return true
}
