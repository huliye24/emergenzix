package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// KILDA14Forecast represents a precommitted forecast record. All fields are immutable after creation.
// The Hash field is a deterministic identifier derived from the immutable payload.
// The struct is intentionally exported to satisfy the KILDA14 naming convention.
// All exported identifiers must begin with the prefix "KILDA14" to avoid clashes.
// The Ledger operates on immutable payloads and prevents any mutation.
//
//
// Fields:
//   Hash     – deterministic SHA256 of the payload.
//   Freeze   – decision observation timestamp.
//   Model    – model identifier.
//   Strategy – strategy or factor name.
//   Target   – forecast target symbol.
//   Horizon  – observation horizon in nanoseconds.
//   Score    – forecast score (numeric). Positive for bullish, negative for bearish.
//   Direction – forecast direction, e.g., "up", "down" or "neutral".
//   Abstain  – whether the forecast was abstained.
//   Metric   – evaluation metric name.
//
// This struct follows the KILDA14 naming convention.
//
// Immutable after creation.
//
// ------------------------------------------------------------

type KILDA14Forecast struct {
	Hash      string
	Freeze    time.Time
	Model     string
	Strategy  string
	Target    string
	Horizon   time.Duration
	Score     float64
	Direction string
	Abstain   bool
	Metric    string
}

// KILDA14Outcome represents a validated maturity/label receipt that completes a forecast.
// The OutcomeID must match exactly the external receipt ID.
// The Hash field is a deterministic SHA256 of the outcome payload.
//
// Fields:
//   Hash       – deterministic SHA256 of the payload.
//   OutcomeID  – external identifier for the receipt.
//   Availability – timestamp the outcome became available.
//   Uncertainty – numeric uncertainty metric.
//   Censoring   – true if the outcome is censored.
//   Label       – first eligible label.
//
// This struct follows the KILDA14 naming convention.
//
// ------------------------------------------------------------

type KILDA14Outcome struct {
	Hash         string
	OutcomeID    string
	Availability time.Time
	Uncertainty  float64
	Censoring    bool
	Label        string
}

// KILDA14Ledger holds the immutable mapping from forecasts to outcomes.
// It enforces uniqueness, idempotency, and immutability of entries.
// All exported identifiers in this file begin with the prefix "KILDA14".
// The ledger is intentionally pure: no external IO, no time or network dependency beyond time values passed in.
//
// The ledger uses two maps: forecasts, outcomes, and links.
//   forecasts: hash -> KILDA14Forecast
//   outcomes:  outcomeID -> KILDA14Outcome
//   links:     forecast hash -> outcome ID
//
// Invariants:
//   * Forecast hash is unique.
//   * Forecast hash cannot change once added.
//   * Once a forecast has an associated outcome, it cannot be modified or re-linked.
//   * OutcomeID must be unique across all outcomes.
//   * All errors are returned; successful operations return nil.
//   * Payload hashes are computed with SHA256 of a canonical string.
//
// ------------------------------------------------------------

type KILDA14Ledger struct {
	forecasts map[string]KILDA14Forecast
	outcomes  map[string]KILDA14Outcome
	links     map[string]string // forecast hash -> outcome hash
}

// NewKILDA14Ledger constructs an empty ledger.
func NewKILDA14Ledger() *KILDA14Ledger {
	return &KILDA14Ledger{
		forecasts: make(map[string]KILDA14Forecast),
		outcomes:  make(map[string]KILDA14Outcome),
		links:     make(map[string]string),
	}
}

// KILDA14AddForecast computes the deterministic hash for the given forecast payload and inserts it.
// IDempotent: if the same payload (same hash) is added again, it succeeds silently.
// Conflicting payload (same hash but different content) returns an error.
func (l *KILDA14Ledger) KILDA14AddForecast(f *KILDA14Forecast) (string, error) {
	if f == nil {
		return "", fmt.Errorf("nil forecast provided")
	}
	// Compute hash if not yet set.
	if f.Hash == "" {
		f.Hash = kilda14ComputeForecastHash(f)
	}

	// Check for duplicate entry.
	if existing, ok := l.forecasts[f.Hash]; ok {
		// Ensure immutability: compare all fields.
		if !kilda14CompareForecasts(&existing, f) {
			return f.Hash, fmt.Errorf("conflict: duplicate forecast hash %s with different payload", f.Hash)
		}
		// Idempotent, no action needed.
		return f.Hash, nil
	}

	// Insert.
	l.forecasts[f.Hash] = *f
	return f.Hash, nil
}

