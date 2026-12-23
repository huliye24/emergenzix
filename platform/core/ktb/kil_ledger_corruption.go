package ktb

import (
	"fmt"
	"strings"
)

// Entry represents a single ledger transaction entry.
// ID is a unique identifier for a logical transaction.
// Amount is positive for buy, negative for sell.
// Direction is "BUY" or "SELL".
// Asset is the traded asset.
// FeeAsset and Fee denote the fee applied.
// For simplicity we treat Amount and Fee as float64.
// In a real system these would be big.Int or custom types.
// This file intentionally keeps the implementation minimal.

type Entry struct {
	ID        string
	Amount    float64
	Direction string
	Asset     string
	FeeAsset  string
	Fee       float64
}

// Ledger holds a slice of Entries.
// The struct is deliberately simple.

type Ledger struct {
	Entries []Entry
}

// ValidateLedger checks for common corruption patterns defined for the task.
// It returns nil if the ledger is considered valid, otherwise the first error found.
func ValidateLedger(l Ledger) error {
	idCount := make(map[string]int)
	netAmount := 0.0
	for _, e := range l.Entries {
		idCount[e.ID]++
		if e.Direction == "BUY" {
			netAmount += e.Amount
		} else if e.Direction == "SELL" {
			netAmount -= e.Amount
		} else {
			return fmt.Errorf("unknown direction %s", e.Direction)
		}
		if strings.ToLower(e.FeeAsset) != strings.ToLower(e.Asset) {
			return fmt.Errorf("fee asset %s does not match asset %s for entry %s", e.FeeAsset, e.Asset, e.ID)
		}
	}
	// Check duplicates
	for id, cnt := range idCount {
		if cnt > 1 {
			return fmt.Errorf("duplicate entry ID %s", id)
		}
	}
	// Check net amount zero (balanced ledger)
	if netAmount != 0 {
		return fmt.Errorf("net amount %f is not zero", netAmount)
	}
	return nil
}

// Helper functions to create test ledgers and corruptions.

// NewLedger creates a ledger from entries.
func NewLedger(entries ...Entry) Ledger {
	return Ledger{Entries: entries}
}

// CorruptDuplicate creates a ledger with a duplicate entry.
func CorruptDuplicate(l Ledger, dupEntry Entry) Ledger {
	out := NewLedger(append(append([]Entry{}, l.Entries...), dupEntry)...)
	return out
}

// CorruptDirectionFlip flips the direction of an entry identified by ID.
func CorruptDirectionFlip(l Ledger, id string) Ledger {
	l = NewLedger(append([]Entry{}, l.Entries...)...)
	for i, e := range l.Entries {
		if e.ID == id {
			if e.Direction == "BUY" {
				l.Entries[i].Direction = "SELL"
			} else {
				l.Entries[i].Direction = "BUY"
			}
		}
	}
	return l
}

// CorruptMissingPart removes an entry to create non-zero net amount.
func CorruptMissingPart(l Ledger, removeID string) Ledger {
	newEntries := []Entry{}
	for _, e := range l.Entries {
		if e.ID != removeID {
			newEntries = append(newEntries, e)
		}
	}
	l.Entries = newEntries
	return l
}

// CorruptCrossAsset changes fee asset to mismatch the asset.
func CorruptCrossAsset(l Ledger, id string, badFeeAsset string) Ledger {
	l = NewLedger(append([]Entry{}, l.Entries...)...)
	for i, e := range l.Entries {
		if e.ID == id {
			l.Entries[i].FeeAsset = badFeeAsset
		}
	}
	return l
}
