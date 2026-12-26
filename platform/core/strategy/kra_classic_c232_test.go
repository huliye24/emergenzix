package strategy

import (
	"github.com/huliye24/emergenzix/platform/core/domain"
	"testing"
)

// testC232 is a simple Strategy implementation used for unit tests.
type testC232 struct{}

func (s testC232) ID() string                                  { return "c232" }
func (s testC232) Version() int                                { return 1 }
func (s testC232) OnBar(Context, domain.Bar) []domain.Decision { return nil }

func TestC232StrategyRegistry(t *testing.T) {
	r := NewRegistry()
	s := testC232{}
	if err := r.Register(s); err != nil {
		t.Fatalf("register failed: %v", err)
	}
	got, ok := r.Resolve("c232", 1)
	if !ok || got.ID() != "c232" || got.Version() != 1 {
		t.Fatalf("unexpected resolve: %v %v", got, ok)
	}
	// Duplicate registration should fail
	if err := r.Register(s); err == nil {
		t.Fatalf("duplicate strategy must fail")
	}
	if list := r.List(); len(list) != 1 || list[0].ID != "c232" || list[0].Version != 1 {
		t.Fatalf("unexpected list: %+v", list)
	}
}
