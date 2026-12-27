package strategy

import (
	"errors"
	"sort"
)

const KILCO07MaxNodes = 4096

type KILCO07Node struct {
	ID       string
	Version  string
	Hash     string
	Upstream []string
}

type KILCO07Change struct {
	ID      string
	Version string
	Hash    string
}

type KILCO07Closure struct {
	Dirty   []string
	Hold    bool
	Reasons []string
}

// KILCO07DirtyClosure computes the deterministic topological recompute set
// after exact version/hash changes. It does not mutate input slices.
func KILCO07DirtyClosure(nodes []KILCO07Node, changes []KILCO07Change) (KILCO07Closure, error) {
	out := KILCO07Closure{}
	if len(nodes) > KILCO07MaxNodes {
		return out, errors.New("too many DAG nodes")
	}
	byID := make(map[string]KILCO07Node, len(nodes))
	for _, n := range nodes {
		if n.ID == "" {
			return out, errors.New("empty node id")
		}
		if _, dup := byID[n.ID]; dup {
			return out, errors.New("duplicate node id")
		}
		byID[n.ID] = n
	}
	// deterministic topological order (Kahn, lexicographic ready set)
	indeg := make(map[string]int, len(nodes))
	down := make(map[string][]string, len(nodes))
	for _, n := range nodes {
		indeg[n.ID] += 0
		for _, up := range n.Upstream {
			if _, ok := byID[up]; !ok {
				return out, errors.New("missing upstream dependency")
			}
			indeg[n.ID]++
			down[up] = append(down[up], n.ID)
		}
	}
	ready := make([]string, 0)
	for id, d := range indeg {
		if d == 0 {
			ready = append(ready, id)
		}
	}
	sort.Strings(ready)
	order := make([]string, 0, len(nodes))
	for len(ready) > 0 {
		id := ready[0]
		ready = ready[1:]
		order = append(order, id)
		for _, child := range down[id] {
			indeg[child]--
			if indeg[child] == 0 {
				ready = append(ready, child)
				sort.Strings(ready)
			}
		}
	}
	if len(order) != len(nodes) {
		return out, errors.New("cycle detected in DAG")
	}
	changeByID := make(map[string]KILCO07Change, len(changes))
	for _, c := range changes {
		if c.ID == "" {
			return out, errors.New("empty change id")
		}
		if _, ok := byID[c.ID]; !ok {
			out.Hold = true
			out.Reasons = append(out.Reasons, "unknown_change:"+c.ID)
		}
		if c.Version == "" && c.Hash == "" {
			out.Hold = true
			out.Reasons = append(out.Reasons, "unknown_change_identity:"+c.ID)
		}
		changeByID[c.ID] = c
	}
	allDirty := false
	for _, r := range out.Reasons {
		if r[:7] == "unknown" {
			allDirty = true
		}
	}
	dirty := make(map[string]bool, len(nodes))
	if allDirty {
		for _, id := range order {
			dirty[id] = true
		}
	} else {
		for _, id := range order {
			n := byID[id]
			if c, ok := changeByID[id]; ok && (c.Version != n.Version || c.Hash != n.Hash) {
				dirty[id] = true
			}
			for _, up := range n.Upstream {
				if dirty[up] {
					dirty[id] = true
					break
				}
			}
		}
	}
	for _, id := range order {
		if dirty[id] {
			out.Dirty = append(out.Dirty, id)
		}
	}
	sort.Strings(out.Reasons)
	return out, nil
}
