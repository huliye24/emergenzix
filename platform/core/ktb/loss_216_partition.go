package ktb

import "time"

// Event represents a generic event with a timestamp and an identifier.
// In the context of T216.2 we only care about the event time to determine
// whether it falls within the valid training window.
type Event struct {
	ID   string
	Time time.Time
}

// Loss216C2 is a simple container that separates events into training and
// validation sets. The test set is intentionally left empty because the
// T216.2 specification explicitly requires that the blind test data are
// never reused once selected.
//
// The fields are exported so tests may assert on their contents, but the
// package is intentionally small and stateless to avoid complex lifecycle
// management.
type Loss216C2 struct {
	Train []Event
	Val   []Event
	Test  []Event
}

// NewLoss216C2 partitions the provided events based on the supplied cutoff
// moment. Events occurring before the cutoff are placed in the Train slice,
// while events occurring at or after the cutoff go into the Val slice. The
// Test slice is always empty because, per the task, blind testing data must
// never be reused.
//
// The function performs no validation on the input slice; it simply copies
// the events into the appropriate slice.
func NewLoss216C2(events []Event, cutoff time.Time) *Loss216C2 {
	var train, val []Event
	for _, ev := range events {
		if ev.Time.Before(cutoff) {
			train = append(train, ev)
		} else {
			val = append(val, ev)
		}
	}
	return &Loss216C2{Train: train, Val: val, Test: nil}
}
