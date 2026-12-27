package historical

import (
	"fmt"
	"sort"
)

// KILKDRKD03NodeKind represents the type of a node in the KIL graph.
//
// Allowed kinds are KILKDRKD03Source, KILKDRKD03Rule and KILKDRKD03Artifact.
type KILKDRKD03NodeKind string

const (
	KILKDRKD03Source   KILKDRKD03NodeKind = "source"
	KILKDRKD03Rule     KILKDRKD03NodeKind = "rule"
	KILKDRKD03Artifact KILKDRKD03NodeKind = "artifact"
)

// KILKDRKD03Node represents an element in the dependency graph. A node
// may depend on zero or more other nodes.
//
// The Valid flag indicates whether the node’s semantic content
// is considered up‑to‑date. A node that has Valid==false will be
// treated as modified when ComputeAffected is called.
//
// The ID must be unique within the graph.
type KILKDRKD03Node struct {
	ID    string
	Kind  KILKDRKD03NodeKind
	Deps  []string
	Valid bool
}

// KILKDRKD03Graph describes a directed acyclic graph of KIL nodes. The graph
// is built once and then queried for affected nodes; after a graph has
// been queried it is considered immutable.
type KILKDRKD03Graph struct {
	nodes map[string]*KILKDRKD03Node
}

// NewKILKDRKD03Graph creates an empty graph.
func NewKILKDRKD03Graph() *KILKDRKD03Graph {
	return &KILKDRKD03Graph{nodes: make(map[string]*KILKDRKD03Node)}
}

// AddNode inserts a new node into the graph. An error is returned if
// a duplicate ID is supplied.
func (g *KILKDRKD03Graph) AddNode(id string, kind KILKDRKD03NodeKind, deps []string) error {
	if _, exists := g.nodes[id]; exists {
		return fmt.Errorf("node %s already exists", id)
	}
	g.nodes[id] = &KILKDRKD03Node{ID: id, Kind: kind, Deps: deps, Valid: true}
	return nil
}

// SetValid updates a node’s Valid flag. If the node cannot be found an
// error is returned.
func (g *KILKDRKD03Graph) SetValid(id string, valid bool) error {
	n, ok := g.nodes[id]
	if !ok {
		return fmt.Errorf("node %s not found", id)
	}
	n.Valid = valid
	return nil
}

// ComputeAffected returns the deterministic set of node IDs that are
// considered affected by the supplied changes. The result includes the
// source nodes, all nodes that transitively depend on them and nodes
// that are marked with Valid==false. The output is sorted
// lexicographically. Cycles cause an error.
func (g *KILKDRKD03Graph) ComputeAffected(changed []string) ([]string, error) {
	// Build reverse adjacency (node -> list of nodes that depend on it).
	rev := make(map[string][]string)
	for id, node := range g.nodes {
		for _, d := range node.Deps {
			rev[d] = append(rev[d], id)
		}
		// ensure entry exists for nodes with no dependents
		if _, ok := rev[id]; !ok {
			rev[id] = nil
		}
	}

	visited := make(map[string]struct{})
	stack := []string{}

	// start with explicitly changed nodes
	for _, id := range changed {
		if _, ok := g.nodes[id]; ok {
			if _, seen := visited[id]; !seen {
				visited[id] = struct{}{}
				stack = append(stack, id)
			}
		}
	}

	// include nodes with Valid == false
	for _, n := range g.nodes {
		if !n.Valid {
			if _, seen := visited[n.ID]; !seen {
				visited[n.ID] = struct{}{}
				stack = append(stack, n.ID)
			}
		}
	}

	// traverse reverse dependencies
	for len(stack) > 0 {
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, dep := range rev[v] {
			if _, seen := visited[dep]; !seen {
				visited[dep] = struct{}{}
				stack = append(stack, dep)
			}
		}
	}

	if err := g.detectCycle(); err != nil {
		return nil, err
	}

	result := make([]string, 0, len(visited))
	for id := range visited {
		result = append(result, id)
	}
	sort.Strings(result)
	return result, nil
}

// detectCycle performs a trivial topological sort (Kahn’s
// algorithm). If the algorithm has processed fewer nodes than
// exist, a cycle is present.
func (g *KILKDRKD03Graph) detectCycle() error {
	indeg := make(map[string]int)
	for id := range g.nodes {
		indeg[id] = 0
	}
	for _, n := range g.nodes {
		for _, d := range n.Deps {
			indeg[d]++
		}
	}

	queue := make([]string, 0)
	for id, c := range indeg {
		if c == 0 {
			queue = append(queue, id)
		}
	}

	processed := 0
	for len(queue) > 0 {
		v := queue[0]
		queue = queue[1:]
		processed++
		for _, d := range g.nodes[v].Deps {
			indeg[d]--
			if indeg[d] == 0 {
				queue = append(queue, d)
			}
		}
	}
	if processed != len(g.nodes) {
		return fmt.Errorf("dependency cycle detected")
	}
	return nil
}
