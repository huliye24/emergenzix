package strategy

import "testing"

func TestKILSR09ExportFormula_Simple(t *testing.T) {
	// Build (x + 2) * 3
	x := &KILSR09Node{Op: "var", Label: "x"}
	two := &KILSR09Node{Op: "const", Value: 2}
	add := &KILSR09Node{Op: "+", Args: []*KILSR09Node{x, two}}
	three := &KILSR09Node{Op: "const", Value: 3}
	mul := &KILSR09Node{Op: "*", Args: []*KILSR09Node{add, three}}

	got, err := KILSR09ExportFormula(mul)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "((x + 2) * 3)"
	if got != want {
		t.Fatalf("expected %q got %q", want, got)
	}

	// Evaluate
	val, err := KILSR09EvaluateSimple(mul, map[string]float64{"x": 5})
	if err != nil {
		t.Fatalf("evaluation error: %v", err)
	}
	if val != 21 {
		t.Fatalf("expected 21 got %v", val)
	}
}

func TestKILSR09ExportFormula_UnsupportedOp(t *testing.T) {
	bad := &KILSR09Node{Op: "mod", Args: []*KILSR09Node{}}
	if _, err := KILSR09ExportFormula(bad); err == nil {
		t.Fatalf("expected error for unsupported op")
	}
}

func TestKILSR09ExportFormula_Empty(t *testing.T) {
	if _, err := KILSR09ExportFormula(nil); err == nil {
		t.Fatalf("expected error for nil root")
	}
}
