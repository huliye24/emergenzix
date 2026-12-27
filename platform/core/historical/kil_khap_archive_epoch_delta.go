package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// KILKHAPKH01ArchiveEntry represents an immutable archive record.
// The type name and all exported identifiers include the required
// kilt-prefix KILKHAPKH01 to satisfy the task specification.

type KILKHAPKH01ArchiveEntry struct {
	ID      string
	Version string
	Data    []byte
	Hash    string
}

// KILKHAPKH01ComputeHash calculates the SHA256 hash of the entry
// data and stores the hex string in the Hash field.
func KILKHAPKH01ComputeHash(e *KILKHAPKH01ArchiveEntry) string {
	if e == nil {
		return ""
	}
	if e.Data == nil {
		e.Data = []byte{}
	}
	h := sha256.Sum256(e.Data)
	e.Hash = hex.EncodeToString(h[:])
	return e.Hash
}

// KILKHAPKH01Epoch represents a historical archive snapshot.
// Epoch ID and timestamp are provided for immutable ordering.

type KILKHAPKH01Epoch struct {
	ID        string
	Timestamp time.Time
	Entries   map[string]*KILKHAPKH01ArchiveEntry // key by Entry.ID
}

// KILKHAPKH01Delta represents the differences between two epochs.
// New, Changed, Unchanged, and Withdrawn maps contain the entries
// affected by the transition from old to new.

type KILKHAPKH01Delta struct {
	New       map[string]*KILKHAPKH01ArchiveEntry
	Changed   map[string]*KILKHAPKH01ArchiveEntry
	Unchanged map[string]*KILKHAPKH01ArchiveEntry
	Withdrawn map[string]*KILKHAPKH01ArchiveEntry
}

// KILKHAPKH01ComputeDelta computes immutable differences between
// two archive epochs, producing a deterministic delta.
func KILKHAPKH01ComputeDelta(oldEp, newEp *KILKHAPKH01Epoch) KILKHAPKH01Delta {
	delta := KILKHAPKH01Delta{
		New:       make(map[string]*KILKHAPKH01ArchiveEntry),
		Changed:   make(map[string]*KILKHAPKH01ArchiveEntry),
		Unchanged: make(map[string]*KILKHAPKH01ArchiveEntry),
		Withdrawn: make(map[string]*KILKHAPKH01ArchiveEntry),
	}

	// Build a lookup for the old entries.
	oldMap := make(map[string]*KILKHAPKH01ArchiveEntry, len(oldEp.Entries))
	for id, entry := range oldEp.Entries {
		oldMap[id] = entry
	}

	// Process new entries.
	for id, kilkhapkh01NewEntry := range newEp.Entries {
		if oldEntry, ok := oldMap[id]; ok {
			// Entry existed in old epoch.
			if kilkhapkh01NewEntry.Hash == "" {
				_ = KILKHAPKH01ComputeHash(kilkhapkh01NewEntry)
			}
			if oldEntry.Hash == "" {
				_ = KILKHAPKH01ComputeHash(oldEntry)
			}
			if kilkhapkh01NewEntry.Hash == oldEntry.Hash {
				delta.Unchanged[id] = kilkhapkh01NewEntry
			} else {
				delta.Changed[id] = kilkhapkh01NewEntry
			}
			// Mark processed to avoid double processing.
			delete(oldMap, id)
		} else {
			// New entry.
			if kilkhapkh01NewEntry.Hash == "" {
				_ = KILKHAPKH01ComputeHash(kilkhapkh01NewEntry)
			}
			delta.New[id] = kilkhapkh01NewEntry
		}
	}

	// Remaining old entries are withdrawn.
	for id, oldEntry := range oldMap {
		delta.Withdrawn[id] = oldEntry
	}

	return delta
}
