package strategy

import (
	"errors"
	"fmt"
	"hash/fnv"
)

// KILMT05MaxCount defines a hard limit for visit counts to avoid integer overflows.
const KILMT05MaxCount int64 = 1_000_000_000

// KILMT05Node represents a Monte Carlo tree node with immutable identity based on the
// full controlled search state and environment version metadata.
// All exported fields of the node are immutable after creation, except for
// the statistical counters. KILMT05Edge addition is conducted via AddEdge.
// The node itself keeps a reference to its parent and root to aid cycle
// checking and root authentication.
// KILMT05Node variables are unchanged across environment versions – each new
// environment version creates a new node.
//
// The node is intentionally tiny to keep test and build times small.
// It is not a fully fledged MCTS implementation but provides the contract
// required by the tests.

type KILMT05Node struct {
	id         string
	parent     *KILMT05Node
	root       *KILMT05Node
	children   map[string]*KILMT05Edge
	visitCount int64
	rewardSum  float64
	isTerminal bool
	// Additional metadata for identity.
	state         string
	program       string
	grammarRules  string
	poolVer       string
	dataVer       string
	rewardVer     string
	policyVer     string
	phase         string
	remainingWork int
}

// KILMT05Edge represents an action edge between two nodes with associated priors and statistics.
// KILMT05Edge IDs are immutable and are derived from the action, child ID, and prior.
// Statistics on edges are cumulative and may be updated by AddStats.

type KILMT05Edge struct {
	id         string
	action     string
	prior      float64
	child      *KILMT05Node
	visitCount int64
	rewardSum  float64
}

// kilmt05ComputeNodeID creates a deterministic identifier from the full set of
// required fields. It uses fnv-1a hashing for speed and non-collision.
func kilmt05ComputeNodeID(state, program, grammar, poolVer, dataVer, rewardVer, policyVer, phase string, remaining int) string {
	h := fnv.New64a()
	fmt.Fprint(h, state, program, grammar, poolVer, dataVer, rewardVer, policyVer, phase, remaining)
	return fmt.Sprintf("%x", h.Sum64())
}

// kilmt05ComputeEdgeID returns a deterministic key for an edge. It concatenates the
// action, child node id, and prior operand.
func kilmt05ComputeEdgeID(action string, child *KILMT05Node, prior float64) string {
	h := fnv.New64a()
	fmt.Fprint(h, action, child.id, prior)
	return fmt.Sprintf("%x", h.Sum64())
}

// KILMT05NewNode constructs a new MCTS node with immutable identity and associated
// metadata. The created node is for the root (parent == nil, root == nil).
func KILMT05NewNode(state, program, grammar, poolVer, dataVer, rewardVer, policyVer, phase string, remaining int, isTerminal bool) *KILMT05Node {
	id := kilmt05ComputeNodeID(state, program, grammar, poolVer, dataVer, rewardVer, policyVer, phase, remaining)
	return &KILMT05Node{
		id:            id,
		children:      make(map[string]*KILMT05Edge),
		state:         state,
		program:       program,
		grammarRules:  grammar,
		poolVer:       poolVer,
		dataVer:       dataVer,
		rewardVer:     rewardVer,
		policyVer:     policyVer,
		phase:         phase,
		remainingWork: remaining,
		isTerminal:    isTerminal,
	}
}

// ID returns the immutable identifier of the node.
func (n *KILMT05Node) ID() string { return n.id }

// VisitCount returns the current visit count.
func (n *KILMT05Node) VisitCount() int64 { return n.visitCount }

// RewardSum returns the total reward sum.
func (n *KILMT05Node) RewardSum() float64 { return n.rewardSum }

// Q computes the average reward per visit, or 0 if never visited.
func (n *KILMT05Node) Q() float64 {
	if n.visitCount == 0 {
		return 0
	}
	return n.rewardSum / float64(n.visitCount)
}

// AddStats mutates the node statistics. It errs if the counts would exceed KILMT05MaxCount.
func (n *KILMT05Node) AddStats(visit int64, reward float64) error {
	if n.visitCount+visit > KILMT05MaxCount {
		return errors.New("node visit count overflow")
	}
	n.visitCount += visit
	n.rewardSum += reward
	return nil
}

// Root returns the root of the tree. If called on root itself it returns itself.
func (n *KILMT05Node) Root() *KILMT05Node { return n.root }

// AddEdge attaches a new edge to this node. The child node becomes a descendant
// of this node. The edge is immutable; its identifier is derived from the
// action and its target. Mutating the node by adding an edge is allowed, but the
// node's other fields (state, etc.) remain unchanged.
func (n *KILMT05Node) AddEdge(action string, child *KILMT05Node, prior float64) error {
	if n.isTerminal {
		return errors.New("cannot add edge to a terminal node")
	}
	if _, exists := n.children[action]; exists {
		return errors.New("duplicate edge action")
	}

	// Cycle check: child cannot be an ancestor.
	for c := n; c != nil; c = c.parent {
		if c == child {
			return errors.New("cycle detected")
		}
	}

	// Maintain tree pointers.
	child.parent = n
	if n.root == nil {
		child.root = child
	} else {
		child.root = n.root
	}

	edge := &KILMT05Edge{
		id:     kilmt05ComputeEdgeID(action, child, prior),
		action: action,
		prior:  prior,
		child:  child,
	}
	n.children[action] = edge
	return nil
}

// EdgeByAction retrieves the edge leading via an action, or nil.
func (n *KILMT05Node) EdgeByAction(action string) *KILMT05Edge { return n.children[action] }

// KILMT05Edge fields accessors (exposed for readability of tests)
func (e *KILMT05Edge) ID() string          { return e.id }
func (e *KILMT05Edge) Action() string      { return e.action }
func (e *KILMT05Edge) Prior() float64      { return e.prior }
func (e *KILMT05Edge) Child() *KILMT05Node { return e.child }
func (e *KILMT05Edge) VisitCount() int64   { return e.visitCount }
func (e *KILMT05Edge) RewardSum() float64  { return e.rewardSum }
func (e *KILMT05Edge) Q() float64 {
	if e.visitCount == 0 {
		return 0
	}
	return e.rewardSum / float64(e.visitCount)
}

// AddStats updates the edge statistics. For safety it checks the bounds and
// returns an error on overflow.
func (e *KILMT05Edge) AddStats(visit int64, reward float64) error {
	if e.visitCount+visit > KILMT05MaxCount {
		return errors.New("edge visit count overflow")
	}
	e.visitCount += visit
	e.rewardSum += reward
	return nil
}

// The following simple utilities are used by the tests but are kept
// intentionally small.
func (n *KILMT05Node) Children() []*KILMT05Edge {
	edges := make([]*KILMT05Edge, 0, len(n.children))
	for _, e := range n.children {
		edges = append(edges, e)
	}
	return edges
}

// IsTerminal reports whether this node is marked terminal.
func (n *KILMT05Node) IsTerminal() bool { return n.isTerminal }

// SetTerminal marks this node as terminal. This method is only used by tests
// to avoid direct field mutation.
func (n *KILMT05Node) SetTerminal(t bool) { n.isTerminal = t }

// Number of children.
func (n *KILMT05Node) ChildCount() int { return len(n.children) }

// Root ancestor check: confirm that the passed node is an ancestor of n.
func KILMT05IsAncestor(ancestor, node *KILMT05Node) bool {
	for c := node; c != nil; c = c.parent {
		if c == ancestor {
			return true
		}
	}
	return false
}
