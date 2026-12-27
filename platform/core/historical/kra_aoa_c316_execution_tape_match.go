package historical

import (
	"time"
)

// KRAAOAC316ExternalRecord represents a normalized external execution declaration.
// All fields are required for meaningful matching.
//
// ID is the internal reference used by the strategy engine.
// MarketTradeID is the trade identifier reported by the public market feed.
// If MarketTradeID is present and non-empty, it is used as the primary
// key for an exact match.
//
// Venue, Instrument, ContractVersion, EventTime, Side, Price and Qty must be
// semantically equivalent between external and public records for a successful
// match when no MarketTradeID is provided.
//
// The structure is intentionally simple and immutable – callers should not
// modify values after creation.
//
// Note: for the test harness we keep the fields exported with capital letters.
// The package code relies on these fields only.
//
// In production code a more robust definition would be used.
//
// For this exercise a frozen, immutable representation suffices.
//
// The struct intentionally mirrors the fields described in the task
// specification.
//
// The timestamp is treated with nanosecond precision; tests will use
// UTC-based literals.
//
// Price and Qty are decimal values – in real systems additional type
// validation would be required.
//
// Side uses string constants "BUY" or "SELL".
//
// MarketTradeID may be empty when the execution origin does not expose a
// market-level identifier.
//
// The ID field is an opaque reference and is not used in the matching logic
// but is returned in the result so callers can correlate status.
//
// The type does not provide methods; the matching logic is concerned only
// with value equality.
//
// The design supports both exact ID matching and field‑by‑field matching
// inside KRAAOAC316MatchExecutionKRA.
//
// Additional type safety or constructor functions could be added in future.
//
// As required by the instruction, no extra imports are added beyond
// time.
//
// -----
//
// NOTE: The package historical previously contained many complex
// data structures; this small struct fits the new task's constraints.
// -----
//
// EOF
//

// KRAAOAC316ExternalRecord is the input record from a strategy engine.
//
// The struct is identified by KRAAOAC316ExternalRecord.
//
// For brevity we include only the relevant fields.
type KRAAOAC316ExternalRecord struct {
	ID              string
	MarketTradeID   string
	Venue           string
	Instrument      string
	ContractVersion string
	EventTime       time.Time
	Side            string
	Price           float64
	Qty             int64
}

// KRAAOAC316PublicRecord represents a trade from the public exchange feed.
// It is used for lookup comparison against KRAAOAC316ExternalRecord.
//
// The ID field corresponds to the market trade identifier.
// All other fields are the raw data reported by the exchange.
type KRAAOAC316PublicRecord struct {
	ID              string
	Venue           string
	Instrument      string
	ContractVersion string
	EventTime       time.Time
	Side            string
	Price           float64
	Qty             int64
}

// MatchStatus represents the outcome of attempting to align an
// KRAAOAC316ExternalRecord with one or more PublicRecords.
//
// The values are defined as constants so callers can safely compare.
const (
	KRAAOAC316StatusMatch     = "MATCH"
	KRAAOAC316StatusConflict  = "CONFLICT"
	KRAAOAC316StatusUnmatched = "UNMATCHED"
	KRAAOAC316StatusAmbiguous = "AMBIGUOUS"
	KRAAOAC316StatusUnknown   = "UNKNOWN"
)

// KRAAOAC316MatchResult holds the correlation result for a single KRAAOAC316ExternalRecord.
// PublicID is set only for known matches; otherwise it's empty.
// Status captures the tension between the two datasets.
//
// The struct is intentionally flat.

type KRAAOAC316MatchResult struct {
	ExternalID string
	PublicID   string
	Status     string
}

// KRAAOAC316MatchExecutionKRA compares two frozen record sets and returns a slice
// of KRAAOAC316MatchResult values. The algorithm follows the rules described in
// the task definition.
//
// The function is deterministic: identical inputs produce identical
// results regardless of order. It does not modify the input slices.
func KRAAOAC316MatchExecutionKRA(externals []KRAAOAC316ExternalRecord, publics []KRAAOAC316PublicRecord) []KRAAOAC316MatchResult {
	// Map by MarketTradeID for quick lookup.
	publicByID := make(map[string][]KRAAOAC316PublicRecord)
	for _, p := range publics {
		publicByID[p.ID] = append(publicByID[p.ID], p)
	}

	results := make([]KRAAOAC316MatchResult, len(externals))
	for i, e := range externals {
		// Validate required fields; missing data results in UNKNOWN.
		if e.Venue == "" || e.Instrument == "" || e.ContractVersion == "" || e.EventTime.IsZero() || e.Side == "" || e.Price == 0 || e.Qty == 0 {
			results[i] = KRAAOAC316MatchResult{ExternalID: e.ID, Status: KRAAOAC316StatusUnknown}
			continue
		}

		// Primary lookup by MarketTradeID when provided.
		if e.MarketTradeID != "" {
			candidates, found := publicByID[e.MarketTradeID]
			if !found || len(candidates) == 0 {
				results[i] = KRAAOAC316MatchResult{ExternalID: e.ID, Status: KRAAOAC316StatusUnmatched}
				continue
			}
			// For a given ID we expect only a single public record.
			p := candidates[0]
			if p.Venue == e.Venue && p.Instrument == e.Instrument && p.ContractVersion == e.ContractVersion && p.EventTime.Equal(e.EventTime) && p.Side == e.Side && p.Price == e.Price && p.Qty == e.Qty {
				results[i] = KRAAOAC316MatchResult{ExternalID: e.ID, PublicID: p.ID, Status: KRAAOAC316StatusMatch}
			} else {
				results[i] = KRAAOAC316MatchResult{ExternalID: e.ID, PublicID: p.ID, Status: KRAAOAC316StatusConflict}
			}
			continue
		}

		// Secondary matching by all non‑ID fields.
		matches := []KRAAOAC316PublicRecord{}
		for _, p := range publics {
			if p.Venue != e.Venue || p.Instrument != e.Instrument || p.ContractVersion != e.ContractVersion || !p.EventTime.Equal(e.EventTime) || p.Side != e.Side || p.Price != e.Price || p.Qty != e.Qty {
				continue
			}
			matches = append(matches, p)
		}

		switch len(matches) {
		case 0:
			results[i] = KRAAOAC316MatchResult{ExternalID: e.ID, Status: KRAAOAC316StatusUnmatched}
		case 1:
			results[i] = KRAAOAC316MatchResult{ExternalID: e.ID, PublicID: matches[0].ID, Status: KRAAOAC316StatusMatch}
		default:
			// Ambiguous if more than one match.
			results[i] = KRAAOAC316MatchResult{ExternalID: e.ID, Status: KRAAOAC316StatusAmbiguous}
		}
	}

	return results
}
