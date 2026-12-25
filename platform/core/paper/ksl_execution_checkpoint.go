package paper

import (
    "fmt"
    "math"
)

// Side values inherited from order.go

// CumulativeReceipt represents a single cumulative execution receipt for paper reconciliation.
// It intentionally contains only passive data – it never mutates account state.
// The receiver of a Receipt must keep the same order of events per execution.
// All fields are immutable after creation.
//
//   EventID      – opaque unique identifier for the receipt.
//   ExecutionID  – the logical execution context the receipt belongs to.
//   Instrument   – trade instrument.
//   Side         – SideBuy or SideSell.
//   Cumulative   – total quantity cumulative up to this event.
//   Price        – price of the delta observed in this event.
//   Sequence     – strictly increasing sequence number per execution.
//
// Validation rules are applied in ValidateBatch.
//
// The type is deliberately tiny and tested independently; it is not a wrapper for Order.
// It shares the Side enum for consistency.
//
// Note: The struct has no JSON tags to keep it lean – serialization is outside
// the scope of this repository.

type CumulativeReceipt struct {
    EventID     string
    ExecutionID string
    Instrument  string
    Side        Side
    Cumulative  float64
    Price       float64
    Sequence    uint64
}

// ExecState records the last accepted state for an execution ID.
// It is stored in the Checkpoint.
//
// The checkpoint is immutable – it is copied by ValidateBatch, modified on success
// and returned as the next checkpoint.
//
// Note the inclusion of Price to enable idempotency checks.

type ExecEvent struct {
    EventID    string
    Cum        float64
    Price      float64
    Side       Side
    Instrument string
}

type ExecState struct {
    Seq        uint64
    Cum        float64
    EventID    string
    Side       Side
    Instrument string
    Price      float64
    Events     map[uint64]ExecEvent
}

// Checkpoint holds the last accepted cumulative/sequence per execution.
// Only read‑only operations are performed; it is not mutated directly.

type Checkpoint map[string]ExecState

// CumulativeDelta represents a new quantity delta derived from a valid receipt.
// It is the only output of ValidateBatch.

type CumulativeDelta struct {
    ExecutionID string
    Sequence    uint64
    Delta       float64
    Price       float64
    Side        Side
    Instrument  string
}

