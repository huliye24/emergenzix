package strategy

import "testing"

func TestKILMT06BasicSelection(t *testing.T) {
	edges := []KILMT06EdgeSpec{
		{ActionID: 1, Prior: 0.5, Visited: 0, Value: 10},
		{ActionID: 2, Prior: 0.1, Visited: 5, Value: 20},
	}
	sel, err := KILMT06PUCTSelect(edges, 100, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ActionID != 2 {
		t.Fatalf("expected action 2, got %d", sel.ActionID)
	}
}

func TestKILMT06ParentVisitsZero(t *testing.T) {
	edges := []KILMT06EdgeSpec{
		{ActionID: 1, Prior: 0.9, Visited: 0, Value: 5},
		{ActionID: 2, Prior: 0.1, Visited: 0, Value: 10},
	}
	sel, err := KILMT06PUCTSelect(edges, 0, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ActionID != 2 {
		t.Fatalf("expected action 2, got %d", sel.ActionID)
	}
}

func TestKILMT06DeterministicTie(t *testing.T) {
	// Two edges that produce identical score with c=1, parentVisits=4.
	edges := []KILMT06EdgeSpec{
		{ActionID: 2, Prior: 0.5, Visited: 1, Value: 2},
		{ActionID: 1, Prior: 0.5, Visited: 1, Value: 2},
	}
	sel, err := KILMT06PUCTSelect(edges, 4, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ActionID != 1 {
		t.Fatalf("expected action 1 due to tie-breaking, got %d", sel.ActionID)
	}
}

func TestKILMT06InvalidCoefficient(t *testing.T) {
	edges := []KILMT06EdgeSpec{{ActionID: 1, Prior: 0.5, Visited: 0, Value: 10}}
	if _, err := KILMT06PUCTSelect(edges, 10, -1); err == nil {
		t.Fatalf("expected error for negative coefficient")
	}
}

func TestKILMT06AllIllegal(t *testing.T) {
	edges := []KILMT06EdgeSpec{
		{ActionID: 1, Prior: -0.1, Visited: 0, Value: 5},
		{ActionID: 2, Prior: -0.2, Visited: 0, Value: 10},
	}
	if _, err := KILMT06PUCTSelect(edges, 10, 1); err == nil {
		t.Fatalf("expected error when all edges are illegal")
	}
}

func TestKILMT06ZeroVisits(t *testing.T) {
	edges := []KILMT06EdgeSpec{
		{ActionID: 1, Prior: 0.3, Visited: 0, Value: 5},
		{ActionID: 2, Prior: 0.2, Visited: 0, Value: 7},
	}
	sel, err := KILMT06PUCTSelect(edges, 25, 0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sel.ActionID != 2 {
		t.Fatalf("expected action 2, got %d", sel.ActionID)
	}
}
