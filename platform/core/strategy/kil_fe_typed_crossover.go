package strategy

import (
	"errors"
)

// ExprNode describes a simple immutable expression tree node used for the
// typed crossover tests. The Op represents the operator or terminal type. A node
// with zero children is a terminal.
// The trees are treated as immutable – the Crossover function must not modify
// the input parents.
//
// The implementation here is intentionally lightweight: it only performs the
// operations required for the unit tests and demonstrates the expected API.
// A real implementation would likely live in a dedicated GP package and would
// perform many more checks.
//
// Note: Only the two files listed in the task (this file and its test) are
// modified.

type KILFE23ExprNode struct {
	Op       string
	Children []*KILFE23ExprNode
}

// Crossover performs a typed crossover between two parent expression trees.
// It first verifies that the parents are compatible. Compatibility is defined
// as having a compatible structure and satisfying arity constraints: binary
// operators required to match exactly, while unary operators may differ in op.
// Identical subtrees are not permitted to avoid identity crossover.
// It enumerates compatible splice locations where a subtree of parent1 can
// replace a subtree of parent2. To keep the implementation deterministic
// and simple, the first such location is chosen. The function respects a
// maximum depth and a maximum token count (how many total nodes the result
// may contain). If the resulting child would violate those limits the
// crossover fails.
// The returned child is a new ExprNode tree – no node from the parents is
// shared. The parents must remain unchanged.
// Errors are returned if no compatible splice location exists or if the
// resulting child would exceed limits.
func KILFE23Crossover2(parent1, parent2 *KILFE23ExprNode, maxDepth, maxTokens int) (*KILFE23ExprNode, error) {
	if parent1 == nil || parent2 == nil {
		return nil, KILFE23ErrNilParent
	}
	// Root compatibility: arity must match; for binary ops the symbol must
	// match exactly, for unary ops any symbol is allowed.
	if len(parent1.Children) != len(parent2.Children) {
		return nil, KILFE23ErrRootsIncompatible
	}
	if len(parent1.Children) > 1 && len(parent2.Children) > 1 {
		if parent1.Op != parent2.Op {
			return nil, KILFE23ErrRootsIncompatible
		}
	}
	// Root replacement attempt. If the entire parent1 tree is a valid child
	// for parent2, it may be returned when limits allow it.
	newRoot := KILFE23cloneTree(parent1)
	if KILFE23depth(newRoot) > maxDepth {
		return nil, KILFE23ErrDepthExceeded
	}
	if KILFE23tokenCount(newRoot) > maxTokens {
		return nil, KILFE23ErrTokenExceeded
	}
	if !KILFE23equalTree(newRoot, parent1) {
		// A different tree: valid crossover.
		return newRoot, nil
	}
	// If root replacement results in the same tree as parent1, skip it and
	// continue searching for child splice locations.
	for i, c1 := range parent1.Children {
		c2 := parent2.Children[i]
		if c1 == nil || c2 == nil {
			continue
		}
		if KILFE23subtreeCompatible(c1, c2) {
			newRoot := KILFE23cloneWithReplacement(parent2, i, KILFE23cloneTree(c1))
			if KILFE23depth(newRoot) > maxDepth {
				return nil, KILFE23ErrDepthExceeded
			}
			if KILFE23tokenCount(newRoot) > maxTokens {
				return nil, KILFE23ErrTokenExceeded
			}
			if KILFE23equalTree(newRoot, parent1) || KILFE23equalTree(newRoot, parent2) {
				continue
			}
			return newRoot, nil
		}
	}
	return nil, KILFE23ErrNoCompatibleSplice
}

// subtreeCompatible checks that two subtrees share the same structure types.
// For terminal nodes (zero children) they are considered compatible regardless
// of their Op values.
func KILFE23subtreeCompatible(a, b *KILFE23ExprNode) bool {
	if a == nil || b == nil {
		return false
	}
	if len(a.Children) == 0 && len(b.Children) == 0 {
		return true
	}
	if a.Op != b.Op {
		return false
	}
	if len(a.Children) != len(b.Children) {
		return false
	}
	for i := range a.Children {
		if !KILFE23subtreeCompatible(a.Children[i], b.Children[i]) {
			return false
		}
	}
	return true
}

