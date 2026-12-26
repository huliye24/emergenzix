package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

// testStrategyC240 is a helper to create strategies for testing.
type testStrategyC240 struct {
	id      string
	version int
}

func (s testStrategyC240) ID() string                                  { return s.id }
func (s testStrategyC240) Version() int                                { return s.version }
func (s testStrategyC240) OnBar(Context, domain.Bar) []domain.Decision { return nil }

func TestC240StrategyRegistration(t *testing.T) {
	r := NewRegistry()
	s := C240Strategy{}
	if err := r.Register(s); err != nil {
		t.Fatal(err)
	}
	got, ok := r.Resolve("C240", 1)
	if !ok || got.ID() != s.ID() || got.Version() != s.Version() {
		t.Fatalf("unexpected resolve: %+v %v", got, ok)
	}
	// duplicate should fail
	if err := r.Register(s); err == nil {
		t.Fatal("duplicate strategy should reject")
	}
}

func TestC240StrategyInvalid(t *testing.T) {
	r := NewRegistry()
	// nil strategy
	if err := r.Register(nil); err == nil {
		t.Fatal("nil strategy should be rejected")
	}
	// empty ID
	bad1 := testStrategyC240{id: "", version: 1}
	if err := r.Register(bad1); err == nil {
		t.Fatal("strategy with empty ID should be rejected")
	}
	// zero version
	bad2 := testStrategyC240{id: "C240", version: 0}
	if err := r.Register(bad2); err == nil {
		t.Fatal("strategy with zero version should be rejected")
	}
}

func TestC240StrategyOnBar(t *testing.T) {
	s := C240Strategy{}
	decisions := s.OnBar(Context{}, domain.Bar{})
	if len(decisions) == 0 || decisions[0].Kind != domain.DecisionWait {
		t.Fatalf("expected wait decision, got %v", decisions)
	}
}
