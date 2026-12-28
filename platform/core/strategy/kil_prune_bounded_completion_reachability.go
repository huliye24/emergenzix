package strategy

import (
	"errors"
	"sort"
	"strings"
)

const (
	KILPRN02MaxStates         = 4096
	KILPRN02MaxEdges          = 65536
	KILPRN02MaxBudget         = 4096
	KILPRN02MaxIDBytes        = 128
	KILPRN02StatusReachable   = "REACHABLE"
	KILPRN02StatusUnreachable = "UNREACHABLE_WITHIN_BUDGET"
	KILPRN02StatusUnknown     = "UNKNOWN"
	KILPRN02StatusInvalid     = "INVALID"
)

// KILPRN02State describes frozen register-state abstraction metadata.
// TerminalKnown distinguishes an admissible terminal verdict from missing
// evidence; SuccessorsKnown distinguishes an empty edge set from an unknown one.
type KILPRN02State struct {
	ID                                                 string
	TerminalKnown, TerminalCompatible, SuccessorsKnown bool
	Successors                                         []string
}

// KILPRN02Graph is caller-supplied, synthetic metadata. Complete is the
// caller's certification for this exact abstraction/context/rule version;
// a listed graph with missing nodes or verdicts is still treated as unknown.
// This contract cannot prove that a real grammar has been faithfully abstracted.
type KILPRN02Graph struct {
	SnapshotID, ContextID, RuleVersion string
	Complete                           bool
	States                             []KILPRN02State
}

type KILPRN02Result struct {
	SnapshotID, ContextID, RuleVersion string
	Status, Reason                     string
	Budget, MinOperations, Inspected   int
	Reachable, CanPrune                bool
	Witness                            []string
}

func kilprn02ID(s string) bool {
	return len(s) > 0 && len(s) <= KILPRN02MaxIDBytes && strings.TrimSpace(s) == s
}

func kilprn02Invalid(reason string) (KILPRN02Result, error) {
	return KILPRN02Result{Status: KILPRN02StatusInvalid, Reason: reason, MinOperations: -1}, errors.New(reason)
}

// KILPRN02ComputeBoundedReachability performs finite breadth-first search
// over a certified complete graph. MinOperations is minimum operations
// within Budget; -1 means no verified completion within budget (not global
// impossibility for a larger budget). Only complete valid evidence can set
// CanPrune. Stable lexicographically selected shortest witness and inspected
// count are deterministic independent of input order. No factor evaluation,
// economic/market inference, execution, or authorization.
func KILPRN02ComputeBoundedReachability(g KILPRN02Graph, initial string, budget int) (KILPRN02Result, error) {
	if !kilprn02ID(g.SnapshotID) || !kilprn02ID(g.ContextID) || !kilprn02ID(g.RuleVersion) || !kilprn02ID(initial) {
		return kilprn02Invalid("invalid snapshot/context/rule/initial identity")
	}
	if budget < 0 || budget > KILPRN02MaxBudget || len(g.States) > KILPRN02MaxStates {
		return kilprn02Invalid("state or budget bound exceeded")
	}
	// Preflight all dimensions before allocating a copied graph. Use subtraction
	// to avoid overflowing a total edge count; per-ID length also bounded.
	total := 0
	for _, s := range g.States {
		if !kilprn02ID(s.ID) || (!s.TerminalKnown && s.TerminalCompatible) || (!s.SuccessorsKnown && len(s.Successors) > 0) {
			return kilprn02Invalid("malformed state evidence")
		}
		if len(s.Successors) > KILPRN02MaxEdges-total {
			return kilprn02Invalid("edge bound exceeded")
		}
		total += len(s.Successors)
		for _, id := range s.Successors {
			if !kilprn02ID(id) {
				return kilprn02Invalid("malformed successor identity")
			}
		}
	}
	r := KILPRN02Result{SnapshotID: g.SnapshotID, ContextID: g.ContextID, RuleVersion: g.RuleVersion, Status: KILPRN02StatusUnknown, Reason: "GRAPH_NOT_CERTIFIED", Budget: budget, MinOperations: -1}
	index := make(map[string]KILPRN02State, len(g.States))
	incomplete := false
	for _, s := range g.States {
		if _, exists := index[s.ID]; exists {
			return kilprn02Invalid("duplicate state identity")
		}
		if !s.TerminalKnown || !s.SuccessorsKnown {
			incomplete = true
		}
		s.Successors = append([]string(nil), s.Successors...)
		sort.Strings(s.Successors)
		for i := 1; i < len(s.Successors); i++ {
			if s.Successors[i] == s.Successors[i-1] {
				return kilprn02Invalid("duplicate successor identity")
			}
		}
		index[s.ID] = s
	}
	if _, exists := index[initial]; !exists {
		incomplete = true
	}
	for _, s := range index {
		for _, to := range s.Successors {
			if _, exists := index[to]; !exists {
				incomplete = true
			}
		}
	}
	if !g.Complete {
		return r, nil
	}
	if incomplete {
		r.Reason = "INCOMPLETE_GRAPH"
		return r, nil
	}
	// A finite complete graph has at most MaxStates distinct visited nodes and
	// MaxEdges total outgoing edges. A seen node is enqueued only once; first
	// visit is minimum distance in a BFS. Depth increment occurs only < budget.
	type kilprn02Node struct {
		id    string
		depth int
	}
	queue := make([]kilprn02Node, 0, len(index))
	queue = append(queue, kilprn02Node{initial, 0})
	seen := map[string]bool{initial: true}
	parent := make(map[string]string, len(index))
	for head := 0; head < len(queue); head++ {
		node := queue[head]
		r.Inspected++
		st := index[node.id]
		if st.TerminalCompatible {
			path := make([]string, node.depth+1)
			id := node.id
			for i := node.depth; i >= 0; i-- {
				path[i] = id
				if i > 0 {
					id = parent[id]
				}
			}
			r.Status, r.Reason = KILPRN02StatusReachable, "TERMINAL_WITHIN_BUDGET"
			r.Reachable, r.MinOperations, r.Witness = true, node.depth, path
			return r, nil
		}
		if node.depth == budget {
			continue
		}
		for _, to := range st.Successors {
			if seen[to] {
				continue
			}
			seen[to] = true
			parent[to] = node.id
			queue = append(queue, kilprn02Node{to, node.depth + 1})
		}
	}
	r.Status, r.Reason = KILPRN02StatusUnreachable, "NO_TERMINAL_WITHIN_BUDGET"
	r.CanPrune = true
	return r, nil
}
