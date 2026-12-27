package historical

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"time"
)

// KILDA17Side represents the execution side.
type KILDA17Side string

const (
	KILDA17SideBuy  KILDA17Side = "BUY"
	KILDA17SideSell KILDA17Side = "SELL"
)

// KILDA17Record holds synthetic fill friction evidence.
// All fields are exported to ease testing but are treated as read‑only after
// construction. No setters are provided. The struct is intentionally
// lightweight and deterministic.
//
// NewKILDA17SimulatedFrictionRecord performs validation and computes a CanonicalID.
// The CanonicalID is a SHA‑256 hash of concatenated field values (excluding
// RecordIdentity). It is used for deduplication and debugging.
//
// All numeric values must be kilda17Finite; mathematics operations on NaN or
// Infinity are disallowed.
//
//   EventTs         – Timestamp of event.
//   DecisionTs      – Timestamp of decision.
//   KILDA17Side            – BUY or SELL.
//   Instrument      – Symbol.
//   ArrivalPrice    – Price at arrival.
//   ReferencePrice  – Benchmark price.
//   FillPrice       – Execution price; zero if no fill.
//   Size            – Quantity.
//   Spread          – Bid‑ask spread.
//   Slippage        – Slippage factor.
//   Fee             – Fixed fee.
//   FundingModelID  – Identifier.
//   PartialFill     – true if partially filled.
//   NoFill          – true if never filled.
//   LatencyReason   – Explanation of latency.
//   CanonicalID     – Deterministic fingerprint.
//   RecordIdentity  – Caller-provided identifier.
//
// Example validation errors: zero size, invalid side, non‑kilda17Finite numeric.
//
// This file deliberately avoids any external dependencies.

// KILDA17Record represents a single synthetic friction record.
// The fields are exported for test visibility but are not intended to be
// mutated after construction.
// All setters are omitted.

// RecordIdentity is an optional opaque identifier supplied externally.
// Zero value is acceptable but not required.

type KILDA17Record struct {
	EventTs        time.Time
	DecisionTs     time.Time
	KILDA17Side    KILDA17Side
	Instrument     string
	ArrivalPrice   float64
	ReferencePrice float64
	FillPrice      float64
	Size           float64
	Spread         float64
	Slippage       float64
	Fee            float64
	FundingModelID string
	PartialFill    bool
	NoFill         bool
	LatencyReason  string
	CanonicalID    string
	RecordIdentity string
}

// NewKILDA17SimulatedFrictionRecord validates input and returns a KILDA17Record.
func NewKILDA17SimulatedFrictionRecord(
	eventTs, decisionTs time.Time,
	side KILDA17Side,
	instrument string,
	arrivalPrice, referencePrice, fillPrice, size, spread, slippage, fee float64,
	fundingModelID string,
	partialFill, noFill bool,
	latencyReason, recordIdentity string,
) (*KILDA17Record, error) {
	if side != KILDA17SideBuy && side != KILDA17SideSell {
		return nil, fmt.Errorf("invalid side %q", side)
	}
	if instrument == "" {
		return nil, fmt.Errorf("instrument required")
	}
	if size <= 0 {
		return nil, fmt.Errorf("size must be > 0; got %g", size)
	}
	if noFill {
		fillPrice = 0
	}
	if !kilda17Finite(size, arrivalPrice, referencePrice, fillPrice, spread, slippage, fee) {
		return nil, fmt.Errorf("non‑kilda17Finite numeric value present")
	}
	r := &KILDA17Record{
		EventTs:        eventTs,
		DecisionTs:     decisionTs,
		KILDA17Side:    side,
		Instrument:     instrument,
		ArrivalPrice:   arrivalPrice,
		ReferencePrice: referencePrice,
		FillPrice:      fillPrice,
		Size:           size,
		Spread:         spread,
		Slippage:       slippage,
		Fee:            fee,
		FundingModelID: fundingModelID,
		PartialFill:    partialFill,
		NoFill:         noFill,
		LatencyReason:  latencyReason,
		RecordIdentity: recordIdentity,
	}
	r.CanonicalID = r.computeID()
	return r, nil
}

// computeID deterministically generates the canonical fingerprint.
func (r *KILDA17Record) computeID() string {
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%s|%s|%f|%f|%f|%f|%f|%f|%f|%s|%t|%t|%s",
		r.EventTs.UTC().Format(time.RFC3339Nano),
		r.DecisionTs.UTC().Format(time.RFC3339Nano),
		r.KILDA17Side,
		r.Instrument,
		r.ArrivalPrice,
		r.ReferencePrice,
		r.FillPrice,
		r.Size,
		r.Spread,
		r.Slippage,
		r.Fee,
		r.FundingModelID,
		r.PartialFill,
		r.NoFill,
		r.LatencyReason,
	)
	return hex.EncodeToString(h.Sum(nil))
}

// kilda17Finite checks that all provided floats are kilda17Finite.
func kilda17Finite(values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

// Cost calculates the monetary cost of the execution.
// It is zero when NoFill is true.
func (r *KILDA17Record) Cost() float64 {
	if r.NoFill {
		return 0
	}
	return (r.FillPrice-r.ArrivalPrice)*r.Size + r.Fee
}

// String returns a concise human readable representation.
func (r *KILDA17Record) String() string {
	return fmt.Sprintf("KILDA17Record[%s:%s:%s:%g:fee=%g]", r.Instrument, r.KILDA17Side, r.CanonicalID[:8], r.Size, r.Fee)
}
