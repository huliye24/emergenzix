package strategy

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"strings"
)

var kilsr01AllowedOperators = []string{"+", "-", "*", "/", "sin", "cos", "exp", "log"}

// KILSR01SyntheticFormula represents a deterministic synthetic expression.
type KILSR01SyntheticFormula struct {
	ID       string
	Expr     string
	Depth    int
	OpsCount int
	Category string
}

// NewKILSR01SyntheticCatalog returns a deterministic collection of synthetic formulas.
func NewKILSR01SyntheticCatalog(seed int, count int, maxDepth int, opsLimit int) []KILSR01SyntheticFormula {
	rand.Seed(int64(seed))
	formulas := make([]KILSR01SyntheticFormula, 0, count)
	for i := 0; i < count; i++ {
		expr, depth, ops := kilsr01GenExpr(0, maxDepth, opsLimit)
		id := fmt.Sprintf("%x", sha256.Sum256([]byte(expr)))[0:8]
		cat := kilsr01ClassifyExpr(expr)
		formulas = append(formulas, KILSR01SyntheticFormula{ID: id, Expr: expr, Depth: depth, OpsCount: ops, Category: cat})
	}
	return formulas
}

// kilsr01GenExpr builds an expression using at most opsRemaining operators while respecting maxDepth.
func kilsr01GenExpr(currentDepth, maxDepth, opsRemaining int) (string, int, int) {
	if currentDepth >= maxDepth || opsRemaining <= 0 {
		// leaf node: either input variable or a constant
		if rand.Intn(2) == 0 {
			return "x", currentDepth, 0
		}
		return fmt.Sprintf("%0.2f", rand.Float64()*10.0), currentDepth, 0
	}
	op := kilsr01AllowedOperators[rand.Intn(len(kilsr01AllowedOperators))]
	switch op {
	case "+", "-", "*", "/":
		// binary operator splits the remaining operators between left and right children
		leftOps := rand.Intn(opsRemaining) // 0 .. opsRemaining-1
		rightOps := opsRemaining - 1 - leftOps
		left, dl, ol := kilsr01GenExpr(currentDepth+1, maxDepth, leftOps)
		right, dr, orr := kilsr01GenExpr(currentDepth+1, maxDepth, rightOps)
		expr := fmt.Sprintf("(%s %s %s)", left, op, right)
		depth := kilsr01Max(dl, dr)
		ops := ol + orr + 1
		return expr, depth, ops
	case "sin", "cos", "exp", "log":
		sub, ds, os := kilsr01GenExpr(currentDepth+1, maxDepth, opsRemaining-1)
		expr := fmt.Sprintf("%s(%s)", op, sub)
		depth := ds
		ops := os + 1
		return expr, depth, ops
	default:
		return "x", currentDepth, 0
	}
}

func kilsr01Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func kilsr01ClassifyExpr(expr string) string {
	// Simple heuristics for classification.
	switch {
	case strings.Contains(expr, "("):
		if strings.Contains(expr, "sin") || strings.Contains(expr, "cos") || strings.Contains(expr, "exp") || strings.Contains(expr, "log") {
			return "nonlinear"
		}
		return "composition"
	case strings.Trim(expr, "x0123456789.") == "":
		return "identity"
	case strings.Count(expr, "+") == 1 || strings.Count(expr, "-") == 1 || strings.Count(expr, "*") == 1 || strings.Count(expr, "/") == 1:
		return "linear"
	case strings.Count(expr, "*") >= 2:
		return "product"
	default:
		return "unknown"
	}
}
