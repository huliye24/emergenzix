package strategy

// KilMT10 represents a reference bounded MCTS simulator used purely for
// testing. It intentionally avoids side‑effects, network calls, or
// external dependencies.
//
// The key types and names carry a `KilMT10` prefix in compliance with
// the task specification.

import (
	"errors"
	"sort"
)

// KILMT10NodeStat holds per‑node statistics required by the simulation.
// These are intentionally simple and deterministic.
// The fields are exported so tests can introspect them.
type KILMT10NodeStat struct {
	ID       int
	Visits   int
	Value    float64
	Children []int
}

// KILMT10SimulationConfig captures config values for the simulation.
// EvalFunc should return an error for non‑terminal nodes.
// Cpuct is currently unused but retained for API compatibility.
// Budget is the maximum number of node selections to perform.
// RootID is the starting node identifier.
// Tree defines the child relationships for nodes.

type KILMT10SimulationConfig struct {
	CPUCT    float64
	Budget   int
	RootID   int
	EvalFunc func(id int) (float64, error)
	Tree     map[int][]int
}

// KILMT10SimulationResult is the output of a single bounded simulation.
// It provides path traversal, leaf ID, and per‑node statistics.
// Counts for distinct terminals, cache hits, revisits, and unknown
// evaluations are collected.

type KILMT10SimulationResult struct {
	Path              []int
	LeafID            int
	Nodes             map[int]*KILMT10NodeStat
	DistinctTerminals int
	CacheHits         int
	Revisits          int
	UnknownEval       int
}

// KILMT10MCTS runs a bounded MCTS search on an in‑memory tree defined by
// the evaluation function.
//
// The algorithm follows a lightweight policy:
//   - Prefer child with the most visits (ties broken by lowest id).
//   - Visits and values are updated during the walk.
//
// Counts for cache hits, revisits, and unknown evaluations are collected.
func KILMT10MCTS(cfg KILMT10SimulationConfig) (KILMT10SimulationResult, error) {
	if cfg.Budget <= 0 {
		return KILMT10SimulationResult{}, errors.New("budget must be > 0")
	}
	// Build node stats map on the fly.
	nodes := make(map[int]*KILMT10NodeStat)
	evalCache := make(map[int]float64)

	// Helper to get or create node stat.
	getNode := func(id int) *KILMT10NodeStat {
		n, ok := nodes[id]
		if !ok {
			n = &KILMT10NodeStat{ID: id}
			nodes[id] = n
		}
		return n
	}

	// Initialize tree if provided.
	if cfg.Tree != nil {
		for parent, childs := range cfg.Tree {
			node := getNode(parent)
			node.Children = childs
			for _, kid := range childs {
				getNode(kid) // ensure child exists
			}
		}
	}

	result := KILMT10SimulationResult{Nodes: nodes}
	seenTerminal := make(map[int]struct{})

	for step := 0; step < cfg.Budget; step++ {
		path := []int{cfg.RootID}
		currentID := cfg.RootID
		currentNode := getNode(currentID)
		currentNode.Visits++
		revisitsIncremented := false

		// Walk until leaf or dead‑end.
		for {
			childIDs := currentNode.Children
			if len(childIDs) == 0 {
				// Leaf or dead end.
				evalScore, err := kilmt10EvalLeaf(currentID, cfg.EvalFunc, evalCache, &result)
				currentNode.Value = evalScore
				if err == nil {
					result.LeafID = currentID
					if _, seen := seenTerminal[currentID]; !seen {
						result.DistinctTerminals++
						seenTerminal[currentID] = struct{}{}
					}
				}
				result.Path = path
				break
			}
			// Selection: choose child with most visits (ties broken by lowest id).
			sort.Slice(childIDs, func(i, j int) bool {
				ni := getNode(childIDs[i])
				nj := getNode(childIDs[j])
				if (ni.Visits == 0) != (nj.Visits == 0) {
					return ni.Visits == 0
				}
				if ni.Visits != nj.Visits {
					return ni.Visits > nj.Visits
				}
				return ni.ID < nj.ID
			})
			nextID := childIDs[0]
			nextNode := getNode(nextID)
			if nextNode.Visits > 0 && !revisitsIncremented {
				result.Revisits++
				revisitsIncremented = true
			}
			nextNode.Visits++
			path = append(path, nextID)
			currentID = nextID
			currentNode = nextNode
		}
	}

	return result, nil
}

// kilmt10EvalLeaf evaluates a leaf node, using cache where appropriate.
// It records cache hits and unknown evaluations into the result.
func kilmt10EvalLeaf(id int, evalFunc func(id int) (float64, error), cache map[int]float64, res *KILMT10SimulationResult) (float64, error) {
	if val, ok := cache[id]; ok {
		res.CacheHits++
		return val, nil
	}
	val, err := evalFunc(id)
	if err != nil {
		res.UnknownEval++
		return 0.0, err
	}
	cache[id] = val
	return val, nil
}

// KILMT10BuildTree builds a tree mapping nodes to their children.
func KILMT10BuildTree(relations map[int][]int) map[int]*KILMT10NodeStat {
	tree := make(map[int]*KILMT10NodeStat)
	for node, kids := range relations {
		if _, ok := tree[node]; !ok {
			tree[node] = &KILMT10NodeStat{ID: node}
		}
		nodeStat := tree[node]
		for _, kid := range kids {
			nodeStat.Children = append(nodeStat.Children, kid)
			if _, ok := tree[kid]; !ok {
				tree[kid] = &KILMT10NodeStat{ID: kid}
			}
		}
	}
	return tree
}

// KILMT10InjectTree injects child relationships into nodes.
func KILMT10InjectTree(tree map[int]*KILMT10NodeStat, nodes map[int]*KILMT10NodeStat) {
	for id, stat := range tree {
		node, ok := nodes[id]
		if !ok {
			continue
		}
		node.Children = stat.Children
	}
}