// KILDA14AddOutcome records a validated outcome associated with an existing forecast.
// It ensures the outcome ID is unique and that the forecast exists and has not been linked yet.
func (l *KILDA14Ledger) KILDA14AddOutcome(forecastHash string, o *KILDA14Outcome) error {
	if o == nil {
		return fmt.Errorf("nil outcome provided")
	}
	// Compute outcome hash if not set.
	if o.Hash == "" {
		o.Hash = kilda14ComputeOutcomeHash(o)
	}

	// Ensure forecast exists.
	if _, ok := l.forecasts[forecastHash]; !ok {
		return fmt.Errorf("unknown forecast hash %s", forecastHash)
	}

	// Ensure forecast not already linked.
	if _, linked := l.links[forecastHash]; linked {
		return fmt.Errorf("forecast %s already linked to outcome %s", forecastHash, l.links[forecastHash])
	}

	// Ensure outcome ID uniqueness.
	if _, exists := l.outcomes[o.OutcomeID]; exists {
		return fmt.Errorf("duplicate outcome ID %s", o.OutcomeID)
	}

	// Store outcome and link.
	l.outcomes[o.OutcomeID] = *o
	l.links[forecastHash] = o.OutcomeID
	return nil
}

// KILDA14OutcomeForForecast retrieves the outcome linked to the given forecast hash.
// It returns the outcome and a boolean indicating presence.
func (l *KILDA14Ledger) KILDA14OutcomeForForecast(forecastHash string) (*KILDA14Outcome, bool) {
	outcomeID, ok := l.links[forecastHash]
	if !ok {
		return nil, false
	}
	outcome, ok := l.outcomes[outcomeID]
	if !ok {
		// Invariant violation: link exists but outcome missing; this should never happen.
		return nil, false
	}
	return &outcome, true
}

// KILDA14ForecastByHash retrieves a forecast by its hash.
func (l *KILDA14Ledger) KILDA14ForecastByHash(hash string) (*KILDA14Forecast, bool) {
	f, ok := l.forecasts[hash]
	if !ok {
		return nil, false
	}
	return &f, true
}

// kilda14ComputeForecastHash produces a deterministic SHA256 hash of the forecast payload.
func kilda14ComputeForecastHash(f *KILDA14Forecast) string {
	// Canonical representation excluding the Hash field.
	data := fmt.Sprintf("%s|%s|%s|%s|%d|%f|%s|%t|%s",
		f.Freeze.UTC().Format(time.RFC3339Nano),
		f.Model,
		f.Strategy,
		f.Target,
		f.Horizon.Nanoseconds(),
		f.Score,
		f.Direction,
		f.Abstain,
		f.Metric,
	)
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

// kilda14ComputeOutcomeHash produces a deterministic SHA256 hash of the outcome payload.
func kilda14ComputeOutcomeHash(o *KILDA14Outcome) string {
	data := fmt.Sprintf("%s|%s|%f|%t|%s",
		o.OutcomeID,
		o.Availability.UTC().Format(time.RFC3339Nano),
		o.Uncertainty,
		o.Censoring,
		o.Label,
	)
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

// kilda14CompareForecasts performs a deep value comparison between two forecasts.
func kilda14CompareForecasts(a, b *KILDA14Forecast) bool {
	return a.Freeze.Equal(b.Freeze) &&
		a.Model == b.Model &&
		a.Strategy == b.Strategy &&
		a.Target == b.Target &&
		a.Horizon == b.Horizon &&
		a.Score == b.Score &&
		a.Direction == b.Direction &&
		a.Abstain == b.Abstain &&
		a.Metric == b.Metric
}
