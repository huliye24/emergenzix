package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestKILDA11PlanMultipleVolumes(t *testing.T) {
	planner := KILDA11Planner{VolumeCap: 1000, Overhead: 10}
	assets := []KILDA11Asset{{Name: "a", Size: 300, Hash: "hash1"}, {Name: "b", Size: 400, Hash: "hash2"}, {Name: "c", Size: 350, Hash: "hash3"}}
	m, err := planner.Plan(assets)
	if err != nil {
		t.Fatalf("plan failed: %v", err)
	}
	if len(m.Volumes) != 2 {
		t.Fatalf("expected 2 volumes, got %d", len(m.Volumes))
	}
	if len(m.Volumes[0].Chunks) != 2 {
		t.Fatalf("first volume should have 2 chunks, got %d", len(m.Volumes[0].Chunks))
	}
	if m.Volumes[0].BytesUsed != 300+10+400+10 {
		t.Fatalf("unexpected BytesUsed first vol: %d", m.Volumes[0].BytesUsed)
	}
	if m.Volumes[1].BytesUsed != 350+10 {
		t.Fatalf("unexpected BytesUsed second vol: %d", m.Volumes[1].BytesUsed)
	}
}

func TestKILDA11PlanOversizeAsset(t *testing.T) {
	planner := KILDA11Planner{VolumeCap: 500, Overhead: 10}
	assets := []KILDA11Asset{{Name: "big", Size: 600, Hash: "hashbig"}}
	_, err := planner.Plan(assets)
	if err != KILDA11ErrOversize {
		t.Fatalf("expected oversize error, got %v", err)
	}
}

func TestKILDA11PlanDuplicateAsset(t *testing.T) {
	planner := KILDA11Planner{VolumeCap: 1000, Overhead: 10}
	assets := []KILDA11Asset{{Name: "dup", Size: 100, Hash: "hash1"}, {Name: "dup", Size: 100, Hash: "hash1"}}
	_, err := planner.Plan(assets)
	if err != KILDA11ErrDuplicate {
		t.Fatalf("expected duplicate error, got %v", err)
	}
}

func TestKILDA11PlanOneByteOverflow(t *testing.T) {
	planner := KILDA11Planner{VolumeCap: 100, Overhead: 10}
	assets := []KILDA11Asset{{Name: "x", Size: 80, Hash: "ha"}, {Name: "y", Size: 20, Hash: "hb"}}
	m, err := planner.Plan(assets)
	if err != nil {
		t.Fatalf("plan failed: %v", err)
	}
	if len(m.Volumes) != 2 {
		t.Fatalf("expected 2 volumes due to overflow, got %d", len(m.Volumes))
	}
}

func TestKILDA11ManifestHash(t *testing.T) {
	planner := KILDA11Planner{VolumeCap: 1000, Overhead: 10}
	assets := []KILDA11Asset{{Name: "a", Size: 100, Hash: "h1"}, {Name: "b", Size: 200, Hash: "h2"}}
	m, err := planner.Plan(assets)
	if err != nil {
		t.Fatalf("plan failed: %v", err)
	}
	raw := []byte("h1h2")
	expected := sha256.Sum256(raw)
	if m.ManifestHash != hex.EncodeToString(expected[:]) {
		t.Fatalf("manifest hash mismatch: got %s want %s", m.ManifestHash, hex.EncodeToString(expected[:]))
	}
}
