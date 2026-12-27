package strategy

import (
	"math"
	"testing"
)

func TestKILCO04ConstantFolding(t *testing.T) {
	// Helper to extract literal value, failing the test if not a literal.
	extract := func(e KILCO04Expr, errMsg string) float64 {
		lit, ok := e.(KILCO04Literal)
		if !ok {
			t.Fatalf("%s: expected literal, got %T", errMsg, e)
		}
		return lit.Value
	}

	t.Run("simple addition", func(t *testing.T) {
		expr := KILCO04Binary{Op: "+", Left: KILCO04Literal{Value: 2}, Right: KILCO04Literal{Value: 3}}
		res := KILCO04FoldExpr(expr)
		if v := extract(res, "addition"); v != 5 {
			t.Fatalf("unexpected result %v, want 5", v)
		}
	})

	t.Run("nested multiplication and addition", func(t *testing.T) {
		expr := KILCO04Binary{Op: "+", Left: KILCO04Binary{Op: "*", Left: KILCO04Literal{Value: 2}, Right: KILCO04Literal{Value: 3}}, Right: KILCO04Literal{Value: 4}}
		res := KILCO04FoldExpr(expr)
		if v := extract(res, "nested"); v != 10 {
			t.Fatalf("unexpected result %v, want 10", v)
		}
	})

	t.Run("negative zero addition", func(t *testing.T) {
		expr := KILCO04Binary{Op: "+", Left: KILCO04NegZero, Right: KILCO04Zero}
		res := KILCO04FoldExpr(expr)
		v := extract(res, "negative zero")
		if v != 0 {
			t.Fatalf("expected 0, got %v", v)
		}
		if math.Signbit(v) {
			t.Fatalf("expected positive zero, got negative zero")
		}
	})

	t.Run("subnormal underflow", func(t *testing.T) {
		// 1e-323 * 1e-323 underflows to zero.
		a := math.SmallestNonzeroFloat64 // ~5e-324
		expr := KILCO04Binary{Op: "*", Left: KILCO04Literal{Value: a}, Right: KILCO04Literal{Value: a}}
		res := KILCO04FoldExpr(expr)
		v := extract(res, "subnormal")
		if v != 0 {
			t.Fatalf("expected 0, got %v", v)
		}
	})

	t.Run("division by zero", func(t *testing.T) {
		expr := KILCO04Binary{Op: "/", Left: KILCO04Literal{Value: 1}, Right: KILCO04Literal{Value: 0}}
		res := KILCO04FoldExpr(expr)
		v := extract(res, "div zero")
		if !math.IsInf(v, 1) {
			t.Fatalf("expected +Inf, got %v", v)
		}
	})

	t.Run("multiplication overflow", func(t *testing.T) {
		expr := KILCO04Binary{Op: "*", Left: KILCO04Literal{Value: 1e308}, Right: KILCO04Literal{Value: 1e308}}
		res := KILCO04FoldExpr(expr)
		v := extract(res, "overflow")
		if !math.IsInf(v, 1) {
			t.Fatalf("expected +Inf, got %v", v)
		}
	})
}
