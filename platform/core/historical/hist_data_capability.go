package historical

import (
	"fmt"
	"strings"
)

// Coverage represents an entry in the readonly coverage list.
// It contains meta information that must be verified before a historical replay
// can be accepted.
// The fields are intentionally simple to keep the implementation unit‑testable
// without external dependencies.
type Coverage struct {
	// Identification fields.
	Venue    string
	Contract string
	Cycle    string
	Period   string
	// Flags.
	Preheat bool
	// Source of the data (e.g., "Historical", "RawOrderBook")
	Source string
	// Size of the data in bytes.
	Bytes int
	// A simple hash representation; in real code this would be a cryptographic
	// hash but for the unit tests we use the hex representation of the Bytes
	// value.
	Hash string
	// Supports indicates whether the combination is explicitly supported for
	// non‑4h/1D period/cycle pairs.
	Supports bool
}

// ValidateCoverage checks a slice of Coverage for compliance with the
// historic replay contract. It returns a slice of errors, one per violation.
// The caller should consider the data covered if the returned slice is empty.
func ValidateCoverage(entries []Coverage) []error {
	var errs []error
	for _, e := range entries {
		// 1. Period must be "Daily" or the replay will miss daily lines.
		if e.Period != "Daily" {
			errs = append(errs, fmt.Errorf("%s:%s missing daily line (period %s)", e.Venue, e.Contract, e.Period))
		}
		// 2. Preheat zone must be present.
		if !e.Preheat {
			errs = append(errs, fmt.Errorf("%s:%s missing preheat zone", e.Venue, e.Contract))
		}
		// 3. Only 4h + Daily period/cycle pairs are supported unless Supports is true.
		if e.Period == "Daily" && e.Cycle != "4h" && !e.Supports {
			errs = append(errs, fmt.Errorf("%s:%s unsupported cycle/period: %s/%s", e.Venue, e.Contract, e.Cycle, e.Period))
		}
		// 4. No raw order book data for State64 contracts.
		if strings.Contains(e.Contract, "State64") && strings.Contains(strings.ToLower(e.Source), "raw") {
			errs = append(errs, fmt.Errorf("%s:%s raw order book not supported for State64 contract", e.Venue, e.Contract))
		}
		// 5. Hash must match the bytes value (hash is hex of bytes for simplicity).
		expected := fmt.Sprintf("%x", e.Bytes)
		if e.Hash != expected {
			errs = append(errs, fmt.Errorf("%s:%s hash mismatch (expected %s got %s)", e.Venue, e.Contract, expected, e.Hash))
		}
		// 6. OHLC source does not support precise trade sequencing.
		if strings.Contains(e.Source, "OHLC") {
			errs = append(errs, fmt.Errorf("%s:%s OHLC source not support precise trade sequence", e.Venue, e.Contract))
		}
	}
	return errs
}
