package historical

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

// KHSExUniverseInstrument represents a single asset/contract entry
// in the frozen universe snapshot.
//
// Only immutable metadata that is safe for distribution is stored.
// The struct is deliberately minimal to avoid leaking runtime state.
//
// NOTE: All string fields are expected to be non‑empty; an invalid value
// results in an error from NewKHSExUniverse.

type KHSExUniverseInstrument struct {
	Venue              string
	Asset              string
	Contract           string
	SettlementCurrency string
	Listing            time.Time
	Delisting          *time.Time // nil for perpetual listings
	Metadata           map[string]string
	State              string // e.g. "active", "eligible", "missing"
}

// CanonicalID generates a unique identifier for an instrument.
func (i KHSExUniverseInstrument) CanonicalID() string {
	return fmt.Sprintf("%s:%s:%s", i.Venue, i.Asset, i.Contract)
}

// KHSExUniverseSnapshot is the top‑level snapshot containing a collection
// of instruments and a deterministic hash of that collection.
// The hash is calculated over a canonical JSON representation so that
// re‑ordering of instruments does not affect the value.
//
// Users are expected to create the snapshot by calling NewKHSExUniverse.

type KHSExUniverseSnapshot struct {
	CreatedAt   time.Time
	Instruments []KHSExUniverseInstrument
	Count       int
	Hash        string
}

// instrumentSorter orders instruments by Venue, Asset, Contract.
// This guarantees a stable canonical order for hashing purposes.
func instrumentSorter(instruments []KHSExUniverseInstrument) {
	sort.Slice(instruments, func(i, j int) bool {
		if instruments[i].Venue != instruments[j].Venue {
			return instruments[i].Venue < instruments[j].Venue
		}
		if instruments[i].Asset != instruments[j].Asset {
			return instruments[i].Asset < instruments[j].Asset
		}
		return instruments[i].Contract < instruments[j].Contract
	})
}

// NewKHSExUniverse constructs a snapshot from a list of instruments.
// It validates minimal fields, canonicalises ordering, and calculates the hash.
func NewKHSExUniverse(instruments []KHSExUniverseInstrument) (*KHSExUniverseSnapshot, error) {
	// Validate mandatory fields.
	for idx, i := range instruments {
		if i.Venue == "" || i.Asset == "" || i.Contract == "" || i.State == "" {
			return nil, fmt.Errorf("instrument at index %d missing required fields", idx)
		}
	}

	// Canonicalise ordering for deterministic hash.
	canonical := make([]KHSExUniverseInstrument, len(instruments))
	copy(canonical, instruments)
	instrumentSorter(canonical)

	// Compute hash of JSON representation.
	payload, err := json.Marshal(canonical)
	if err != nil {
		return nil, err
	}
	h := sha256.Sum256(payload)
	hash := fmt.Sprintf("%x", h[:])

	return &KHSExUniverseSnapshot{
		CreatedAt:   time.Now().UTC(),
		Instruments: canonical,
		Count:       len(canonical),
		Hash:        hash,
	}, nil
}

// CompareHash compares the snapshot's hash with an expected value.
func (s *KHSExUniverseSnapshot) CompareHash(expected string) bool {
	return s.Hash == expected
}

// InstrumentByID finds an instrument by its canonical ID.
func (s *KHSExUniverseSnapshot) InstrumentByID(id string) (*KHSExUniverseInstrument, bool) {
	for _, i := range s.Instruments {
		if i.CanonicalID() == id {
			return &i, true
		}
	}
	return nil, false
}
