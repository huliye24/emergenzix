package strategy

import "testing"

func TestWorldManifestHashDeterministic(t *testing.T) {
	m1, err := NewWorldManifest("data1", "univ1", "2026-12-26T00:00Z", "1.0", "modelA", "10.0", "0.5", "0.1", "bench1", "scenario1", "seed1", "stream1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	h1, err := m1.Hash()
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}
	m2, err := NewWorldManifest("data1", "univ1", "2026-12-26T00:00Z", "1.0", "modelA", "10.0", "0.5", "0.1", "bench1", "scenario1", "seed1", "stream1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	h2, err := m2.Hash()
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}
	if h1 != h2 {
		t.Fatalf("hashes differ: %s != %s", h1, h2)
	}
}

func TestWorldManifestHashChangeOnCost(t *testing.T) {
	base, _ := NewWorldManifest("data1", "univ1", "2026-12-26T00:00Z", "1.0", "modelA", "10.0", "0.5", "0.1", "bench1", "scenario1", "seed1", "stream1")
	hBase, _ := base.Hash()

	mod, _ := NewWorldManifest("data1", "univ1", "2026-12-26T00:00Z", "2.0", "modelA", "10.0", "0.5", "0.1", "bench1", "scenario1", "seed1", "stream1")
	hMod, _ := mod.Hash()
	if hBase == hMod {
		t.Fatalf("hash should change when cost changes")
	}
}

func TestWorldManifestValidateMissing(t *testing.T) {
	_, err := NewWorldManifest("", "univ1", "2026-12-26T00:00Z", "1.0", "modelA", "10.0", "0.5", "0.1", "bench1", "scenario1", "seed1", "stream1")
	if err == nil {
		t.Fatalf("expected error for missing DataID")
	}
}
