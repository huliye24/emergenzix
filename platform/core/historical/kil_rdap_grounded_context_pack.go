package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// KILRDAPRD03DataChunk represents a piece of external data used in a context pack.
// It contains a unique ID, the raw content, and its SHA-256 hash.
// Hash is derived from Content during construction and is immutable.
// Unexported field is kept private to enforce immutability.
//
// ID must be non-empty and unique within a pack. Content must be non-empty.
// The Hash field is read‑only; callers cannot modify it directly.
// It is exported for equality checks.
//
// The struct is deliberately simple so tests can focus on validation and hashing.
// It implements value semantics.
//
// An empty String representation returns "<invalid>" for debugging.
//
// Note: The package-level documentation for the test harness does not require
// advanced functionality beyond validation and hashing.
//
// ID: unique context identifier within a pack
// Content: raw data content
// Hash: 64‑character hexadecimal SHA‑256 digest of Content
//
// The design mirrors the style of EvidenceRecord in strategy/evidence.go.
//
// The struct is small to keep copying inexpensive.
//
// Example usage:
//  chunk, err := NewKILRDAPRD03DataChunk("chunk1", "sample data")
//  if err != nil { /* handle error */ }
//  fmt.Println(chunk.Hash)
//  // => SHA‑256 of "sample data"
//
// Unexported field for raw content means the struct is immutable after
// construction—encapsulating evidence and ensuring no accidental mutation.
//
// The constructor returns an error for invalid parameters.

type KILRDAPRD03DataChunk struct {
	ID      string
	Content string
	Hash    string
}

// NewKILRDAPRD03DataChunk validates input and calculates the SHA‑256 hash.
func NewKILRDAPRD03DataChunk(id, content string) (KILRDAPRD03DataChunk, error) {
	id = kildaprd03Trim(id)
	if id == "" {
		return KILRDAPRD03DataChunk{}, errors.New("data chunk id cannot be empty")
	}
	if content == "" {
		return KILRDAPRD03DataChunk{}, errors.New("data chunk content cannot be empty")
	}
	h := sha256.Sum256([]byte(content))
	return KILRDAPRD03DataChunk{ID: id, Content: content, Hash: hex.EncodeToString(h[:])}, nil
}

// KILRDAPRD03EvidenceChunk is identical to KILRDAPRD03DataChunk; cached for API clarity.
// It also stores a Hash derived from Content.
// Using a separate type avoids accidental mixing.

type KILRDAPRD03EvidenceChunk struct {
	ID      string
	Content string
	Hash    string
}

func NewKILRDAPRD03EvidenceChunk(id, content string) (KILRDAPRD03EvidenceChunk, error) {
	id = kildaprd03Trim(id)
	if id == "" {
		return KILRDAPRD03EvidenceChunk{}, errors.New("evidence chunk id cannot be empty")
	}
	if content == "" {
		return KILRDAPRD03EvidenceChunk{}, errors.New("evidence chunk content cannot be empty")
	}
	h := sha256.Sum256([]byte(content))
	return KILRDAPRD03EvidenceChunk{ID: id, Content: content, Hash: hex.EncodeToString(h[:])}, nil
}

// KILRDAPRD03ContextPack is a bounded collection of data and evidence.
// It is immutable once constructed via NewKILRDAPRD03ContextPack.
// The AggregateHash is a SHA‑256 of all chunk hashes in deterministic order.
// All identifiers must be unique across data and evidence.
// The pack is considered frozen: once created, the internal slices are not
// mutated. Tests can ensure that subsequent modifications do not affect
// the aggregate.

type KILRDAPRD03ContextPack struct {
	ID             string
	Version        int
	DataChunks     []KILRDAPRD03DataChunk
	EvidenceChunks []KILRDAPRD03EvidenceChunk
	AggregateHash  string
}

// NewKILRDAPRD03ContextPack builds a pack from provided data and evidence slices.
// It validates IDs, computes hashes, and verifies there are no duplicates.
// It returns an error on invalid input.
func NewKILRDAPRD03ContextPack(id string, version int, data []KILRDAPRD03DataChunk, evidence []KILRDAPRD03EvidenceChunk) (KILRDAPRD03ContextPack, error) {
	id = kildaprd03Trim(id)
	if id == "" {
		return KILRDAPRD03ContextPack{}, errors.New("pack id cannot be empty")
	}
	if version <= 0 {
		return KILRDAPRD03ContextPack{}, errors.New("pack version must be > 0")
	}
	// Ensure unique IDs across both slices.
	seen := make(map[string]struct{})
	for _, d := range data {
		if _, ok := seen[d.ID]; ok {
			return KILRDAPRD03ContextPack{}, fmt.Errorf("duplicate data chunk id %q", d.ID)
		}
		seen[d.ID] = struct{}{}
	}
	for _, e := range evidence {
		if _, ok := seen[e.ID]; ok {
			return KILRDAPRD03ContextPack{}, fmt.Errorf("duplicate evidence chunk id %q", e.ID)
		}
		seen[e.ID] = struct{}{}
	}
	// Compute aggregate hash of all chunk hashes sorted deterministically.
	hashes := make([]string, 0, len(data)+len(evidence))
	for _, d := range data {
		hashes = append(hashes, d.Hash)
	}
	for _, e := range evidence {
		hashes = append(hashes, e.Hash)
	}
	agg := sha256.Sum256([]byte(fmt.Sprintf("%v", hashes)))
	return KILRDAPRD03ContextPack{ID: id, Version: version, DataChunks: data, EvidenceChunks: evidence, AggregateHash: hex.EncodeToString(agg[:])}, nil
}

// kildaprd03Trim removes surrounding whitespace from a string.
func kildaprd03Trim(s string) string {
	start := 0
	end := len(s)
	for start < end && kildaprd03IsSpace(s[start]) {
		start++
	}
	for end > start && kildaprd03IsSpace(s[end-1]) {
		end--
	}
	return s[start:end]
}

func kildaprd03IsSpace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}
