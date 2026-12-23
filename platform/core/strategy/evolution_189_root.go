package strategy

import "fmt"

// Evolution189Strategy represents a strategy with minimal attributes relevant for
// family registration.
// Fields marked with // restrict indicate they cannot be inherited by child
// strategies.
//
// Only a stub implementation is provided; the logic only serves to exercise
// the minimal checks described in the task.
//
// In a real system, these fields would be populated from persistence
// layers or domain objects.

type Evolution189Strategy struct {
	ID                 string
	Name               string
	ResearchMotivation string
	Performance        float64 // restrict: cannot be inherited
	Risk               float64 // restrict: cannot be inherited
	SampleOutOfSample  bool    // restrict: cannot be inherited
}

// Evolution189C1 is a thin wrapper that validates a family of strategies.
// The parent retains its identity; children must match the research
// motivation but must not carry over performance, risk, or sample‑out‑of‑sample
// status.
//
// It encapsulates a registration phase; success is indicated by a nil error.
//
// The implementation follows the simple isolation rules described in the task.

type Evolution189C1 struct {
	Parent   *Evolution189Strategy
	Children []*Evolution189Strategy
}

// Register validates the family.
func (e *Evolution189C1) Register() error {
	if e.Parent == nil {
		return fmt.Errorf("parent strategy is required")
	}
	for _, child := range e.Children {
		// child must inherit research motivation exactly
		if child.ResearchMotivation != e.Parent.ResearchMotivation {
			return fmt.Errorf("child %s: research motivation must match parent", child.ID)
		}
		// child cannot inherit performance, risk, or sample‐out‐of‐sample
		if child.Performance != 0 || child.Risk != 0 || child.SampleOutOfSample {
			return fmt.Errorf("child %s: cannot inherit restricted metrics", child.ID)
		}
	}
	return nil
}

// IsAllowedChild returns true if the child strategy passes the isolation
// constraints relative to the given parent. This helper is used in tests.
func IsAllowedChild(parent, child *Evolution189Strategy) bool {
	if parent == nil || child == nil {
		return false
	}
	if child.ResearchMotivation != parent.ResearchMotivation {
		return false
	}
	if child.Performance != 0 || child.Risk != 0 || child.SampleOutOfSample {
		return false
	}
	return true
}
