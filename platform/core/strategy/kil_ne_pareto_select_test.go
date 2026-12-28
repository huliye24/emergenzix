package strategy

import (
	"math"
	"testing"
)

// helper to create candidate
func KILNE05cand(id string, ret, draw, stab, cost, comp float64, evidence bool) KILNE05KILNECandidate {
	return KILNE05KILNECandidate{ID: id, NetReturn: ret, Drawdown: draw, Stability: stab, Cost: cost, Complexity: comp, Evidence: evidence}
}

func TestKILNE05SelectPareto_Dominance(t *testing.T) {
	candidates := []KILNE05KILNECandidate{
		KILNE05cand("A", 10.0, 5.0, 8.0, 20.0, 3.0, true),
		KILNE05cand("B", 9.0, 4.0, 7.0, 30.0, 5.0, true),
	}
	front := KILNE05SelectPareto(candidates)
	if len(front) != 2 {
		t.Fatalf("expected 2 in front, got %d", len(front))
	}
	ids := map[string]bool{front[0].ID: true, front[1].ID: true}
	if !ids["A"] || !ids["B"] {
		t.Fatalf("front missing expected IDs: %v", ids)
	}
}

func TestKILNE05SelectPareto_EqualScores(t *testing.T) {
	candidates := []KILNE05KILNECandidate{
		KILNE05cand("A", 10.0, 5.0, 8.0, 20.0, 3.0, true),
		KILNE05cand("B", 10.0, 5.0, 8.0, 20.0, 3.0, true),
	}
	front := KILNE05SelectPareto(candidates)
	if len(front) != 2 {
		t.Fatalf("expected 2 in front, got %d", len(front))
	}
	if front[0].ID != "A" || front[1].ID != "B" {
		t.Fatalf("expected deterministic order A,B, got %v", front)
	}
}

func TestKILNE05SelectPareto_InvalidNaN(t *testing.T) {
	candidates := []KILNE05KILNECandidate{
		KILNE05cand("A", math.NaN(), 5.0, 8.0, 20.0, 3.0, true),
		KILNE05cand("B", 9.0, 4.0, 7.0, 30.0, 5.0, true),
	}
	front := KILNE05SelectPareto(candidates)
	if len(front) != 1 || front[0].ID != "B" {
		t.Fatalf("expected only B in front, got %v", front)
	}
}

func TestKILNE05SelectPareto_InvalidInf(t *testing.T) {
	candidates := []KILNE05KILNECandidate{
		KILNE05cand("A", math.Inf(1), 5.0, 8.0, 20.0, 3.0, true),
		KILNE05cand("B", 9.0, 4.0, 7.0, 30.0, 5.0, true),
	}
	front := KILNE05SelectPareto(candidates)
	if len(front) != 1 || front[0].ID != "B" {
		t.Fatalf("expected only B in front, got %v", front)
	}
}

func TestKILNE05SelectPareto_MissingEvidence(t *testing.T) {
	candidates := []KILNE05KILNECandidate{
		KILNE05cand("A", 10.0, 5.0, 8.0, 20.0, 3.0, false),
		KILNE05cand("B", 9.0, 4.0, 7.0, 30.0, 5.0, true),
	}
	front := KILNE05SelectPareto(candidates)
	if len(front) != 1 || front[0].ID != "B" {
		t.Fatalf("expected only B in front, got %v", front)
	}
}

func TestKILNE05SelectPareto_ShuffledInputPreservesOrdering(t *testing.T) {
	candidates := []KILNE05KILNECandidate{
		KILNE05cand("C", 8.0, 3.0, 9.0, 25.0, 4.0, true),
		KILNE05cand("A", 10.0, 5.0, 8.0, 20.0, 3.0, true),
		KILNE05cand("B", 9.0, 4.0, 7.0, 30.0, 5.0, true),
	}
	front := KILNE05SelectPareto(candidates)
	expectedOrder := []string{"A", "B", "C"}
	if len(front) != 3 {
		t.Fatalf("expected 3 in front, got %d", len(front))
	}
	for i, exp := range expectedOrder {
		if front[i].ID != exp {
			t.Fatalf("expected %s at position %d, got %s", exp, i, front[i].ID)
		}
	}
}
