package strategy

import "testing"

func TestKRAC145KraClassicC145(t *testing.T) {
	reg := KRAC145NewKraClassicC145()
	if len(reg.sources) != 0 {
		t.Fatalf("empty registry expected, got %d", len(reg.sources))
	}

	src := KRAC145Source{ID: "01", Name: "Video A", Description: "First method"}
	if err := reg.RegisterSource(src); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// duplicate should error
	if err := reg.RegisterSource(src); err == nil {
		t.Fatalf("expected duplicate error")
	}

	// empty ID error
	if err := reg.RegisterSource(KRAC145Source{ID: "", Name: "Empty"}); err == nil {
		t.Fatalf("expected error for empty ID")
	}

	got, ok := reg.GetSource("01")
	if !ok {
		t.Fatalf("expected source 01 to exist")
	}
	if got.Name != src.Name || got.Description != src.Description {
		t.Fatalf("source data mismatch")
	}

	if _, ok := reg.GetSource("99"); ok {
		t.Fatalf("source 99 should not exist")
	}
}
