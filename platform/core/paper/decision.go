package paper

import "sync"

// Decision represents a decision or failure recorded for a closed 4h K line.
// Instrument may be empty if unknown. Timestamp is the close time in ms.
// Type is either "DECISION" or "FAILURE".
// Info contains a human‑readable message.

// CloseState is the paper-local close snapshot. It intentionally mirrors only
// the fields paper needs; paper may not import feature/state64.
type CloseState struct {
	State         uint64
	Last4HCloseMs int64
}

// Side returns +1 for long, -1 for short, 0 for flat. State 1=long, 2=short,
// 3=flat for this paper contract.
func (s CloseState) Side() int {
	switch s.State {
	case 1:
		return 1
	case 2:
		return -1
	default:
		return 0
	}
}

type Decision struct {
	Instrument string
	Timestamp  int64
	Type       string
	Info       string
}

// DecisionLedger holds a set of immutable Decision records.
// It is safe for concurrent use.
// On Append, duplicate timestamps are ignored to enforce idempotency.
// An entry with the same Timestamp is considered already processed.
// This mirrors the behavior required by the task statement.

type DecisionLedger struct {
	mu      sync.Mutex
	entries []Decision
}

// NewDecisionLedger creates an empty decision ledger.
func NewDecisionLedger() *DecisionLedger {
	return &DecisionLedger{entries: make([]Decision, 0)}
}

// Append adds a Decision to the ledger if its Timestamp has not been recorded yet.
func (d *DecisionLedger) Append(entry Decision) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, e := range d.entries {
		if e.Instrument == entry.Instrument && e.Timestamp == entry.Timestamp {
			return // already recorded; idempotent for this symbol/timestamp
		}
	}
	d.entries = append(d.entries, entry)
}

// Entries returns a copy of all Decision entries.
func (d *DecisionLedger) Entries() []Decision {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]Decision, len(d.entries))
	copy(out, d.entries)
	return out
}

// ProcessClose examines a State64 snapshot and returns a Decision or a FAILURE.
// The decision type is derived from the State64.Side(). If State64.State == 0
// (indicating insufficient or corrupted data), a FAILURE Decision is returned.
func ProcessClose(s CloseState) Decision {
	if s.State == 0 {
		return Decision{Timestamp: s.Last4HCloseMs, Type: "FAILURE", Info: "insufficient data"}
	}
	// Map the side to a simple string decision.
	var info string
	switch s.Side() {
	case 1: // Long
		info = "long"
	case -1: // Short
		info = "short"
	default:
		info = "hold"
	}
	return Decision{Timestamp: s.Last4HCloseMs, Type: "DECISION", Info: info}
}
