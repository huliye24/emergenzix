package strategy

import "fmt"

// EventSnapshot represents an exogenous event snapshot consumed by a strategy.
// The fields correspond to the acceptance criteria described in the task.
// The struct is intentionally minimal – only the attributes required for the audit tests.
// All fields are exported to allow external construction in tests.
// WorldID uniquely identifies the world the event belongs to.
// Sequence is the ordered index of the event within the world.
// MarketTimestamp is the absolute time the market sent the event.
// Availability denotes whether the event could be used by the decision engine
// at the time it was observed.
// PayloadDigest is a placeholder for a hash of the event payload which
// indicates content equality.
// SnapshotVersion represents a version identifier for the exogenous snapshot.

type EventSnapshot struct {
	WorldID         string
	Sequence        int
	MarketTimestamp int64
	Availability    bool
	PayloadDigest   string
	SnapshotVersion int
}

// ArmRecord records the decisions that a strategy arm observed.
// It is used only for completeness in the audit; the current tests do not
// exercise it but it mirrors the structure referenced in the task description.

type ArmRecord struct {
	ObservedSequence int
	Decisions        []string
}

// CompareEventPrefixes compares the leading segments of two event view slices up to
// the provided cutoff (exclusive).  It returns true if the two slices are identical
// for all events before the cutoff.  A mismatch in any field results in false.
func CompareEventPrefixes(a, b []EventSnapshot, cutoff int) bool {
	if cutoff > len(a) || cutoff > len(b) {
		return false
	}
	for i := 0; i < cutoff; i++ {
		ea := a[i]
		eb := b[i]
		if ea.WorldID != eb.WorldID {
			return false
		}
		if ea.Sequence != eb.Sequence {
			return false
		}
		if ea.MarketTimestamp != eb.MarketTimestamp {
			return false
		}
		if ea.Availability != eb.Availability {
			return false
		}
		if ea.PayloadDigest != eb.PayloadDigest {
			return false
		}
		if ea.SnapshotVersion != eb.SnapshotVersion {
			return false
		}
	}
	return true
}

// VerifyArmRecords validates that two slices of ArmRecord contain identical
// observed sequences and decisions.
func VerifyArmRecords(a, b []ArmRecord) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ObservedSequence != b[i].ObservedSequence {
			return false
		}
		if len(a[i].Decisions) != len(b[i].Decisions) {
			return false
		}
		for j := range a[i].Decisions {
			if a[i].Decisions[j] != b[i].Decisions[j] {
				return false
			}
		}
	}
	return true
}

// String returns a human readable identifier for an EventSnapshot.
func (e EventSnapshot) String() string {
	return fmt.Sprintf("%s-%d-%d", e.WorldID, e.Sequence, e.MarketTimestamp)
}

// String returns a human readable identifier for an ArmRecord.
func (a ArmRecord) String() string {
	return fmt.Sprintf("Seq:%d", a.ObservedSequence)
}