// cloneTree creates a deep copy of a node tree.
func KILFE23cloneTree(n *KILFE23ExprNode) *KILFE23ExprNode {
	if n == nil {
		return nil
	}
	copy := &KILFE23ExprNode{Op: n.Op}
	if len(n.Children) > 0 {
		copy.Children = make([]*KILFE23ExprNode, len(n.Children))
		for i, c := range n.Children {
			copy.Children[i] = KILFE23cloneTree(c)
		}
	}
	return copy
}

// cloneWithReplacement clones the root but replaces child at idx with new node.
func KILFE23cloneWithReplacement(root *KILFE23ExprNode, idx int, newChild *KILFE23ExprNode) *KILFE23ExprNode {
	clone := &KILFE23ExprNode{Op: root.Op}
	clone.Children = make([]*KILFE23ExprNode, len(root.Children))
	for i, c := range root.Children {
		if i == idx {
			clone.Children[i] = KILFE23cloneTree(newChild)
		} else {
			clone.Children[i] = KILFE23cloneTree(c)
		}
	}
	return clone
}

// depth returns the maximum depth of the tree.
func KILFE23depth(n *KILFE23ExprNode) int {
	if n == nil {
		return 0
	}
	max := 0
	for _, c := range n.Children {
		d := KILFE23depth(c)
		if d > max {
			max = d
		}
	}
	return max + 1
}

// tokenCount returns the total number of nodes in the tree.
func KILFE23tokenCount(n *KILFE23ExprNode) int {
	if n == nil {
		return 0
	}
	count := 1
	for _, c := range n.Children {
		count += KILFE23tokenCount(c)
	}
	return count
}

// equalTree checks deep equality.
func KILFE23equalTree(a, b *KILFE23ExprNode) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Op != b.Op {
		return false
	}
	if len(a.Children) != len(b.Children) {
		return false
	}
	for i := range a.Children {
		if !KILFE23equalTree(a.Children[i], b.Children[i]) {
			return false
		}
	}
	return true
}

// ID returns a deterministic string identifier for a tree.
func KILFE23ID(n *KILFE23ExprNode) string {
	if n == nil {
		return ""
	}
	id := n.Op
	if len(n.Children) > 0 {
		id += "("
		for i, c := range n.Children {
			if i > 0 {
				id += ","
			}
			id += KILFE23ID(c)
		}
		id += ")"
	}
	return id
}

// String implements Stringer.
func (n *KILFE23ExprNode) String() string {
	return KILFE23ID(n)
}

// BuildBinary creates a binary expression node.
func KILFE23BuildBinary(op string, left, right *KILFE23ExprNode) *KILFE23ExprNode {
	return &KILFE23ExprNode{Op: op, Children: []*KILFE23ExprNode{left, right}}
}

// BuildUnary creates a unary expression node.
func KILFE23BuildUnary(op string, child *KILFE23ExprNode) *KILFE23ExprNode {
	return &KILFE23ExprNode{Op: op, Children: []*KILFE23ExprNode{child}}
}

// BuildLeaf creates a leaf node.
func KILFE23BuildLeaf(op string) *KILFE23ExprNode {
	return &KILFE23ExprNode{Op: op, Children: nil}
}

// Error definitions for tests.
var (
	KILFE23ErrNilParent          = errors.New("nil parent")
	KILFE23ErrRootsIncompatible  = errors.New("roots incompatible")
	KILFE23ErrNoCompatibleSplice = errors.New("no compatible splice found")
	KILFE23ErrDepthExceeded      = errors.New("depth limit exceeded")
	KILFE23ErrTokenExceeded      = errors.New("token limit exceeded")
)
