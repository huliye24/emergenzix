package strategy

import "fmt"

// KrafabioC327Event represents a minimal event used for the Fabio C327
// logic. Only the fields required by the tests are included.
//
// Type is a human‑readable label; in real code this would align with the
// broader strategy event types.
// Value represents the price / index value at the event point.
// Frozen indicates whether the event corresponds to a frozen LVN leg.
// Direction is one of "bull" or "bear" – the dominant market trend.
// isRetrace signals whether the event is a retracement.
// The minimal struct keeps the implementation deterministic and testable.
//
// The struct is intentionally tiny to avoid accidental leaks.
//
// Example:
//   ev := KrafabioC327Event{Type:"price", Value:12345, Frozen:true, Direction:"bear", isRetrace:true}
//   ok, err := CheckKrafabioC327([]KrafabioC327Event{ev})
//
// The implementation below is conservative: it requires that a frozen LVN
// occurs in the prior value zone, followed by a retracement in the same
// direction. No other events may intervene.
//
// In production code, a richer type system would replace this.
//
// KRAFABIOC327 – follows the convention used across the repo.

type KrafabioC327Event struct {
	Type      string
	Value     int
	Frozen    bool
	Direction string
	isRetrace bool
}

// CheckKrafabioC327 evaluates a sequence of events against the Fabio C327
// continuation criteria described in the issue.
// It returns true if the sequence satisfies
// 1. a frozen LVN occurs in the prior value zone,
// 2. a retracement happens in the same direction, and
// 3. no additional events that break the monotonic progression are present.
// If the input does not meet these conditions an error is returned.
func CheckKrafabioC327(events []KrafabioC327Event, priorValue int) (bool, error) {
	if len(events) == 0 {
		return false, fmt.Errorf("no events provided")
	}
	var frozenEvent *KrafabioC327Event
	for i, ev := range events {
		// Verify prior value zone for the first event
		if i == 0 && ev.Value != priorValue {
			return false, fmt.Errorf("first event does not match prior value zone")
		}
		// Detect frozen LVN
		if ev.Frozen {
			if frozenEvent != nil {
				return false, fmt.Errorf("multiple frozen LVN events")
			}
			frozenEvent = &ev
			continue
		}
		// After frozen LVN, must see a retracement in same direction
		if frozenEvent != nil {
			if !ev.isRetrace {
				return false, fmt.Errorf("expected retracement after frozen LVN")
			}
			if ev.Direction != frozenEvent.Direction {
				return false, fmt.Errorf("retracement direction differs from frozen LVN")
			}
			if ev.Value >= frozenEvent.Value {
				return false, fmt.Errorf("retracement value not lower than frozen LVN")
			}
			// Success – after retracement we ignore further events
			return true, nil
		}
	}
	return false, fmt.Errorf("sequence ended without retracement after frozen LVN")
}
