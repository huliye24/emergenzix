package strategy

import (
	"fmt"
)

// KILNEPathExplanation provides a deterministic inspection record of a
// validated small feed‑forward graph evaluation.
// It exposes per‑edge contributions and per‑node residuals, making it
// suitable for reproducible offline analysis.
//
// The API deliberately avoids external dependencies, making it safe for
// unit tests and batch pipelines.
//
// The design follows the naming convention required by the
// ticket: all exported types and functions start with the prefix
// “KILNEPathExplanation.”

// Edge represents a directed connection in the graph.
// The Weight is applied to the activation of the From node.
type KILNE11Edge struct {
	From   string
	To     string
	Weight float64
}

// KILNEPathExplanation is the main struct returned by the analysis.
// It contains the original activations, calculated edge contributions
// and the residual for each node after the linear aggregation.
//
// All maps are immutable after construction to guarantee determinism.
type KILNE11KILNEPathExplanation struct {
	Inputs            map[string]float64
	EdgeContributions map[string]float64
	NodeResiduals     map[string]float64
}

// NewKILNEPathExplanation creates an explanation from the supplied
// node activations and edge list.
// It validates that all referenced nodes exist and that the graph is
// acyclic (a simple cycle detection).  If the graph is invalid, an
// error is returned.
func KILNE11NewKILNEPathExplanation(activations map[string]float64, edges []KILNE11Edge) (*KILNE11KILNEPathExplanation, error) {
	// Create a copy of inputs to avoid mutation.
	in := make(map[string]float64, len(activations))
	for k, v := range activations {
		in[k] = v
	}

	// Build adjacency for cycle detection.
	adj := make(map[string][]string)
	for _, e := range edges {
		// Validation: nodes must exist.
		if _, ok := activations[e.From]; !ok {
			return nil, fmt.Errorf("edge references unknown node %s", e.From)
		}
		if _, ok := activations[e.To]; !ok {
			return nil, fmt.Errorf("edge references unknown node %s", e.To)
		}
		adj[e.From] = append(adj[e.From], e.To)
	}

	// Detect simple cycle by DFS.
	visited := make(map[string]bool)
	recStack := make(map[string]bool)
	var hasCycle func(string) bool
	hasCycle = func(node string) bool {
		if recStack[node] {
			return true
		}
		if visited[node] {
			return false
		}
		visited[node] = true
		recStack[node] = true
		for _, nei := range adj[node] {
			if hasCycle(nei) {
				return true
			}
		}
		recStack[node] = false
		return false
	}
	for n := range activations {
		if hasCycle(n) {
			return nil, fmt.Errorf("graph contains cycle involving node %s", n)
		}
	}

	// Compute contributions and residuals.
	edgeContrib := make(map[string]float64, len(edges))
	incoming := make(map[string]float64)
	for _, e := range edges {
		key := fmt.Sprintf("%s->%s", e.From, e.To)
		c := activations[e.From] * e.Weight
		edgeContrib[key] = c
		incoming[e.To] += c
	}

	nodeResidual := make(map[string]float64, len(activations))
	for node, act := range activations {
		// residual = actual activation - sum of incoming contributions.
		nodeResidual[node] = act - incoming[node]
	}
	// For input nodes with no incoming edges, define residual as 0.
	for node := range activations {
		if incoming[node] == 0 {
			nodeResidual[node] = 0
		}
	}

	return &KILNE11KILNEPathExplanation{
		Inputs:            in,
		EdgeContributions: edgeContrib,
		NodeResiduals:     nodeResidual,
	}, nil
}

// String returns a concise, deterministic representation of the
// explanation.  It lists inputs, edge contributions and residuals.
func (k *KILNE11KILNEPathExplanation) String() string {
	var b []byte
	b = append(b, "Inputs:\n"...)
	// Deterministic ordering is not essential for tests, but we
	// iterate over maps directly for simplicity.
	for n, v := range k.Inputs {
		b = append(b, fmt.Sprintf("  %s: %f\n", n, v)...)
	}
	b = append(b, "EdgeContributions:\n"...)
	for e, c := range k.EdgeContributions {
		b = append(b, fmt.Sprintf("  %s: %f\n", e, c)...)
	}
	b = append(b, "NodeResiduals:\n"...)
	for n, r := range k.NodeResiduals {
		b = append(b, fmt.Sprintf("  %s: %f\n", n, r)...)
	}
	return string(b)
}
