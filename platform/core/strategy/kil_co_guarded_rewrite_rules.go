package strategy

import "math"

const KILCO05MaxRewriteSteps = 16

const (
	KILCO05StatusOk      = "OK"
	KILCO05StatusUnknown = "UNKNOWN"
	KILCO05StatusInvalid = "INVALID"
)

type KILCO05Expr struct {
	Op    string
	Value float64
	Known bool
	Left  *KILCO05Expr
	Right *KILCO05Expr
}

type KILCO05RewriteResult struct {
	Status  string
	Rule    string
	Expr    *KILCO05Expr
	Steps   int
	Reasons []string
}

func kilco05Finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func kilco05Clone(e *KILCO05Expr) *KILCO05Expr {
	if e == nil {
		return nil
	}
	return &KILCO05Expr{Op: e.Op, Value: e.Value, Known: e.Known,
		Left: kilco05Clone(e.Left), Right: kilco05Clone(e.Right)}
}

func kilco05Valid(e *KILCO05Expr) bool {
	if e == nil {
		return false
	}
	switch e.Op {
	case "const":
		return kilco05Finite(e.Value)
	case "add", "sub", "mul", "div":
		return e.Left != nil && e.Right != nil && kilco05Valid(e.Left) && kilco05Valid(e.Right)
	case "neg":
		return e.Left != nil && kilco05Valid(e.Left)
	default:
		return false
	}
}

func kilco05Known(e *KILCO05Expr) bool {
	if e == nil {
		return false
	}
	switch e.Op {
	case "const":
		return e.Known
	case "neg":
		return kilco05Known(e.Left)
	default:
		return kilco05Known(e.Left) && kilco05Known(e.Right)
	}
}

// KILCO05Rewrite applies only conservative, explicitly guarded identities.
// It never performs x/x, x*0, reassociation, approximate commutativity,
// log/product expansion or any rewrite when unknown/nonfinite evidence is
// present. Input is not mutated.
func KILCO05Rewrite(input *KILCO05Expr) KILCO05RewriteResult {
	out := KILCO05RewriteResult{Status: KILCO05StatusInvalid}
	if !kilco05Valid(input) {
		out.Reasons = append(out.Reasons, "invalid_or_nonfinite_expression")
		return out
	}
	expr := kilco05Clone(input)
	out.Expr = expr
	out.Status = KILCO05StatusOk
	if !kilco05Known(input) {
		out.Status = KILCO05StatusUnknown
		out.Reasons = append(out.Reasons, "unknown_or_missing_propagated")
		return out
	}
	for out.Steps < KILCO05MaxRewriteSteps {
		changed := false
		var rewrite func(e **KILCO05Expr)
		rewrite = func(ep **KILCO05Expr) {
			e := *ep
			if e == nil {
				return
			}
			// Bottom-up rewrite: children first, then this node.
			rewrite(&e.Left)
			rewrite(&e.Right)
			switch e.Op {
			case "mul":
				if e.Left != nil && e.Right != nil && e.Right.Op == "const" && e.Right.Value == 1 && e.Right.Known && kilco05Known(e.Left) {
					*ep = e.Left
					out.Rule = "mul_identity_right"
					out.Steps++
					changed = true
					return
				}
				if e.Left != nil && e.Right != nil && e.Left.Op == "const" && e.Left.Value == 1 && e.Left.Known && kilco05Known(e.Right) {
					*ep = e.Right
					out.Rule = "mul_identity_left"
					out.Steps++
					changed = true
					return
				}
			case "div":
				if e.Left != nil && e.Right != nil && e.Right.Op == "const" && e.Right.Value == 1 && e.Right.Known && kilco05Known(e.Left) {
					*ep = e.Left
					out.Rule = "div_identity_one"
					out.Steps++
					changed = true
					return
				}
			case "add":
				// x + 0 is unsafe for negative zero; only rewrite a known,
				// finite, non-zero x.
				if e.Left != nil && e.Right != nil && e.Right.Op == "const" && e.Right.Value == 0 && e.Right.Known && kilco05Known(e.Left) && e.Left.Op == "const" && e.Left.Value != 0 && !math.Signbit(e.Left.Value) {
					*ep = e.Left
					out.Rule = "add_zero_positive_known"
					out.Steps++
					changed = true
					return
				}
			case "sub":
				if e.Left != nil && e.Right != nil && e.Right.Op == "const" && e.Right.Value == 0 && e.Right.Known && kilco05Known(e.Left) {
					*ep = e.Left
					out.Rule = "sub_zero_identity"
					out.Steps++
					changed = true
					return
				}
			}
		}
		rewrite(&expr)
		out.Expr = expr
		if !changed {
			break
		}
	}
	if out.Steps >= KILCO05MaxRewriteSteps {
		out.Reasons = append(out.Reasons, "rewrite_step_cap")
	}
	return out
}
