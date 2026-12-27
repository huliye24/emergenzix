package strategy

import (
	"math"
	"testing"
)

func kilco05Const(v float64) *KILCO05Expr { return &KILCO05Expr{Op: "const", Value: v, Known: true} }

func kilco05Binary(op string, left, right *KILCO05Expr) *KILCO05Expr {
	return &KILCO05Expr{Op: op, Left: left, Right: right}
}

func TestKILCO05SafeIdentityAndImmutable(t *testing.T) {
	x := kilco05Const(7)
	input := kilco05Binary("mul", x, kilco05Const(1))
	before := *input
	res := KILCO05Rewrite(input)
	if res.Status != KILCO05StatusOk || res.Rule != "mul_identity_right" || res.Steps != 1 {
		t.Fatalf("unexpected rewrite: %+v", res)
	}
	if res.Expr.Op != "const" || res.Expr.Value != 7 {
		t.Fatalf("result expr wrong: %+v", res.Expr)
	}
	if input.Op != before.Op || input.Left != before.Left || input.Right != before.Right {
		t.Fatal("input must not be mutated")
	}
}

func TestKILCO05NegativeZeroNonFiniteAndMissing(t *testing.T) {
	negZero := math.Copysign(0, -1)
	neg := kilco05Binary("add", kilco05Const(negZero), kilco05Const(0))
	if res := KILCO05Rewrite(neg); res.Steps != 0 || res.Rule != "" {
		t.Fatalf("negative zero addition must not rewrite: %+v", res)
	}
	nonfinite := &KILCO05Expr{Op: "const", Value: math.Inf(1), Known: true}
	if res := KILCO05Rewrite(nonfinite); res.Status != KILCO05StatusInvalid {
		t.Fatalf("nonfinite must be invalid: %+v", res)
	}
	unknown := &KILCO05Expr{Op: "const", Value: 2, Known: false}
	if res := KILCO05Rewrite(kilco05Binary("mul", unknown, kilco05Const(1))); res.Status != KILCO05StatusUnknown {
		t.Fatalf("missing must propagate UNKNOWN: %+v", res)
	}
}

func TestKILCO05GuardedDivideAndReassociationNotApplied(t *testing.T) {
	x := kilco05Const(3)
	for _, expr := range []*KILCO05Expr{
		kilco05Binary("div", x, x),
		kilco05Binary("mul", x, kilco05Const(0)),
		kilco05Binary("add", kilco05Binary("add", x, kilco05Const(1)), kilco05Const(2)),
		kilco05Binary("div", kilco05Const(1), kilco05Const(0)),
	} {
		res := KILCO05Rewrite(expr)
		if res.Steps != 0 {
			t.Fatalf("unsafe rewrite applied: %+v", res)
		}
	}
}
