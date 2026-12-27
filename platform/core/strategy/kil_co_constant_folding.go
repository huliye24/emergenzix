package strategy

// KILCO04Expr represents a node in a binary expression tree that may consist of
// primitive literals and binary operations. Only literal-only subtrees are
// eligible for constant folding.
// It is intentionally minimal; the evaluator in this repository is
// purely compile‑time so no runtime dependencies are required.
// The contract of KILCO04Expr: the Fold method returns a semantically equivalent
// expression where all eligible sub‑expressions have been evaluated to a literal.
//
// The functions and structs in this file are prefixed with KILCO04* to
// avoid name clashes with other strategy code.

type KILCO04Expr interface {
	// Fold evaluates all literal‑only sub‑expressions and returns the
	// resulting expression.  The implementation is free to mutate the
	// receiver or return a new tree; the tests only rely on the return
	// value.
	Fold() KILCO04Expr
}

// KILCO04Literal represents a compile‑time constant of type float64.
// Only float64 literals are supported in this exercise.
//
// In future work, an arbitrary‑precision type or a unit type may be
// added, but there is no need for that here.

type KILCO04Literal struct {
	Value float64
}

func (l KILCO04Literal) Fold() KILCO04Expr { return l }

// KILCO04Binary represents a binary arithmetic operation on two expressions.
// The Op field is one of "+", "-", "*", or "/".  Unsupported ops are
// preserved without folding.
// Note: the external packages that rely on this evaluator expect the
// semantics of IEEE‑754 as implemented by Go's float64 type.

type KILCO04Binary struct {
	Op          string
	Left, Right KILCO04Expr
}

func (b KILCO04Binary) Fold() KILCO04Expr {
	// Recursively fold children first.
	lf := b.Left.Fold()
	rf := b.Right.Fold()
	// If both are literals, compute the result.
	lLit, lOK := lf.(KILCO04Literal)
	rLit, rOK := rf.(KILCO04Literal)
	if lOK && rOK {
		var res float64
		switch b.Op {
		case "+":
			res = lLit.Value + rLit.Value
		case "-":
			res = lLit.Value - rLit.Value
		case "*":
			res = lLit.Value * rLit.Value
		case "/":
			res = lLit.Value / rLit.Value
		default:
			// Unsupported operator; keep as binary.
			return KILCO04Binary{Op: b.Op, Left: lf, Right: rf}
		}
		return KILCO04Literal{Value: res}
	}
	// Not fully constant; return the binary with folded children.
	return KILCO04Binary{Op: b.Op, Left: lf, Right: rf}
}

// KILCO04FoldExpr folds an expression tree and returns the resulting
// tree.
func KILCO04FoldExpr(e KILCO04Expr) KILCO04Expr { return e.Fold() }

// Helper constant literals for convenience in tests.
var (
	KILCO04Zero    = KILCO04Literal{Value: 0}
	KILCO04NegZero = KILCO04Literal{Value: -0}
)
