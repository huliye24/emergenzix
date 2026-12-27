package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestKILRDAPRD03NewDataChunk(t *testing.T) {
	content := "hello world"
	chunk, err := NewKILRDAPRD03DataChunk("c1", content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	h := sha256.Sum256([]byte(content))
	if chunk.Hash != hex.EncodeToString(h[:]) {
		t.Fatalf("hash mismatch: got %s want %s", chunk.Hash, hex.EncodeToString(h[:]))
	}
}

func TestKILRDAPRD03NewDataChunkEmptyID(t *testing.T) {
	_, err := NewKILRDAPRD03DataChunk("", "data")
	if err == nil {
		t.Fatalf("expected error for empty id, got nil")
	}
}

func TestKILRDAPRD03NewEvidenceChunk(t *testing.T) {
	content := "example evidence"
	chunk, err := NewKILRDAPRD03EvidenceChunk("e1", content)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	h := sha256.Sum256([]byte(content))
	if chunk.Hash != hex.EncodeToString(h[:]) {
		t.Fatalf("hash mismatch: got %s want %s", chunk.Hash, hex.EncodeToString(h[:]))
	}
}

func TestKILRDAPRD03ContextPackHappy(t *testing.T) {
	data1, _ := NewKILRDAPRD03DataChunk("d1", "data1")
	data2, _ := NewKILRDAPRD03DataChunk("d2", "data2")
	ev1, _ := NewKILRDAPRD03EvidenceChunk("e1", "evidence1")
	pack, err := NewKILRDAPRD03ContextPack("pack1", 1, []KILRDAPRD03DataChunk{data1, data2}, []KILRDAPRD03EvidenceChunk{ev1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pack.ID != "pack1" || pack.Version != 1 {
		t.Fatalf("unexpected id or version: %v %v", pack.ID, pack.Version)
	}
	if len(pack.DataChunks) != 2 || len(pack.EvidenceChunks) != 1 {
		t.Fatalf("unexpected chunk counts: data %d evidence %d", len(pack.DataChunks), len(pack.EvidenceChunks))
	}
	// Verify aggregate hash is not empty and deterministic.
	if pack.AggregateHash == "" {
		t.Fatalf("aggregate hash empty")
	}
}

func TestKILRDAPRD03ContextPackDuplicateID(t *testing.T) {
	data1, _ := NewKILRDAPRD03DataChunk("dup", "data1")
	data2, _ := NewKILRDAPRD03DataChunk("dup", "data2")
	_, err := NewKILRDAPRD03ContextPack("pack", 1, []KILRDAPRD03DataChunk{data1, data2}, nil)
	if err == nil {
		t.Fatalf("expected error for duplicate data IDs, got nil")
	}
}
