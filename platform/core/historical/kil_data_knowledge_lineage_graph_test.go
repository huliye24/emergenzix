package historical

import "testing"

// Helper to create assets with deterministic hash.
func kilda02MkAsset(id string, ctype string, content string) *KILDA02Asset {
	return &KILDA02Asset{ID: KILDA02AssetID(id), Type: ctype, Hash: KILDA02HashContent(content)}
}

func TestKILDA02DiamondReuse(t *testing.T) {
	g := NewKILDA02Graph()

	rawA := kilda02MkAsset("rawA", "raw", "dataA")
	rawB := kilda02MkAsset("rawB", "raw", "dataB")
	cleaned1 := kilda02MkAsset("cleaned1", "cleaned", "cleanA")
	cleaned2 := kilda02MkAsset("cleaned2", "cleaned", "cleanB")
	feature := kilda02MkAsset("feature", "feature", "feat")

	g.AddAsset(rawA)
	g.AddAsset(rawB)
	g.AddAsset(cleaned1)
	g.AddAsset(cleaned2)
	g.AddAsset(feature)

	g.AddEdge(&KILDA02Edge{Parent: rawA.ID, Child: cleaned1.ID, Transformation: "clean", InputHashes: []string{rawA.Hash}, OutputHash: cleaned1.Hash})
	g.AddEdge(&KILDA02Edge{Parent: rawB.ID, Child: cleaned2.ID, Transformation: "clean", InputHashes: []string{rawB.Hash}, OutputHash: cleaned2.Hash})
	// Feature derives from both cleaned assets.
	g.AddEdge(&KILDA02Edge{Parent: cleaned1.ID, Child: feature.ID, Transformation: "feature", InputHashes: []string{cleaned1.Hash}, OutputHash: feature.Hash})
	g.AddEdge(&KILDA02Edge{Parent: cleaned2.ID, Child: feature.ID, Transformation: "feature", InputHashes: []string{cleaned2.Hash}, OutputHash: feature.Hash})

	if err := g.Validate(); err != nil {
		t.Fatalf("validation failed: %v", err)
	}
}

func TestKILDA02MultipleSourceVersions(t *testing.T) {
	g := NewKILDA02Graph()
	rawV1 := kilda02MkAsset("rawV1", "raw", "dataV1")
	rawV2 := kilda02MkAsset("rawV2", "raw", "dataV1") // same content, same hash
	cleaned := kilda02MkAsset("cleaned", "cleaned", "clean")

	g.AddAsset(rawV1)
	g.AddAsset(rawV2)
	g.AddAsset(cleaned)

	g.AddEdge(&KILDA02Edge{Parent: rawV1.ID, Child: cleaned.ID, Transformation: "clean", InputHashes: []string{rawV1.Hash}, OutputHash: cleaned.Hash})
	g.AddEdge(&KILDA02Edge{Parent: rawV2.ID, Child: cleaned.ID, Transformation: "clean", InputHashes: []string{rawV2.Hash}, OutputHash: cleaned.Hash})

	if err := g.Validate(); err != nil {
		t.Fatalf("validation failed: %v", err)
	}
}

func TestKILDA02MissingParent(t *testing.T) {
	g := NewKILDA02Graph()
	cleaned := kilda02MkAsset("cleaned", "cleaned", "clean")
	g.AddAsset(cleaned)
	g.AddEdge(&KILDA02Edge{Parent: KILDA02AssetID("unknown"), Child: cleaned.ID, Transformation: "clean", InputHashes: []string{"dead"}, OutputHash: cleaned.Hash})
	if err := g.Validate(); err == nil {
		t.Fatalf("expected error for missing parent, got nil")
	}
}

func TestKILDA02CycleDetection(t *testing.T) {
	g := NewKILDA02Graph()
	a := kilda02MkAsset("A", "raw", "a")
	b := kilda02MkAsset("B", "cleaned", "b")
	c := kilda02MkAsset("C", "feature", "c")
	g.AddAsset(a)
	g.AddAsset(b)
	g.AddAsset(c)
	g.AddEdge(&KILDA02Edge{Parent: a.ID, Child: b.ID, Transformation: "clean", InputHashes: []string{a.Hash}, OutputHash: b.Hash})
	g.AddEdge(&KILDA02Edge{Parent: b.ID, Child: c.ID, Transformation: "feature", InputHashes: []string{b.Hash}, OutputHash: c.Hash})
	// Create cycle: c -> a
	g.AddEdge(&KILDA02Edge{Parent: c.ID, Child: a.ID, Transformation: "cycle", InputHashes: []string{c.Hash}, OutputHash: a.Hash})
	if err := g.Validate(); err == nil {
		t.Fatalf("expected cycle error, got nil")
	}
}

func TestKILDA02InconsistentHash(t *testing.T) {
	g := NewKILDA02Graph()
	raw := kilda02MkAsset("raw", "raw", "data")
	cleaned := kilda02MkAsset("cleaned", "cleaned", "clean")
	g.AddAsset(raw)
	g.AddAsset(cleaned)
	// Intentionally wrong output hash.
	g.AddEdge(&KILDA02Edge{Parent: raw.ID, Child: cleaned.ID, Transformation: "clean", InputHashes: []string{raw.Hash}, OutputHash: "wronghash"})
	if err := g.Validate(); err == nil {
		t.Fatalf("expected hash mismatch error, got nil")
	}
}
