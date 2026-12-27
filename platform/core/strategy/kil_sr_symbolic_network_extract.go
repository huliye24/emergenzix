package strategy

import (
	"errors"
	"fmt"
	"math"
)

// KILSR09Node represents a node in the symbolic network trace.
// Supported operators: "const", "var", "+", "-", "*", "/", "^".
// For "const", Value holds the numeric value.
// For "var", Label holds variable name.
// For binary ops, Args contains exactly two sub‑nodes.
// Unsupported nodes result in an error during extraction.
type KILSR09Node struct {
	Op    string
	Args  []*KILSR09Node
	Value float64
	Label string
}

// KILSR09ExportFormula converts a frozen symbolic‑network trace into a canonical
// infix string representation using parentheses to preserve precedence.
// Unsupported node kinds return an error.
func KILSR09ExportFormula(root *KILSR09Node) (string, error) {
	if root == nil {
		return "", errors.New("empty trace")
	}
	return kilsr09FormatNode(root)
}

// kilsr09FormatNode formats a node recursively.
func kilsr09FormatNode(n *KILSR09Node) (string, error) {
	switch n.Op {
	case "const":
		return fmt.Sprintf("%v", n.Value), nil
	case "var":
		if n.Label == "" {
			return "", errors.New("variable without label")
		}
		return n.Label, nil
	case "+", "-", "*", "/", "^":
		if len(n.Args) != 2 {
			return "", fmt.Errorf("operator %s requires two operands", n.Op)
		}
		left, err := kilsr09FormatNode(n.Args[0])
		if err != nil {
			return "", err
		}
		right, err := kilsr09FormatNode(n.Args[1])
		if err != nil {
			return "", err
		}
		// Wrap operands in parentheses to ensure order.
		return fmt.Sprintf("(%s %s %s)", left, n.Op, right), nil
	default:
		return "", fmt.Errorf("unsupported operator %s", n.Op)
	}
}

// KILSR09EvaluateSimple evaluates the expression tree against a variable mapping.
func KILSR09EvaluateSimple(root *KILSR09Node, vars map[string]float64) (float64, error) {
	if root == nil {
		return 0, errors.New("empty trace")
	}
	return kilsr09EvalNode(root, vars)
}

func kilsr09EvalNode(n *KILSR09Node, vars map[string]float64) (float64, error) {
	switch n.Op {
	case "const":
		return n.Value, nil
	case "var":
		val, ok := vars[n.Label]
		if !ok {
			return 0, fmt.Errorf("unknown variable %s", n.Label)
		}
		return val, nil
	case "+":
		a, err := kilsr09EvalNode(n.Args[0], vars)
		if err != nil {
			return 0, err
		}
		b, err := kilsr09EvalNode(n.Args[1], vars)
		if err != nil {
			return 0, err
		}
		return a + b, nil
	case "-":
		a, err := kilsr09EvalNode(n.Args[0], vars)
		if err != nil {
			return 0, err
		}
		b, err := kilsr09EvalNode(n.Args[1], vars)
		if err != nil {
			return 0, err
		}
		return a - b, nil
	case "*":
		a, err := kilsr09EvalNode(n.Args[0], vars)
		if err != nil {
			return 0, err
		}
		b, err := kilsr09EvalNode(n.Args[1], vars)
		if err != nil {
			return 0, err
		}
		return a * b, nil
	case "/":
		a, err := kilsr09EvalNode(n.Args[0], vars)
		if err != nil {
			return 0, err
		}
		b, err := kilsr09EvalNode(n.Args[1], vars)
		if err != nil {
			return 0, err
		}
		if b == 0 {
			return 0, errors.New("division by zero")
		}
		return a / b, nil
	case "^":
		a, err := kilsr09EvalNode(n.Args[0], vars)
		if err != nil {
			return 0, err
		}
		b, err := kilsr09EvalNode(n.Args[1], vars)
		if err != nil {
			return 0, err
		}
		return math.Pow(a, b), nil
	default:
		return 0, fmt.Errorf("unsupported operator %s", n.Op)
	}
}
