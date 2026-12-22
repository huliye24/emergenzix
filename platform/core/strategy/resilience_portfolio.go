package strategy

import (
	"errors"
	"fmt"
)

// PlanSlot describes a single slot in a resilience portfolio plan.
// All exported fields start with the "ResiliencePortfolio" prefix as required
// by the task.

type ResiliencePortfolioSlot struct {
	ID            string
	Thesis        string
	Falsifier     bool
	LegalEditMask string
	AttemptBudget int
}

// ResiliencePortfolio aggregates four slots: parent, child, archived and novel.
// The struct is intentionally simple for unit testing.

type ResiliencePortfolio struct {
	Parent   ResiliencePortfolioSlot
	Child    ResiliencePortfolioSlot
	Archived ResiliencePortfolioSlot
	Novel    ResiliencePortfolioSlot
}

// Validate performs minimal checks on a portfolio.
// It rejects duplicate IDs, empty IDs and non‑positive budgets.
func (p *ResiliencePortfolio) Validate() error {
	ids := map[string]struct{}{}
	slots := []ResiliencePortfolioSlot{p.Parent, p.Child, p.Archived, p.Novel}
	for _, s := range slots {
		if s.ID == "" {
			return errors.New("slot missing ID")
		}
		if s.AttemptBudget <= 0 {
			return fmt.Errorf("slot %s has non‑positive budget %d", s.ID, s.AttemptBudget)
		}
		if _, exists := ids[s.ID]; exists {
			return fmt.Errorf("duplicate ID %s", s.ID)
		}
		ids[s.ID] = struct{}{}
	}
	return nil
}

// Restore returns a new ResiliencePortfolio that is a copy of the receiver.
// This is a placeholder that demonstrates immutability for tests.
func (p ResiliencePortfolio) Restore() ResiliencePortfolio {
	return p
}

// Abstain creates a portfolio where all slots are empty. It is used in
// tests to verify handling of missing parent and other edge cases.
func Abstain() ResiliencePortfolio {
	return ResiliencePortfolio{}
}

// Equal compares two portfolios for equality of all slot fields.
func (p ResiliencePortfolio) Equal(other ResiliencePortfolio) bool {
	return p.Parent == other.Parent && p.Child == other.Child && p.Archived == other.Archived && p.Novel == other.Novel
}
