package strategy

import "testing"

func TestKRAC142ClassicC142Registration(t *testing.T) {
	reg := NewRegistry()
	strat := &KRAC142ClassicC142{}
	if err := reg.Register(strat); err != nil {
		t.Fatalf("registration failed: %v", err)
	}
	if _, ok := reg.Resolve("c142", 1); !ok {
		t.Fatalf("strategy not resolvable after registration")
	}

	// duplicate registration should error
	if err := reg.Register(strat); err == nil {
		t.Fatalf("duplicate registration did not error")
	}
}
