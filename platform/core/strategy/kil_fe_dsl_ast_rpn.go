package strategy

import (
	"errors"
	"fmt"
)

// KILFEDSLNodeV0 represents an immutable expression tree node for the
// KIL‑FE DSL. The node can be either a terminal (Value set, Op empty) or an
// operator (Op set, Children populated). The structure is intentionally
// minimal and deterministic.
//
// Note: Identifier suffix V0 ensures uniqueness.
type KILFEDSLNodeV0 struct {
	Op       string            // operator name; empty for constants
	Value    interface{}       // literal value for constants; nil for operators
	Children []*KILFEDSLNodeV0 // child nodes; nil for constants
}

// KILFEDSLTokenV0 represents a token in postfix (Reverse Polish) notation.
// An operator token has Op set and Value nil; a literal token has Op empty.
type KILFEDSLTokenV0 struct {
	Op    string
	Value interface{}
}

// opcodeArityV0 maps operator names to their arity. The table is immutable
// (caller‑frozen) and must include all opcodes that the DSL supports.
// Extend carefully; changes require explicit ADR.
var opcodeArityV0 = map[string]int{
	"Add": 2,
	"Sub": 2,
}

// MaxDepthV0 and MaxTokensV0 guard against pathological ASTs. These limits
// are intentionally conservative; they can be tuned as the DSL evolves.
const (
	MaxDepthV0  = 1000
	MaxTokensV0 = 1000
)

// astToRPNV0 converts an immutable expression tree into a deterministic
// postfix token slice. It performs cycle detection, node count, and depth
// checking before traversal.
func astToRPNV0(root *KILFEDSLNodeV0) ([]KILFEDSLTokenV0, error) {
	if root == nil {
		return nil, errors.New("empty AST")
	}
	visited := make(map[*KILFEDSLNodeV0]bool)
	stack := make([]KILFEDSLTokenV0, 0, MaxTokensV0)
	var walk func(node *KILFEDSLNodeV0, depth int) error
	walk = func(node *KILFEDSLNodeV0, depth int) error {
		if node == nil {
			return nil
		}
		if depth > MaxDepthV0 {
			return fmt.Errorf("node depth %d exceeds MaxDepthV0 %d", depth, MaxDepthV0)
		}
		if visited[node] {
			return fmt.Errorf("cycle detected at node %p", node)
		}
		visited[node] = true
		// child nodes first
		for _, c := range node.Children {
			if err := walk(c, depth+1); err != nil {
				return err
			}
		}
		// then current node
		if node.Op == "" { // terminal
			stack = append(stack, KILFEDSLTokenV0{Op: "", Value: node.Value})
		} else {
			stack = append(stack, KILFEDSLTokenV0{Op: node.Op})
		}
		return nil
	}
	if err := walk(root, 0); err != nil {
		return nil, err
	}
	if len(stack) > MaxTokensV0 {
		return nil, fmt.Errorf("token count %d exceeds MaxTokensV0 %d", len(stack), MaxTokensV0)
	}
	return stack, nil
}

// rpnToASTV0 reconstructs an expression tree from a token slice. It validates
// opcode arity, stack underflow/overflow, and unknown operators.
func rpnToASTV0(tokens []KILFEDSLTokenV0) (*KILFEDSLNodeV0, error) {
	if len(tokens) == 0 {
		return nil, errors.New("empty token sequence")
	}
	stack := make([]*KILFEDSLNodeV0, 0, len(tokens))
	for i, tok := range tokens {
		if tok.Op == "" { // literal
			node := &KILFEDSLNodeV0{Value: tok.Value}
			stack = append(stack, node)
			continue
		}
		arity, ok := opcodeArityV0[tok.Op]
		if !ok {
			return nil, fmt.Errorf("unknown opcode %s at token %d", tok.Op, i)
		}
		if len(stack) < arity {
			return nil, fmt.Errorf("stack underflow for opcode %s at token %d", tok.Op, i)
		}
		children := make([]*KILFEDSLNodeV0, arity)
		for j := arity - 1; j >= 0; j-- {
			children[j] = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
		}
		node := &KILFEDSLNodeV0{Op: tok.Op, Children: children}
		stack = append(stack, node)
	}
	if len(stack) != 1 {
		return nil, fmt.Errorf("extra tokens left on stack: %d", len(stack))
	}
	return stack[0], nil
}

// equalASTV0 compares two ASTs for structural equality.
func equalASTV0(a, b *KILFEDSLNodeV0) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if a.Op != b.Op {
		return false
	}
	if a.Op == "" { // terminal compare values
		if a.Value != b.Value {
			return false
		}
		return true
	}
	if len(a.Children) != len(b.Children) {
		return false
	}
	for i := range a.Children {
		if !equalASTV0(a.Children[i], b.Children[i]) {
			return false
		}
	}
	return true
}
