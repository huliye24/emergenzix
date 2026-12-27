package strategy

import (
	"sort"
	"strconv"
	"strings"
)

// KILNEFactorSet represents a set of factor IDs.
// For simplicity, factor IDs are integers.

type KILNEFactorSet []int

// canonicalString returns a canonical string representation of the factor set.
// The set is sorted in ascending order and joined by commas.
func (s KILNEFactorSet) canonicalString() string {
	if len(s) == 0 {
		return ""
	}
	// Create a copy to avoid mutating the original slice.
	sorted := make([]int, len(s))
	copy(sorted, s)
	sort.Ints(sorted)
	// Build string.
	res := make([]string, len(sorted))
	for i, v := range sorted {
		res[i] = strconv.Itoa(v)
	}
	return strings.Join(res, ",")
}

// canonicalHash is a helper that can be used for map keys.
func (s KILNEFactorSet) canonicalHash() string {
	return s.canonicalString()
}

type KILNE17EvaluateResult struct {
	Score     int
	Available bool
}

// BeamPlanner implements a bounded deterministic beam search.
// It limits the number of evaluated candidates by BeamWidth and
// can stop after a given per-step Budget.
// The planner is intentionally lightweight and does not
// rely on external state.

// BeamPlanner is optionally configured with BeamWidth and Budget.
// Budget of 0 indicates unlimited evaluations.
type KILNE17BeamPlanner struct {
	BeamWidth int
	Budget    int // 0 means unlimited
}

// ChildGenerator is a function that given a parent set returns child candidate
// sets. It is the caller’s responsibility to avoid generating duplicates or
// no‑op children. The planner will deduplicate on its own.
type KILNE17ChildGenerator func(parent KILNEFactorSet) []KILNEFactorSet

// EvalFunc evaluates a candidate set. The Available flag indicates whether a
// numerical score was produced; if not available the score value is ignored.
// The planner will still keep candidates with unavailable scores, respecting
// the beam width and ordering.
type KILNE17EvalFunc func(set KILNEFactorSet) KILNE17EvaluateResult

// Expand performs one beam search step: from the provided pool, generate
// children, evaluate them, and return the top BeamWidth unique candidates.
func (b *KILNE17BeamPlanner) Expand(pool []KILNEFactorSet, gen KILNE17ChildGenerator, eval KILNE17EvalFunc) []KILNEFactorSet {
	type tmp struct {
		set  KILNEFactorSet
		eval KILNE17EvaluateResult
	}
	var candidates []tmp
	// Track unique sets.
	seen := make(map[string]bool)
	count := 0
	for _, parent := range pool {
		children := gen(parent)
		for _, child := range children {
			h := child.canonicalHash()
			if seen[h] {
				continue
			}
			seen[h] = true
			// evaluate if budget allows
			if b.Budget > 0 && count >= b.Budget {
				continue
			}
			r := eval(child)
			count++
			candidates = append(candidates, tmp{child, r})
		}
	}
	if len(candidates) == 0 {
		return []KILNEFactorSet{}
	}
	// If beam width is 1, return the first candidate without ordering.
	if b.BeamWidth == 1 {
		return []KILNEFactorSet{candidates[0].set}
	}
	// Sorting: lower score first, then lexicographic hash.
	sort.Slice(candidates, func(i, j int) bool {
		a, b1 := candidates[i], candidates[j]
		if a.eval.Score != b1.eval.Score {
			return a.eval.Score < b1.eval.Score
		}
		return a.set.canonicalHash() < b1.set.canonicalHash()
	})
	// Trim to beam width.
	if len(candidates) > b.BeamWidth {
		candidates = candidates[:b.BeamWidth]
	}
	res := make([]KILNEFactorSet, len(candidates))
	for i, c := range candidates {
		res[i] = c.set
	}
	return res
}
