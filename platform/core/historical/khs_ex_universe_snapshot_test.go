package historical

import (
	"testing"
)

func TestNewKHSExUniverse_DuplicateContracts(t *testing.T) {
	insts := []KHSExUniverseInstrument{
		{Venue: "NYSE", Asset: "BTC", Contract: "PERPETUAL", State: "active"},
		{Venue: "NYMEX", Asset: "BTC", Contract: "FUTURE", State: "active"},
	}

	snap, err := NewKHSExUniverse(insts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snap.Count != 2 {
		t.Fatalf("expected count 2, got %d", snap.Count)
	}

	if snap.Hash == "" {
		t.Fatal("hash should not be empty")
	}
}

func TestKHSExUniverse_HashStabilityAcrossOrder(t *testing.T) {
	inst1 := KHSExUniverseInstrument{Venue: "NYSE", Asset: "BTC", Contract: "PERPETUAL", State: "active"}
	inst2 := KHSExUniverseInstrument{Venue: "NYSE", Asset: "ETH", Contract: "PERPETUAL", State: "active"}

	ordered := []KHSExUniverseInstrument{inst1, inst2}
	shuffled := []KHSExUniverseInstrument{inst2, inst1}

	// Use ordered list to create snapshot
	snap1, err1 := NewKHSExUniverse(ordered)
	if err1 != nil {
		t.Fatalf("unexpected error: %v", err1)
	}

	// Use shuffled list to create snapshot
	snap2, err2 := NewKHSExUniverse(shuffled)
	if err2 != nil {
		t.Fatalf("unexpected error: %v", err2)
	}

	if snap1.Hash != snap2.Hash {
		t.Fatalf("hashes differ for equal data: %s vs %s", snap1.Hash, snap2.Hash)
	}
}

func TestKHSExUniverse_NilMetadata(t *testing.T) {
	inst := KHSExUniverseInstrument{Venue: "NASDAQ", Asset: "BTC", Contract: "PERPETUAL", State: "active"}
	_, err := NewKHSExUniverse([]KHSExUniverseInstrument{inst})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestKHSExUniverse_InvalidFields(t *testing.T) {
	inst := KHSExUniverseInstrument{Venue: "", Asset: "BTC", Contract: "PERPETUAL", State: "active"}
	_, err := NewKHSExUniverse([]KHSExUniverseInstrument{inst})
	if err == nil {
		t.Fatal("expected error for missing venue, got none")
	}
}
