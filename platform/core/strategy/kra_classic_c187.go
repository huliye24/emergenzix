package strategy

import "sort"

// KRAClassicC187 implements a simple multi‑condition resonance ablation heuristic.
// Conditions are represented as opaque strings. The algorithm removes any condition that is
// a strict prefix of another condition in the set (i.e., it is considered redundant).
// It also deduplicates the input.

// KRAClassicC187 holds a deterministic snapshot of conditions.
// The snapshot is immutable once created.

type KRAClassicC187 struct {
	conditions []string
}

// NewKRAClassicC187 constructs a new instance from a slice of raw strings.
// The slice is copied, sorted, and any duplicates are removed.
func NewKRAClassicC187(raw []string) *KRAClassicC187 {
	seen := make(map[string]struct{}, len(raw))
	unique := make([]string, 0, len(raw))
	for _, s := range raw {
		if _, ok := seen[s]; !ok {
			seen[s] = struct{}{}
			unique = append(unique, s)
		}
	}
	sort.Strings(unique)
	return &KRAClassicC187{conditions: unique}
}

// Conditions returns a copy of the stored conditions.
func (c *KRAClassicC187) Conditions() []string {
	out := make([]string, len(c.conditions))
	copy(out, c.conditions)
	return out
}

// Ablate removes redundant conditions: if a condition is a strict prefix of another
// condition, the shorter one is considered redundant and omitted from the result.
// The function returns a new slice containing only non‑redundant conditions.
func (c *KRAClassicC187) Ablate() []string {
	if len(c.conditions) == 0 {
		return []string{}
	}
	res := []string{}
	for i, base := range c.conditions {
		redundant := false
		for j, other := range c.conditions {
			if i == j {
				continue
			}
			if len(other) >= len(base) && other[:len(base)] == base {
				redundant = true
				break
			}
		}
		if !redundant {
			res = append(res, base)
		}
	}
	return res
}

// Ablade is an alias for Ablate. It is provided to satisfy legacy test expectations.
func (c *KRAClassicC187) Ablade() []string {
	return c.Ablate()
}

