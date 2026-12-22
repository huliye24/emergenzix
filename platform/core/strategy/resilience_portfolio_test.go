package strategy

import "testing"

func TestResiliencePortfolioValidate(t *testing.T) {
	valid := ResiliencePortfolio{
		Parent:   ResiliencePortfolioSlot{ID: "parent", AttemptBudget: 1},
		Child:    ResiliencePortfolioSlot{ID: "child", AttemptBudget: 2},
		Archived: ResiliencePortfolioSlot{ID: "archived", AttemptBudget: 3},
		Novel:    ResiliencePortfolioSlot{ID: "novel", AttemptBudget: 4},
	}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid portfolio to pass validation: %v", err)
	}

	dup := ResiliencePortfolio{
		Parent:   ResiliencePortfolioSlot{ID: "dup", AttemptBudget: 1},
		Child:    ResiliencePortfolioSlot{ID: "dup", AttemptBudget: 2},
		Archived: ResiliencePortfolioSlot{ID: "arch", AttemptBudget: 3},
		Novel:    ResiliencePortfolioSlot{ID: "nov", AttemptBudget: 4},
	}
	if err := dup.Validate(); err == nil {
		t.Fatal("duplicate IDs should fail validation")
	}

	missing := ResiliencePortfolio{
		Parent:   ResiliencePortfolioSlot{ID: "", AttemptBudget: 1},
		Child:    ResiliencePortfolioSlot{ID: "child", AttemptBudget: 2},
		Archived: ResiliencePortfolioSlot{ID: "arch", AttemptBudget: 3},
		Novel:    ResiliencePortfolioSlot{ID: "nov", AttemptBudget: 4},
	}
	if err := missing.Validate(); err == nil {
		t.Fatal("missing ID should fail validation")
	}

	badBudget := ResiliencePortfolio{
		Parent:   ResiliencePortfolioSlot{ID: "parent", AttemptBudget: 0},
		Child:    ResiliencePortfolioSlot{ID: "child", AttemptBudget: 2},
		Archived: ResiliencePortfolioSlot{ID: "arch", AttemptBudget: 3},
		Novel:    ResiliencePortfolioSlot{ID: "nov", AttemptBudget: 4},
	}
	if err := badBudget.Validate(); err == nil {
		t.Fatal("non‑positive budget should fail validation")
	}
}

func TestResiliencePortfolioRestoreAndEqual(t *testing.T) {
	original := ResiliencePortfolio{
		Parent:   ResiliencePortfolioSlot{ID: "p", AttemptBudget: 1},
		Child:    ResiliencePortfolioSlot{ID: "c", AttemptBudget: 2},
		Archived: ResiliencePortfolioSlot{ID: "a", AttemptBudget: 3},
		Novel:    ResiliencePortfolioSlot{ID: "n", AttemptBudget: 4},
	}
	copy := original.Restore()
	if !copy.Equal(original) {
		t.Fatal("restored portfolio should be equal to original")
	}
	copy.Parent.ID = "x"
	if copy.Equal(original) {
		t.Fatal("modified copy should not be equal to original")
	}
}
