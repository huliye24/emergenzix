package strategy

import (
	"testing"

	"github.com/huliye24/emergenzix/platform/core/domain"
)

type testStrategy struct {
	id      string
	version int
}

func (s testStrategy) ID() string   { return s.id }
func (s testStrategy) Version() int { return s.version }
func (s testStrategy) OnBar(Context, domain.Bar) []domain.Decision {
	return []domain.Decision{{Kind: domain.DecisionWait, Instrument: "BTCUSDT"}}
}

func TestRegistryRegisterResolveAndDuplicate(t *testing.T) {
	r := NewRegistry()
	s := testStrategy{id: "state64_ladder", version: 1}
	if err := r.Register(s); err != nil {
		t.Fatal(err)
	}
	got, ok := r.Resolve("state64_ladder", 1)
	if !ok || got.ID() != s.id || got.Version() != s.version {
		t.Fatalf("unexpected resolve: %v %v", got, ok)
	}
	if err := r.Register(s); err == nil {
		t.Fatal("duplicate strategy must fail")
	}
	if list := r.List(); len(list) != 1 || list[0].ID != s.id || list[0].Version != 1 {
		t.Fatalf("unexpected list: %+v", list)
	}
}

func TestRegistryRejectsInvalid(t *testing.T) {
	r := NewRegistry()
	for _, s := range []Strategy{nil, testStrategy{id: "", version: 1}, testStrategy{id: "x", version: 0}} {
		if err := r.Register(s); err == nil {
			t.Fatalf("expected invalid strategy rejection: %#v", s)
		}
	}
	if _, ok := r.Resolve("missing", 1); ok {
		t.Fatal("missing strategy must not resolve")
	}
}
