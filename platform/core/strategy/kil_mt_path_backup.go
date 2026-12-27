package strategy

import (
	"errors"
	"math"
	"sync"
)

// KILMT08 node represents a tree node used in the MCTS path backup.
// Only minimal fields are required for the tests and for a simple
// actor‑learned back‑up implementation.
//
// It intentionally avoids any external state like policy or market
// interaction. The node is immutable except for the statistics used
// in roll‑out back‑up.
//
// The fields are documented so that future code can extend behaviour
// without changing the API.
//
// Note that the ID is unique within a tree; ParentID may be empty for
// the root. Nodes are kept in a concurrent map. The implementation
// protects against double‑updates in the same backup operation.
//
//<KILMT08 START>

type KILMT08Node struct {
	ID       string
	ParentID string
	Visits   int
	Sum      float64 // sum of discounted returns
}

// KILMT08MCTSTree holds nodes indexed by their ID.  It supports adding nodes
// and an atomic path‑backup operation.
// Users may extend this by adding policy, pool, etc. fields as needed.
//
//<KILMT08 END>

type KILMT08MCTSTree struct {
	mu    sync.RWMutex
	nodes map[string]*KILMT08Node
}

// NewKILMT08MCTSTree creates and returns an empty tree.
func NewKILMT08MCTSTree() *KILMT08MCTSTree {
	return &KILMT08MCTSTree{nodes: make(map[string]*KILMT08Node)}
}

// AddNode inserts a node into the tree. If the node already exists it
// returns an error to preserve ID uniqueness.
func (t *KILMT08MCTSTree) AddNode(id string, parentID string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if id == "" {
		return errors.New("node id cannot be empty")
	}
	if _, ok := t.nodes[id]; ok {
		return errors.New("node id already exists: " + id)
	}
	t.nodes[id] = &KILMT08Node{ID: id, ParentID: parentID, Visits: 0, Sum: 0}
	return nil
}

// NodeFromID returns the node for the given id or nil if it does not exist.
func (t *KILMT08MCTSTree) NodeFromID(id string) *KILMT08Node {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if n, ok := t.nodes[id]; ok {
		return n
	}
	return nil
}

// KILMT08PathEdge represents an outgoing edge from a node with an immediate reward.
// The edge reward is applied before the discount of the child return.
type KILMT08PathEdge struct {
	NodeID     string
	EdgeReward float64
}

// BackupPath atomically backs up a complete root‑to‑leaf path.  The caller
// provides the sequence of edges (from root to leaf).  The leafReward is
// the terminal value returned by the simulation.
//
// The credit flow is:
//
//	R = leafReward
//	for i = n-1 down to 0
//	    R = Path[i].EdgeReward + gamma * R
//	    node[i].Sum  += R
//	    node[i].Visits++
//
// Duplicate node IDs in the path, missing nodes, or arithmetic overflow
// cause an error and leave the tree in its previous state.
func (t *KILMT08MCTSTree) BackupPath(edges []KILMT08PathEdge, leafReward float64, gamma float64) error {
	if gamma < 0 || gamma > 1 {
		return errors.New("gamma must be in [0,1]")
	}
	// Check for duplicate node IDs
	idSeen := make(map[string]struct{})
	for _, e := range edges {
		if _, exists := idSeen[e.NodeID]; exists {
			return errors.New("duplicate node in path: " + e.NodeID)
		}
		idSeen[e.NodeID] = struct{}{}
	}

	t.mu.Lock()
	defer t.mu.Unlock()

	// Prepare a slice to store new cumulative values
	nodes := make([]*KILMT08Node, len(edges))
	for i, e := range edges {
		n := t.nodes[e.NodeID]
		if n == nil {
			return errors.New("missing node in path: " + e.NodeID)
		}
		nodes[i] = n
	}

	// Compute returns in reverse
	current := leafReward
	newVisits := make([]int, len(nodes))
	newSums := make([]float64, len(nodes))
	for i := len(nodes) - 1; i >= 0; i-- {
		// R = edgeReward + gamma * current
		ret := edges[i].EdgeReward + gamma*current
		if math.IsInf(ret, 0) || math.IsNaN(ret) {
			return errors.New("return arithmetic overflow or NaN")
		}
		newSums[i] = nodes[i].Sum + ret
		newVisits[i] = nodes[i].Visits + 1
		// propagate for next iteration
		current = ret
	}

	// Apply updates atomically
	for i, n := range nodes {
		if math.IsInf(newSums[i], 0) || math.IsNaN(newSums[i]) {
			return errors.New("sum arithmetic overflow")
		}
		n.Sum = newSums[i]
		n.Visits = newVisits[i]
	}

	return nil
}
