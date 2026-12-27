package strategy

import "testing"

func TestKILSR10BudgetTrim(t *testing.T) {
	seeds := []KILSR10Seed{
		{ID: "1", Source: "random", Formula: "a", Score: 0, Family: "fam1"},
		{ID: "2", Source: "random", Formula: "b", Score: 0, Family: "fam2"},
		{ID: "3", Source: "random", Formula: "c", Score: 0, Family: "fam3"},
		{ID: "4", Source: "random", Formula: "d", Score: 0, Family: "fam4"},
	}
	pop, err := NewKILSR10Population(seeds, 3, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(pop.Seeds) != 3 {
		t.Fatalf("expected 3 seeds, got %d", len(pop.Seeds))
	}
}

func TestKILSR10InsufficientDiversity(t *testing.T) {
	seeds := []KILSR10Seed{
		{ID: "1", Source: "random", Formula: "a", Score: 0, Family: "fam1"},
		{ID: "2", Source: "random", Formula: "b", Score: 0, Family: "fam1"},
		{ID: "3", Source: "random", Formula: "c", Score: 0, Family: "fam2"},
	}
	_, err := NewKILSR10Population(seeds, 3, 3)
	if err == nil || err.Error() != "insufficient family diversity" {
		t.Fatalf("expected diversity error, got %v", err)
	}
}

func TestKILSR10DuplicateFormula(t *testing.T) {
	seeds := []KILSR10Seed{
		{ID: "1", Source: "random", Formula: "a", Score: 0, Family: "fam1"},
		{ID: "2", Source: "random", Formula: "a", Score: 0, Family: "fam2"},
	}
	_, err := NewKILSR10Population(seeds, 2, 0)
	if err == nil || err.Error() != "duplicate formula detected" {
		t.Fatalf("expected duplicate formula error, got %v", err)
	}
}

func TestKILSR10MissingScore(t *testing.T) {
	seeds := []KILSR10Seed{
		{ID: "1", Source: "rl", Formula: "x", Score: 0, Family: "fam1"},
	}
	_, err := NewKILSR10Population(seeds, 1, 0)
	if err == nil || err.Error() != "learned seed score missing or zero" {
		t.Fatalf("expected missing score error, got %v", err)
	}
}

func TestKILSR10FixedSeedRejection(t *testing.T) {
	seeds := []KILSR10Seed{
		{ID: "1", Source: "random", Formula: "fixed_expr", Score: 0, Family: "fam1"},
	}
	_, err := NewKILSR10Population(seeds, 1, 0)
	if err == nil || err.Error() != "fixed seed formula rejected" {
		t.Fatalf("expected fixed seed rejection, got %v", err)
	}
}

func TestKILSR10SealedSourceRejection(t *testing.T) {
	seeds := []KILSR10Seed{
		{ID: "1", Source: "random", Formula: "sealed:expr", Score: 0, Family: "fam1"},
	}
	_, err := NewKILSR10Population(seeds, 1, 0)
	if err == nil || err.Error() != "sealed source seed rejected" {
		t.Fatalf("expected sealed source rejection, got %v", err)
	}
}

func TestKILSR10TieBreakerLexicographic(t *testing.T) {
	seeds := []KILSR10Seed{
		{ID: "1", Source: "random", Formula: "bexpr", Score: 10, Family: "fam1"},
		{ID: "2", Source: "random", Formula: "aexpr", Score: 10, Family: "fam2"},
	}
	pop, err := NewKILSR10Population(seeds, 1, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pop.Seeds[0].Formula != "aexpr" {
		t.Fatalf("expected aexpr due to tie breaker, got %s", pop.Seeds[0].Formula)
	}
}