// ValidateBatch validates a slice of CumulativeReceipt against the supplied
// checkpoint.  It returns an ordered slice of deltas and a deep‑copied new
// checkpoint that reflects accepting all receipts.  If any receipt fails
// validation the entire batch is rejected – no partial deltas or state
// modification.  The supplied checkpoint remains unchanged.
//
// Rules applied for each receipt:
//   * EventID must be non‑empty.
//   * ExecutionID must be non‑empty.
//   * Instrument must be non‑empty.
//   * Side must be SideBuy or SideSell.
//   * Price must be finite and >0.
//   * Cumulative must be finite and >=0.
//   * Sequence must be >0 and strictly increasing per execution.
//   * Sequence must be greater than the last accepted sequence
//     for the same execution; equal sequence with identical all
//     attributes is allowed (idempotent replay) but no delta is
//     produced.
//   * Sequence lower or equal with differing attributes triggers a
//     conflict error.
//   * Cumulative lower than the last accepted cumulative is a
//     conflict error.
//   * Cumulative equal to the last accepted cumulative with a
//     new event produces no delta but advances the state.
func ValidateBatch(receipts []CumulativeReceipt, checkpoint Checkpoint) ([]CumulativeDelta, Checkpoint, error) {
    // create a deep copy of the checkpoint to modify if everything succeeds
    newCp := make(Checkpoint, len(checkpoint))
    for k, v := range checkpoint {
        nv := v
        if len(v.Events) > 0 {
            nv.Events = make(map[uint64]ExecEvent, len(v.Events))
            for seq, ev := range v.Events {
                nv.Events[seq] = ev
            }
        }
        newCp[k] = nv
    }

    deltas := make([]CumulativeDelta, 0, len(receipts))
    for _, r := range receipts {
        // basic sanity checks
        if r.EventID == "" {
            return nil, checkpoint, fmt.Errorf("empty EventID")
        }
        if r.ExecutionID == "" {
            return nil, checkpoint, fmt.Errorf("empty ExecutionID")
        }
        if r.Instrument == "" {
            return nil, checkpoint, fmt.Errorf("empty Instrument")
        }
        if r.Sequence == 0 {
            return nil, checkpoint, fmt.Errorf("sequence must be >0")
        }
        if !isFinitePositive(r.Price) {
            return nil, checkpoint, fmt.Errorf("invalid price: %v", r.Price)
        }
        if !isFiniteNonNegative(r.Cumulative) {
            return nil, checkpoint, fmt.Errorf("invalid cumulative: %v", r.Cumulative)
        }
        if r.Side != SideBuy && r.Side != SideSell {
            return nil, checkpoint, fmt.Errorf("unknown side %v", r.Side)
        }

        prev := newCp[r.ExecutionID]
        if r.Sequence == prev.Seq {
            // idempotent replay – only accepted if identical
            if r.Cumulative == prev.Cum && r.Price == prev.Price && r.Side == prev.Side && r.Instrument == prev.Instrument && r.EventID == prev.EventID {
                // no delta, state unchanged
                continue
            }
            return nil, checkpoint, fmt.Errorf("conflicting receipt with same sequence %d", r.Sequence)
        }

        if r.Sequence < prev.Seq {
            if ev, ok := prev.Events[r.Sequence]; ok {
                if r.EventID == ev.EventID && r.Cumulative == ev.Cum && r.Price == ev.Price && r.Side == ev.Side && r.Instrument == ev.Instrument {
                    // exact replay of an earlier accepted event
                    continue
                }
                return nil, checkpoint, fmt.Errorf("conflicting replay of sequence %d", r.Sequence)
            }
            return nil, checkpoint, fmt.Errorf("stale sequence %d (last %d)", r.Sequence, prev.Seq)
        }

        if prev.Seq > 0 {
            if r.Side != prev.Side || r.Instrument != prev.Instrument {
                return nil, checkpoint, fmt.Errorf("execution identity changed for %s", r.ExecutionID)
            }
        }
        // EventID is an opaque global identity, not an execution-local one.
        for _, st := range newCp {
            if st.EventID == r.EventID {
                return nil, checkpoint, fmt.Errorf("EventID %q reused across executions", r.EventID)
            }
            for _, ev := range st.Events {
                if ev.EventID == r.EventID {
                    return nil, checkpoint, fmt.Errorf("EventID %q reused across executions", r.EventID)
                }
            }
        }

        if r.Cumulative < prev.Cum {
            return nil, checkpoint, fmt.Errorf("cumulative regress %f (last %f)", r.Cumulative, prev.Cum)
        }

        // compute delta
        deltaQty := r.Cumulative - prev.Cum
        if deltaQty > 0 {
            deltas = append(deltas, CumulativeDelta{
                ExecutionID: r.ExecutionID,
                Sequence:    r.Sequence,
                Delta:       deltaQty,
                Price:       r.Price,
                Side:        r.Side,
                Instrument:  r.Instrument,
            })
        }

        // advance state and retain accepted event fingerprints for cross-batch replay
        events := make(map[uint64]ExecEvent, len(prev.Events)+1)
        for seq, ev := range prev.Events {
            events[seq] = ev
        }
        events[r.Sequence] = ExecEvent{
            EventID: r.EventID, Cum: r.Cumulative, Price: r.Price,
            Side: r.Side, Instrument: r.Instrument,
        }
        newCp[r.ExecutionID] = ExecState{
            Seq:        r.Sequence,
            Cum:        r.Cumulative,
            EventID:    r.EventID,
            Side:       r.Side,
            Instrument: r.Instrument,
            Price:      r.Price,
            Events:     events,
        }
    }
    return deltas, newCp, nil
}

// isFinitePositive returns true if x is finite and >0.
func isFinitePositive(x float64) bool {
    return !math.IsNaN(x) && !math.IsInf(x, 0) && x > 0
}

// isFiniteNonNegative returns true if x is finite and >=0.
func isFiniteNonNegative(x float64) bool {
    return !math.IsNaN(x) && !math.IsInf(x, 0) && x >= 0
}
